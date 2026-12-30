package discordbot

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// interaction is a button press or a choice from a dropdown:
// https://docs.discord.com/developers/interactions/receiving-and-responding
type interaction struct {
	Type    int    `json:"type"`
	GuildID string `json:"guild_id"`
	Member  struct {
		User struct {
			ID string `json:"id"`
		} `json:"user"`
	} `json:"member"`
	Data struct {
		CustomID string   `json:"custom_id"`
		Values   []string `json:"values"`
	} `json:"data"`
	Message struct {
		ID string `json:"id"`
	} `json:"message"`
}

type response struct {
	Type int      `json:"type"`
	Data *message `json:"data,omitempty"`
}

const (
	interactionPing, interactionComponent = 1, 3

	respondPong, respondMessage, respondUpdate = 1, 4, 7
)

// Interactions answers Discord when someone presses a button. Every request
// must carry Discord's signature.
func (b *Bot) Interactions(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 256<<10))
	if err != nil {
		http.Error(w, "request too large", http.StatusRequestEntityTooLarge)
		return
	}
	sig, err := hex.DecodeString(r.Header.Get("X-Signature-Ed25519"))
	if err != nil || len(sig) != ed25519.SignatureSize {
		http.Error(w, "invalid request signature", http.StatusUnauthorized)
		return
	}
	key, err := b.publicKey(r.Context())
	if err != nil {
		b.log.ErrorContext(r.Context(), "discord bot: no key to check Discord's signature with", "err", err)
		http.Error(w, "not ready", http.StatusServiceUnavailable)
		return
	}
	if !ed25519.Verify(key, append([]byte(r.Header.Get("X-Signature-Timestamp")), body...), sig) {
		http.Error(w, "invalid request signature", http.StatusUnauthorized)
		return
	}
	var in interaction
	if err := json.Unmarshal(body, &in); err != nil {
		http.Error(w, "invalid request", http.StatusBadRequest)
		return
	}
	var out response
	switch in.Type {
	case interactionPing:
		out.Type = respondPong
	case interactionComponent:
		out = b.answer(r.Context(), in)
	default:
		http.Error(w, "unknown interaction", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	_ = json.NewEncoder(w).Encode(out)
}

// Signing up takes a press on the post and then choices in a message only that
// member sees. Those carry what was chosen so far in their custom IDs:
//
//	role:<role>                                       on the post
//	char:<post>:<role>                                pick a character
//	spec:<post>:<role>:<character>                    pick a spec
//	going|late|maybe:<post>:<role>:<character>:<spec> sign up
//	leave:<post>                                      withdraw
type choice struct {
	post, role, character, spec string
}

var statuses = map[string]string{"going": store.SignupGoing, "late": store.SignupLate, "maybe": store.SignupTentative}

func (b *Bot) answer(ctx context.Context, in interaction) response {
	action, rest, _ := strings.Cut(in.Data.CustomID, ":")
	parts := append(strings.Split(rest, ":"), "", "", "", "")
	picked := ""
	if len(in.Data.Values) > 0 {
		picked = in.Data.Values[0]
	}
	c := choice{post: parts[0], role: parts[1], character: parts[2], spec: parts[3]}
	kind := respondUpdate
	switch action {
	case "role":
		// On the post, which everyone sees: answer with a new, private message.
		kind, c = respondMessage, choice{post: in.Message.ID, role: parts[0]}
	case "char":
		c.character, c.spec = picked, ""
	case "spec":
		c.spec = picked
	}
	m, err := b.signUp(ctx, in, action, c)
	if err != nil {
		var known *domain.Error
		if !errors.As(err, &known) {
			b.log.ErrorContext(ctx, "discord bot: answering a button failed", "err", err)
			m = say("Something went wrong. Please try again, or sign up on the calendar.")
		} else {
			m = say("⚠️ " + escape(reason(known)))
		}
	}
	if kind == respondMessage {
		m.Flags = flagEphemeral
	}
	m.AllowedMentions = mentions{Parse: []string{}}
	m.Embeds = []richEmbed{}
	return response{Type: kind, Data: &m}
}

// reason is an error as one sentence.
func reason(e *domain.Error) string {
	msg := e.Msg
	if len(e.Fields) > 0 {
		msg = e.Fields[0].Message
	}
	if msg == "" {
		return "That didn't work."
	}
	return strings.ToUpper(msg[:1]) + msg[1:] + "."
}

func say(text string, buttons ...component) message {
	m := message{Content: text, Components: []component{}}
	if len(buttons) > 0 {
		m.Components = append(m.Components, row(buttons...))
	}
	return m
}

func (b *Bot) signUp(ctx context.Context, in interaction, action string, c choice) (message, error) {
	guild, err := b.domain.DiscordGuild(ctx)
	if err != nil {
		return message{}, err
	}
	if in.GuildID != guild || guild == "" || in.Member.User.ID == "" {
		return say("Sign-ups only work in the guild's own Discord server."), nil
	}
	night, err := b.domain.DiscordNight(ctx, c.post)
	if err != nil {
		return message{}, err
	}
	if night == nil || night.Gone {
		return say("This run isn't on the calendar any more."), nil
	}
	view := link("View run", b.runURL(night))
	actor, err := b.domain.DiscordMember(ctx, in.Member.User.ID)
	if err != nil {
		return message{}, err
	}
	if actor == nil {
		return say("**You haven't signed in to the calendar yet.**\nSign in with Discord and add your characters there. After that you can sign up right here.",
			link("Sign in to the calendar", b.appURL+"/auth/login?return="+url.QueryEscape("/characters"))), nil
	}
	if !actor.Active {
		return say("Your account on the calendar is turned off. Ask an officer to turn it back on."), nil
	}
	if night.Roster.Cancellation != nil {
		return say("This run was cancelled.", view), nil
	}
	if !night.Roster.Open {
		return say("Sign-ups for this run are closed.", view), nil
	}
	if night.Roster.Started {
		return say("This run has started, so its roster is locked.", view), nil
	}
	var mine *domain.SignupDTO
	for i := range night.Roster.Signups {
		if night.Roster.Signups[i].User.ID == actor.ID {
			mine = &night.Roster.Signups[i]
		}
	}

	if action == "leave" {
		if _, err := b.domain.Withdraw(ctx, *actor, night.EventID, night.Occurrence()); err != nil {
			return message{}, err
		}
		return say("You're off the roster of **"+escape(night.Run.Title)+"**.", view), nil
	}

	characters, err := b.domain.Characters(ctx, *actor)
	if err != nil {
		return message{}, err
	}
	if len(characters) == 0 {
		return say("**You don't have any characters on the calendar yet.**\nAdd them there first. After that you can sign up right here.",
			link("Add characters", b.appURL+"/characters")), nil
	}
	if status, ok := statuses[action]; ok {
		return b.confirm(ctx, *actor, night, mine, characters, c, status, view)
	}
	return b.ask(night, mine, characters, c, view), nil
}

// confirm signs the member up with what they chose.
func (b *Bot) confirm(ctx context.Context, actor authz.Actor, night *domain.DiscordNight, mine *domain.SignupDTO,
	characters []domain.CharacterDTO, c choice, status string, view component) (message, error) {
	i := slices.IndexFunc(characters, func(ch domain.CharacterDTO) bool { return ch.ID == c.character })
	if i < 0 || !slices.Contains(specsFor(&characters[i], c.role), c.spec) {
		return b.ask(night, mine, characters, choice{post: c.post, role: c.role}, view), nil // changed meanwhile
	}
	ch := &characters[i]
	in := domain.SignupInput{CharacterName: ch.Name, Class: ch.Class, Spec: c.spec, Status: status}
	if mine != nil {
		in.Note = mine.Note
	}
	roster, err := b.domain.SignUp(ctx, actor, night.EventID, night.Occurrence(), in)
	if err != nil {
		return message{}, err
	}
	text := fmt.Sprintf("%s **You're signed up for %s** with %s, %s.", b.symbol("Yes"), escape(night.Run.Title), escape(ch.Name), b.namedSpec(c.spec, ch.Class))
	switch status {
	case store.SignupLate:
		text += "\nThe raid leader knows you'll be late."
	case store.SignupTentative:
		text += "\nYou're down as a maybe, which doesn't hold a spot."
	}
	for _, s := range roster.Signups {
		if s.User.ID == actor.ID && s.Standby {
			text += "\nThe run is full, so you're on standby and move up when a spot opens."
		}
	}
	return say(text, button(styleDanger, "Withdraw", "leave:"+c.post).with(b.symbol("No")), view), nil
}

// ask shows the dropdowns for the character and spec, with what was chosen so
// far or the most likely choice.
func (b *Bot) ask(night *domain.DiscordNight, mine *domain.SignupDTO, characters []domain.CharacterDTO, c choice, view component) message {
	var able []domain.CharacterDTO
	for i := range characters {
		if len(specsFor(&characters[i], c.role)) > 0 {
			able = append(able, characters[i])
		}
	}
	head := fmt.Sprintf("**%s** · %s", escape(night.Run.Title), when(night.Run.StartUTC))
	leave := button(styleDanger, "Withdraw", "leave:"+c.post).with(b.symbol("No"))
	if mine != nil {
		head += fmt.Sprintf("\nYou're signed up with %s, %s.", escape(mine.CharacterName), b.namedSpec(mine.Spec, mine.Class))
	}
	if len(able) == 0 {
		buttons := []component{link("My characters", b.appURL+"/characters")}
		if mine != nil {
			buttons = append(buttons, leave)
		}
		return say(fmt.Sprintf("%s\nNone of your characters has a main or off spec for %s. You can change that on the calendar.", head, roleName(c.role)), buttons...)
	}

	chosen := &able[0]
	for i := range able {
		if able[i].ID == c.character || (c.character == "" && mine != nil && strings.EqualFold(able[i].Name, mine.CharacterName)) {
			chosen = &able[i]
		}
	}
	specs := specsFor(chosen, c.role)
	spec := specs[0]
	if slices.Contains(specs, c.spec) {
		spec = c.spec
	}
	characterMenu := component{Type: typeSelect, CustomID: "char:" + c.post + ":" + c.role, Placeholder: "Character"}
	for i := range able {
		if len(characterMenu.Options) == maxOptions {
			break
		}
		ch := &able[i]
		about := wow.ClassName(ch.Class)
		if ch.Level > 0 {
			about = fmt.Sprintf("Level %d %s", ch.Level, about)
		}
		characterMenu.Options = append(characterMenu.Options, option{Label: ch.Name, Value: ch.ID, Description: about, Default: ch.ID == chosen.ID,
			Emoji: b.gameEmoji("", ch.Class)})
	}
	specMenu := component{Type: typeSelect, CustomID: "spec:" + c.post + ":" + c.role + ":" + chosen.ID, Placeholder: "Spec"}
	for _, id := range specs {
		o := option{Label: wow.SpecName(id), Value: id, Default: id == spec, Emoji: b.gameEmoji(id, chosen.Class)}
		switch id {
		case chosen.Spec:
			o.Description = "Main spec"
		case chosen.OffSpec:
			o.Description = "Off spec"
		}
		specMenu.Options = append(specMenu.Options, o)
	}
	rest := ":" + strings.Join([]string{c.post, c.role, chosen.ID, spec}, ":")
	buttons := []component{
		button(styleSuccess, "Sign up", "going"+rest).with(b.symbol("Yes")),
		button(styleSecondary, "I'll be late", "late"+rest),
		button(styleSecondary, "Maybe", "maybe"+rest).with(b.symbol("Maybe")),
	}
	if mine != nil {
		buttons[0].Label = "Save"
		buttons = append(buttons, leave)
	}
	m := say(head + "\nSign up as " + roleName(c.role) + ":")
	m.Components = append(m.Components, row(characterMenu), row(specMenu), row(buttons...))
	return m
}

// specsFor lists the character's specs for a role, main first: its main and
// off spec, or any its class has while it has none.
func specsFor(ch *domain.CharacterDTO, role string) []string {
	have := []string{ch.Spec, ch.OffSpec}
	if ch.Spec == "" {
		have = wow.SpecsOf(ch.Class)
	}
	return slices.DeleteFunc(have, func(id string) bool {
		r, ok := wow.SpecRole(ch.Class, id)
		return !ok || r != role
	})
}
