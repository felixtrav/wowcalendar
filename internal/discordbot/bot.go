// Package discordbot posts runs to Discord and takes sign-ups from there.
//
// Each night gets one message, which is edited as the run and its roster
// change. Pressing a button on it makes Discord call Interactions, so the bot
// needs no connection of its own to Discord.
package discordbot

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/realtime"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// InteractionsPath is where Discord sends button presses.
const InteractionsPath = "/api/discord/interactions"

const (
	// settle groups changes that come in quick succession into one edit.
	settle = 1500 * time.Millisecond
	// every is how often nights that came due, or runs that closed on their
	// own, are looked for.
	every = time.Minute
	// pause is how long a post that failed is left alone.
	pause = 10 * time.Minute
	// channelsFor is how long the list of channels is used before asking again.
	channelsFor = time.Minute
)

// Config is what the bot needs to know.
type Config struct {
	DiscordURL string
	Token      string
	AppURL     string
	Domain     *domain.Service
	Log        *slog.Logger
	// Settle overrides settle in tests.
	Settle time.Duration
}

// Bot is the calendar's Discord bot.
type Bot struct {
	api    *client
	appURL string
	domain *domain.Service
	log    *slog.Logger
	settle time.Duration

	mu       sync.Mutex
	key      ed25519.PublicKey
	channels []Channel
	guild    string // whose channels these are
	asked    time.Time
	emoji    map[string]string // IDs of the uploaded ones by name

	// failed is when posts can be tried again, by event and night. Only Run uses it.
	failed map[string]time.Time
	// emojiDone and emojiRetry are about uploading. Only Run uses them.
	emojiDone  bool
	emojiRetry time.Time
}

// New returns a bot; Run starts it.
func New(c Config) *Bot {
	b := &Bot{
		api:    &client{base: strings.TrimRight(c.DiscordURL, "/"), token: c.Token, http: &http.Client{Timeout: 10 * time.Second}},
		appURL: c.AppURL, domain: c.Domain, log: c.Log, settle: c.Settle, failed: map[string]time.Time{},
	}
	if b.settle == 0 {
		b.settle = settle
	}
	return b
}

// Channel is one the bot can post in.
type Channel struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Category string `json:"category" doc:"Empty for channels outside of one"`
}

// Problems that keep the bot from working.
const (
	ProblemToken       = "token"       // Discord doesn't accept the token
	ProblemServer      = "server"      // the bot isn't in the guild's server
	ProblemEndpoint    = "endpoint"    // Discord sends button presses elsewhere
	ProblemUnreachable = "unreachable" // Discord didn't answer
)

// Status is what the settings page shows about the bot.
type Status struct {
	Channels        []Channel `json:"channels" doc:"Channels the bot can post in"`
	DefaultChannel  string    `json:"defaultChannel" doc:"ID of the guild's usual channel; empty for none"`
	Problem         string    `json:"problem" enum:",token,server,endpoint,unreachable" doc:"What keeps the bot from working; empty when all is well"`
	InteractionsURL string    `json:"interactionsUrl" doc:"What has to be the application's Interactions Endpoint URL"`
}

// Status lists the channels to choose from. With check it asks Discord anew,
// and also whether the bot is set up right.
func (b *Bot) Status(ctx context.Context, check bool) Status {
	st := Status{Channels: []Channel{}, InteractionsURL: b.appURL + InteractionsPath}
	channels, err := b.listChannels(ctx, check)
	if err == nil {
		st.Channels = channels
		st.DefaultChannel, err = b.domain.DefaultDiscordChannel(ctx)
	}
	if err == nil && check {
		var app application
		if err = b.api.do(ctx, http.MethodGet, "/applications/@me", nil, &app); err == nil && app.InteractionsURL != st.InteractionsURL {
			st.Problem = ProblemEndpoint
		}
	}
	switch {
	case err == nil:
	case hasStatus(err, http.StatusUnauthorized):
		st.Problem = ProblemToken
	case errors.Is(err, errNoServer), hasStatus(err, http.StatusNotFound), hasStatus(err, http.StatusForbidden):
		st.Problem = ProblemServer
	default:
		st.Problem = ProblemUnreachable
		b.log.WarnContext(ctx, "discord bot: asking Discord for the channels failed", "err", err)
	}
	return st
}

var errNoServer = errors.New("no Discord server is set")

// CanPostIn reports whether a channel is one the bot can post in, going by
// the last list it got. It never waits for Discord.
func (b *Bot) CanPostIn(id string) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	return slices.ContainsFunc(b.channels, func(c Channel) bool { return c.ID == id })
}

