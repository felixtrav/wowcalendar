package discordbot

import (
	"context"
	"embed"
	"encoding/base64"
	"net/http"
	"strings"
	"time"

	"github.com/felixtrav/wow-calendar/internal/wow"
)

// emojiFiles has a picture per spec, on the color of its class. Discord lets
// an application have emoji of its own, which need no permission to use:
// https://docs.discord.com/developers/resources/emoji
// They are drawn by web/scripts/spec-emoji.mjs.
//
//go:embed emoji/*.png
var emojiFiles embed.FS

// emoji is one as messages refer to it. Standard ones have no ID.
type emoji struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
}

// emojiName is what a spec's emoji is called, which Discord shows when
// pointing at it: "ProtectionWarrior".
func emojiName(spec, class string) string {
	return strings.ReplaceAll(wow.TitleCase(spec+"-"+class), " ", "")
}

// specEmoji is nil until the emoji was uploaded, and for unknown specs.
func (b *Bot) specEmoji(spec, class string) *emoji {
	b.mu.Lock()
	defer b.mu.Unlock()
	name := emojiName(spec, class)
	if id := b.emoji[name]; id != "" {
		return &emoji{ID: id, Name: name}
	}
	return nil
}

// specIcon is a spec's emoji within a text, or else its name.
func (b *Bot) specIcon(spec, class string) string {
	if e := b.specEmoji(spec, class); e != nil {
		return "<:" + e.Name + ":" + e.ID + ">"
	}
	return "**" + specClass(spec, class) + "**"
}

// namedSpec is a spec's name with its emoji, if there is one.
func (b *Bot) namedSpec(spec, class string) string {
	if b.specEmoji(spec, class) == nil {
		return specClass(spec, class)
	}
	return b.specIcon(spec, class) + " " + specClass(spec, class)
}

// uploadEmoji gives the application the emoji it lacks. Posts name specs in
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
	files, err := emojiFiles.ReadDir("emoji")
	if err != nil {
		return err
	}
	for _, f := range files {
		name := strings.TrimSuffix(f.Name(), ".png")
		if ids[name] != "" {
			continue
		}
		data, err := emojiFiles.ReadFile("emoji/" + f.Name())
		if err != nil {
			return err
		}
		var added emoji
		image := "data:image/png;base64," + base64.StdEncoding.EncodeToString(data)
		if err := b.api.do(ctx, http.MethodPost, path, map[string]string{"name": name, "image": image}, &added); err != nil {
			return err
		}
		ids[name] = added.ID
	}
	return nil
}
