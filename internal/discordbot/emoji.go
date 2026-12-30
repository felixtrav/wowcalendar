package discordbot

import (
	"context"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/felixtrav/wow-calendar/icons"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// emoji is one as messages refer to it. Standard ones have no ID.
type emoji struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// emojiName is what the emoji of a spec is called, or of a class without one.
// Discord shows it when pointing at the emoji: "ProtectionWarrior".
func emojiName(spec, class string) string {
	return strings.ReplaceAll(wow.TitleCase(spec+"-"+class), " ", "")
}

// gameEmoji is the emoji of a spec, or of a class without one. It is nil until
// it was uploaded, and for unknown specs.
func (b *Bot) gameEmoji(spec, class string) *emoji {
	b.mu.Lock()
	defer b.mu.Unlock()
	name := emojiName(spec, class)
	if id := b.emoji[name]; id != "" {
		return &emoji{ID: id, Name: name}
	}
	return nil
}

// String is the emoji within a text.
func (e *emoji) String() string {
	if e.ID == "" {
		return e.Name
	}
	return "<:" + e.Name + ":" + e.ID + ">"
}

// symbols are the game's pictures that aren't about a class, and the standard
// emoji that stand in for them until they were uploaded.
var symbols = []struct{ name, group, picture, standard string }{
	{"Tank", "roles", "tank-large", "🛡️"},
	{"Healer", "roles", "healer-large", "💚"},
	{"DPS", "roles", "dps-large", "⚔️"},
	{"RaidLeader", "roles", "leader-large", "👑"},
	{"Yes", "ui", "check-large", "✅"},
	{"No", "ui", "cross-large", "❌"},
	{"Maybe", "ui", "question-large", "❔"},
	{"Loot", "ui", "need", "🎲"},
	{"GroupFinder", "ui", "lfg", "👥"},
}

func (b *Bot) symbol(name string) *emoji {
	b.mu.Lock()
	defer b.mu.Unlock()
	if id := b.emoji[name]; id != "" {
		return &emoji{ID: id, Name: name}
	}
	for _, s := range symbols {
		if s.name == name {
			return &emoji{Name: s.standard}
		}
	}
	return nil
}

// specIcon is a spec's emoji within a text, or else its name.
func (b *Bot) specIcon(spec, class string) string {
	if e := b.gameEmoji(spec, class); e != nil {
		return e.String()
	}
	return "**" + specClass(spec, class) + "**"
}

// namedSpec is a spec's name with its emoji, if there is one.
func (b *Bot) namedSpec(spec, class string) string {
	if e := b.gameEmoji(spec, class); e != nil {
		return e.String() + " " + specClass(spec, class)
	}
	return specClass(spec, class)
}

// uploadEmoji gives the application the emoji it lacks. An application has
// emoji of its own, which need no permission to use:
// https://docs.discord.com/developers/resources/emoji Until then, posts
// name specs in words. Only Run uses it.
func (b *Bot) uploadEmoji(ctx context.Context) {
	if b.emojiDone || time.Now().Before(b.emojiRetry) {
		return
	}
	b.emojiRetry = time.Now().Add(pause)
	if err := b.addEmoji(ctx); err != nil {
		if ctx.Err() == nil {
			b.log.WarnContext(ctx, "discord bot: uploading the icons failed; posts do without for now", "err", err)
		}
		return
	}
	b.emojiDone = true
}

func (b *Bot) addEmoji(ctx context.Context) error {
	var app application
	if err := b.api.do(ctx, http.MethodGet, "/applications/@me", nil, &app); err != nil {
		return err
	}
	path := "/applications/" + app.ID + "/emojis"
	var have struct {
		Items []emoji `json:"items"`
	}
	if err := b.api.do(ctx, http.MethodGet, path, nil, &have); err != nil {
		return err
	}
	ids := map[string]string{}
	for _, e := range have.Items {
		ids[e.Name] = e.ID
	}
	// What there is can be used even if adding the rest fails.
	defer func() {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.emoji = ids
	}()
	add := func(name, group, picture string) error {
		if ids[name] != "" {
			return nil
		}
		data, mediaType, err := icons.Read(group, picture)
		if err != nil {
			return err
		}
		var added emoji
		image := "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(data)
		if err := b.api.do(ctx, http.MethodPost, path, map[string]string{"name": name, "image": image}, &added); err != nil {
			return err
		}
		ids[name] = added.ID
		return nil
	}
	for _, s := range symbols {
		if err := add(s.name, s.group, s.picture); err != nil {
			return err
		}
	}
	for _, class := range wow.Classes {
		for _, spec := range append([]string{""}, wow.SpecsOf(class)...) {
			if err := add(emojiName(spec, class), class, spec); err != nil {
				return err
			}
		}
	}
	return nil
}
