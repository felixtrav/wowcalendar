package discordbot

import (
	"cmp"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// The parts of a message the bot uses:
// https://docs.discord.com/developers/resources/message and
// https://docs.discord.com/developers/components/reference
type (
	message struct {
		Content    string      `json:"content"`
		Embeds     []richEmbed `json:"embeds"`
		Components []component `json:"components"`
		Flags      int         `json:"flags,omitempty"`
		// AllowedMentions keeps names from pinging anyone.
		AllowedMentions mentions `json:"allowed_mentions"`
		// Nonce makes Discord return the first message when one is sent twice.
		Nonce        string `json:"nonce,omitempty"`
		EnforceNonce bool   `json:"enforce_nonce,omitempty"`
	}
	mentions struct {
		Parse []string `json:"parse"`
	}
	richEmbed struct {
		Title       string  `json:"title"`
		URL         string  `json:"url,omitempty"`
		Description string  `json:"description"`
		Color       int     `json:"color"`
		Fields      []field `json:"fields,omitempty"`
	}
	field struct {
		Name   string `json:"name"`
		Value  string `json:"value"`
		Inline bool   `json:"inline,omitempty"`
	}
	component struct {
		Type        int         `json:"type"`
		Components  []component `json:"components,omitempty"`
		Style       int         `json:"style,omitempty"`
		Label       string      `json:"label,omitempty"`
		CustomID    string      `json:"custom_id,omitempty"`
		URL         string      `json:"url,omitempty"`
		Placeholder string      `json:"placeholder,omitempty"`
		Options     []option    `json:"options,omitempty"`
		Emoji       *emoji      `json:"emoji,omitempty"`
	}
	option struct {
		Label       string `json:"label"`
		Value       string `json:"value"`
		Description string `json:"description,omitempty"`
		Default     bool   `json:"default,omitempty"`
		Emoji       *emoji `json:"emoji,omitempty"`
	}
)

const (
	typeRow, typeButton, typeSelect = 1, 2, 3

	stylePrimary, styleSecondary, styleSuccess, styleDanger, styleLink = 1, 2, 3, 4, 5

	flagEphemeral = 1 << 6 // only whoever pressed the button sees it

	maxFieldValue = 1024
	maxOptions    = 25
	// maxRoster bounds the names of one post; Discord allows 6,000 characters
	// for everything together.
	maxRoster = 5000

	// blank keeps an empty line where Discord would trim it.
	blank = "\u200b"

	defaultColor = 0xc79c3e
	goneColor    = 0x80848e
)

func row(c ...component) component { return component{Type: typeRow, Components: c} }

func button(style int, label, id string) component {
	return component{Type: typeButton, Style: style, Label: label, CustomID: id}
}

func link(label, to string) component {
	return component{Type: typeButton, Style: styleLink, Label: label, URL: to}
}

// roles in the order posts show them.
var roles = []struct{ id, one, many string }{
	{"tank", "Tank", "Tanks"},
	{"healer", "Healer", "Healers"},
	{"dps", "DPS", "DPS"},
}

func roleName(id string) string {
	for _, r := range roles {
		if r.id == id {
			return r.one
		}
	}
	return id
}

// with puts an emoji in front of a button's label.
func (c component) with(e *emoji) component {
	c.Emoji = e
	return c
}

var escaper = strings.NewReplacer(`\`, `\\`, `*`, `\*`, `_`, `\_`, `~`, `\~`, "`", "\\`", `|`, `\|`,
	`<`, `\<`, `>`, `\>`, `[`, `\[`, `]`, `\]`, `(`, `\(`, `)`, `\)`, `#`, `\#`, `@`, `\@`, `:`, `\:`, "\n", " ")

// escape keeps Discord from reading formatting, links or mentions into a name.
func escape(s string) string { return escaper.Replace(s) }

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// runURL is the night's page on the calendar.
func (b *Bot) runURL(n *domain.DiscordNight) string {
	u := b.appURL + "/events/" + n.EventID
	if at := n.Occurrence(); at != nil {
		u += "?occurrence=" + url.QueryEscape(at.Format(time.RFC3339))
	}
	return u
}

// when shows a time in each reader's own time zone.
func when(t time.Time) string { return fmt.Sprintf("<t:%d:F>", t.Unix()) }

// render is the public post about a night.
func (b *Bot) render(n *domain.DiscordNight, color int) message {
	run := &n.Run
	kind, _ := wow.RunTypeByID(run.RunType)
	name := run.Title
	if name == kind.Name {
		name = strings.TrimSuffix(name, fmt.Sprintf(" (%d)", kind.Size)) // the size comes first here
	}
	e := richEmbed{Title: truncate(fmt.Sprintf("(%d) %s", kind.Size, name), 250), URL: b.runURL(n), Color: color}
	m := message{AllowedMentions: mentions{Parse: []string{}}, Components: []component{}}
	if n.Gone {
		e.URL, e.Color = "", goneColor
		e.Description = blank + "\n📅 **" + when(run.StartUTC) + "**\n" + b.symbol("No").String() + " **This run was cancelled.**"
		m.Embeds = []richEmbed{e}
		return m
	}

	// Discord shows these times in each reader's own time zone. It does so in
	// the description but not in titles.
	lines := []string{blank, fmt.Sprintf("📅 **%s** (<t:%d:R>)", when(run.StartUTC), run.StartUTC.Unix())}
	if i, ok := wow.InstanceByID(run.InstanceID); ok && i.Name != run.Title {
		lines = append(lines, "📍 "+i.Name)
	}
	lines = append(lines, "", fmt.Sprintf("%s %s\u2003\u2003👥 **%d/%d**", b.symbol("RaidLeader"), person(n, run.Owner), n.Roster.Filled, n.Roster.Size))
	if run.Status == "tentative" {
		lines = append(lines, b.symbol("Maybe").String()+" *Not confirmed yet*")
	}
	if !n.Roster.Open {
		lines = append(lines, "🔒 **Sign-ups are closed.**")
	}
	if e.Fields = b.rosterFields(n); len(e.Fields) > 0 {
		lines = append(lines, blank)
	}
	e.Description = strings.Join(lines, "\n")
	m.Embeds = []richEmbed{e}

	view := link("View run", b.runURL(n))
	if n.Roster.Open {
		buttons := []component{}
		for _, id := range []string{"tank", "dps", "healer"} {
			buttons = append(buttons, button(stylePrimary, roleName(id), "role:"+id).with(b.symbol(roleName(id))))
		}
		m.Components = append(m.Components, row(append(buttons, view)...))
	} else {
		m.Components = append(m.Components, row(view))
	}
	return m
}

// person mentions someone, which shows their name on Discord and pings nobody
// from inside an embed. People without a Discord account go by their name.
func person(n *domain.DiscordNight, u domain.UserRef) string {
	if id := n.Mentions[u.ID]; id != "" {
		return "<@" + id + ">"
	}
	return cmp.Or(escape(u.Name), "Unknown")
}

// rosterFields lists who comes, by role, and below that who may not.
func (b *Bot) rosterFields(n *domain.DiscordNight) []field {
	line := func(s domain.SignupDTO) string {
		out := b.specIcon(s.Spec, s.Class) + " " + person(n, s.User)
		if s.Status == store.SignupLate {
			out += " (late)"
		}
		return out
	}
	coming := map[string][]string{}
	var standby, maybe []string
	for _, s := range n.Roster.Signups {
		switch {
		case s.Standby:
			standby = append(standby, line(s))
		case s.Status == store.SignupGoing || s.Status == store.SignupLate:
			coming[s.Role] = append(coming[s.Role], line(s))
		case s.Status == store.SignupTentative:
			maybe = append(maybe, line(s))
		}
	}
	room := maxRoster
	var fields []field
	for _, role := range roles {
		fields = append(fields, listFields(b.symbol(role.one).String()+" "+role.many, coming[role.id], &room)...)
	}
	fields = append(fields, listFields("⏳ Standby", standby, &room)...)
	return append(fields, listFields(b.symbol("Maybe").String()+" Maybe", maybe, &room)...)
}

func specClass(spec, class string) string {
	if spec == "" {
		return wow.ClassName(class)
	}
	return wow.SpecName(spec) + " " + wow.ClassName(class)
}

// listFields puts lines in one field, or more where they don't fit. room is
// what is left for all of them; past it, lines are only counted.
func listFields(name string, lines []string, room *int) []field {
	if len(lines) == 0 {
		return nil
	}
	fields := []field{{Name: fmt.Sprintf("%s (%d)", name, len(lines))}}
	size := 0
	for i, l := range lines {
		n := utf8.RuneCountInString(l) + 1
		if *room < n+20 {
			l = fmt.Sprintf("… and %d more", len(lines)-i)
			n = utf8.RuneCountInString(l) + 1
		}
		if size+n > maxFieldValue {
			fields, size = append(fields, field{Name: blank}), 0
		}
		f := &fields[len(fields)-1]
		if f.Value != "" {
			f.Value += "\n"
		}
		f.Value += l
		size += n
		*room -= n
		if strings.HasPrefix(l, "…") {
			break
		}
	}
	return fields
}

// parseColor reads "#rrggbb".
func parseColor(hex string) int {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	if err != nil {
		return defaultColor
	}
	return int(cmp.Or(n, 1)) // Discord takes 0 for no color
}