// listChannels lists the channels of the guild's server the bot can post in.
func (b *Bot) listChannels(ctx context.Context, fresh bool) ([]Channel, error) {
	guild, err := b.domain.DiscordGuild(ctx)
	if err != nil {
		return nil, err
	}
	if guild == "" {
		return nil, errNoServer
	}
	b.mu.Lock()
	known, current := b.channels, b.guild == guild && time.Since(b.asked) < channelsFor
	b.mu.Unlock()
	if current && !fresh {
		return known, nil
	}

	var me struct {
		ID string `json:"id"`
	}
	var member struct {
		Roles []string `json:"roles"`
	}
	var guildRoles []struct {
		ID          string     `json:"id"`
		Permissions permission `json:"permissions"`
	}
	var all []channel
	if err := b.api.do(ctx, http.MethodGet, "/users/@me", nil, &me); err != nil {
		return nil, err
	}
	for _, q := range []struct {
		path string
		out  any
	}{{"/members/" + me.ID, &member}, {"/roles", &guildRoles}, {"/channels", &all}} {
		if err := b.api.do(ctx, http.MethodGet, "/guilds/"+guild+q.path, nil, q.out); err != nil {
			return nil, err
		}
	}
	granted := map[string]permission{}
	for _, r := range guildRoles {
		granted[r.ID] = r.Permissions
	}
	// As in Discord: channels without a category first, then by category.
	categories := map[string]channel{}
	for _, c := range all {
		if c.Type == channelCategory {
			categories[c.ID] = c
		}
	}
	order := func(c channel) int {
		if p, ok := categories[c.ParentID]; ok {
			return p.Position
		}
		return -1
	}
	slices.SortStableFunc(all, func(x, y channel) int {
		if d := order(x) - order(y); d != 0 {
			return d
		}
		return x.Position - y.Position
	})
	out := []Channel{}
	for _, c := range all {
		if (c.Type == channelText || c.Type == channelAnnouncement) && canPost(c, guild, me.ID, member.Roles, granted) {
			out = append(out, Channel{ID: c.ID, Name: c.Name, Category: categories[c.ParentID].Name})
		}
	}
	b.mu.Lock()
	b.channels, b.guild, b.asked = out, guild, time.Now()
	b.mu.Unlock()
	return out, nil
}

// Run keeps the posts up to date until ctx ends.
func (b *Bot) Run(ctx context.Context, broker realtime.Broker) {
	if _, err := b.publicKey(ctx); err != nil {
		b.log.ErrorContext(ctx, "discord bot: Discord didn't accept the bot token or can't be reached", "err", err)
	}
	tick := time.NewTicker(every)
	defer tick.Stop()
	for ctx.Err() == nil {
		sub := broker.Subscribe()
		b.follow(ctx, sub, tick.C)
		sub.Close()
	}
}

// follow handles changes until the subscription ends, which the broker does
// to subscribers that fall behind. It starts with a full pass.
func (b *Bot) follow(ctx context.Context, sub *realtime.Subscription, tick <-chan time.Time) {
	changed := map[string]bool{}
	due := time.NewTimer(0)
	defer due.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case m, open := <-sub.C:
			if !open {
				return
			}
			switch {
			case strings.HasPrefix(m.Type, "event.") || m.Type == "signup.changed":
				changed[m.ID] = true
			case m.Type == "settings.changed":
				clear(b.failed) // maybe that is what this fixed
			default:
				continue
			}
			due.Reset(b.settle)
		case <-tick:
			due.Reset(0)
		case <-due.C:
			ids := make([]string, 0, len(changed))
			for id := range changed {
				ids = append(ids, id)
			}
			clear(changed)
			b.uploadEmoji(ctx)
			if err := b.sync(ctx, ids); err != nil && ctx.Err() == nil {
				b.log.ErrorContext(ctx, "discord bot: updating posts failed", "err", err)
			}
		}
	}
}

// sync brings every post in line with its night.
func (b *Bot) sync(ctx context.Context, changed []string) error {
	nights, err := b.domain.DiscordNights(ctx, changed)
	if err != nil {
		return err
	}
	accent, err := b.domain.DiscordAccent(ctx)
	if err != nil {
		return err
	}
	for i := range nights {
		n := &nights[i]
		key := n.EventID + n.Key.String()
		if time.Now().Before(b.failed[key]) {
			continue
		}
		delete(b.failed, key)
		err := b.update(ctx, n, parseColor(accent))
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if hasStatus(err, http.StatusUnauthorized) {
			return err // no use trying the others
		}
		if err != nil {
			b.failed[key] = time.Now().Add(pause)
			b.log.WarnContext(ctx, "discord bot: a post couldn't be updated", "event", n.EventID, "channel", n.Channel, "err", err)
		}
	}
	return nil
}

