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
func (e *emoji) String() string { return "<:" + e.Name + ":" + e.ID + ">" }

// classAndSpec are both emoji within a text, or else the names.
func (b *Bot) classAndSpec(spec, class string) string {
	c, s := b.gameEmoji("", class), b.gameEmoji(spec, class)
	if c == nil || s == nil || spec == "" {
		return "**" + specClass(spec, class) + "**"
	}
	return c.String() + " " + s.String()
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
// https://docs.discord.com/developers/resources/emoji Posts name specs in
// words until then. Only Run uses it.
func (b *Bot) uploadEmoji(ctx context.Context) {
	if b.emojiDone || time.Now().Before(b.emojiRetry) {
		return
	}
	b.emojiRetry = time.Now().Add(pause)
	if err := b.addEmoji(ctx); err != nil {
		if ctx.Err() == nil {
			b.log.WarnContext(ctx, "discord bot: uploading the spec icons failed; posts use names for now", "err", err)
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
	for _, class := range wow.Classes {
		for _, spec := range append([]string{""}, wow.SpecsOf(class)...) {
			name := emojiName(spec, class)
			if ids[name] != "" {
				continue
			}
			data, mediaType, err := icons.Read(class, spec)
			if err != nil {
				return err
			}
			var added emoji
			image := "data:" + mediaType + ";base64," + base64.StdEncoding.EncodeToString(data)
			if err := b.api.do(ctx, http.MethodPost, path, map[string]string{"name": name, "image": image}, &added); err != nil {
				return err
			}
			ids[name] = added.ID
		}
	}
	return nil
}