// update posts a night, or edits, moves or removes the post it has.
func (b *Bot) update(ctx context.Context, n *domain.DiscordNight, color int) error {
	p := n.Post
	if n.Gone && (p == nil || p.MessageID == "") {
		return nil
	}
	if p != nil && (n.Hidden || n.Gone) {
		if err := b.remove(ctx, p); err != nil {
			return err
		}
		return b.domain.DeleteDiscordPost(ctx, *p)
	}
	upcoming := !n.Hidden && n.Run.StartUTC.After(time.Now())
	if p != nil && p.MessageID != "" && upcoming && n.Channel != "" && n.Channel != p.ChannelID {
		if !b.postable(ctx, n.Channel) {
			return errors.New("can't post in the channel")
		}
		if err := b.remove(ctx, p); err != nil {
			return err
		}
		if err := b.domain.DeleteDiscordPost(ctx, *p); err != nil {
			return err
		}
		p = nil
	}
	m := b.render(n, color)
	hash := hashOf(m)
	switch {
	case n.Post == nil && n.Roster.Cancellation != nil:
		return nil // nobody on Discord has heard of it
	case p == nil && upcoming && n.Channel != "":
		return b.create(ctx, n, m, hash)
	case p == nil || p.MessageID == "":
		return nil // someone deleted it on Discord, which settles it
	}
	live := n.Roster.Open
	if p.ContentHash == hash && p.Live == live {
		return nil
	}
	if p.ContentHash != hash {
		err := b.api.do(ctx, http.MethodPatch, "/channels/"+p.ChannelID+"/messages/"+p.MessageID, m, nil)
		if hasCode(err, codeUnknownMessage, codeUnknownChannel) {
			return b.domain.UpdateDiscordPost(ctx, p.MessageID, map[string]any{"message_id": "", "live": false})
		}
		if err != nil {
			return err
		}
	}
	return b.domain.UpdateDiscordPost(ctx, p.MessageID, map[string]any{"content_hash": hash, "live": live})
}

func (b *Bot) create(ctx context.Context, n *domain.DiscordNight, m message, hash string) error {
	if !b.postable(ctx, n.Channel) {
		return errors.New("can't post in the channel")
	}
	// Should the server stop before it saved the post, sending it again
	// right after the restart returns the same message. The version keeps that
	// from returning one that was removed when the run was left out for a while.
	sum := sha256.Sum256(fmt.Append(nil, n.EventID, n.Key, n.Channel, n.Run.Version))
	m.Nonce, m.EnforceNonce = hex.EncodeToString(sum[:12]), true
	var sent struct {
		ID string `json:"id"`
	}
	if err := b.api.do(ctx, http.MethodPost, "/channels/"+n.Channel+"/messages", m, &sent); err != nil {
		return err
	}
	return b.domain.SaveDiscordPost(ctx, store.DiscordPost{EventID: n.EventID, OccurrenceAt: n.Key, ChannelID: n.Channel,
		MessageID: sent.ID, ContentHash: hash, Live: true})
}

// postable checks a channel before posting: it may be from before the guild
// changed servers, or closed to the bot since.
func (b *Bot) postable(ctx context.Context, id string) bool {
	if _, err := b.listChannels(ctx, false); err != nil {
		b.log.WarnContext(ctx, "discord bot: asking Discord for the channels failed", "err", err)
		return false
	}
	return b.CanPostIn(id)
}

func (b *Bot) remove(ctx context.Context, p *store.DiscordPost) error {
	if p.MessageID == "" {
		return nil
	}
	err := b.api.do(ctx, http.MethodDelete, "/channels/"+p.ChannelID+"/messages/"+p.MessageID, nil, nil)
	if hasCode(err, codeUnknownMessage, codeUnknownChannel) {
		return nil
	}
	return err
}

func hashOf(m message) string {
	data, _ := json.Marshal(m)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// publicKey is what Discord signs button presses with.
func (b *Bot) publicKey(ctx context.Context) (ed25519.PublicKey, error) {
	b.mu.Lock()
	key := b.key
	b.mu.Unlock()
	if key != nil {
		return key, nil
	}
	var app application
	if err := b.api.do(ctx, http.MethodGet, "/applications/@me", nil, &app); err != nil {
		return nil, err
	}
	raw, err := hex.DecodeString(app.VerifyKey)
	if err != nil || len(raw) != ed25519.PublicKeySize {
		return nil, errors.New("discord sent an unusable verify_key")
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.key = raw
	return b.key, nil
}
