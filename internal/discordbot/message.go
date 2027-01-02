package discordbot

import (
	"cmp"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode"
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
	// Discord allows 6,000 characters for everything together.
	maxEmbed = 6000
	// maxRoster bounds the names of one post, which also keeps it within 25
	// fields.
	maxRoster = 4000
	// maxNotes keeps long raid notes from burying the roster; the run's page
	// has all of them.
	maxNotes = 1000

	// blank keeps an empty line where Discord would trim it.
	blank = "\u200b"

	defaultColor   = 0xc79c3e
	cancelledColor = 0x80848e
)

// rule stands in for a horizontal line, which embeds don't have: crossed-out
// spaces. Em spaces are as wide as the text is high, 14 pixels, and an embed
// has room for 484 on a computer. Browsers don't cross out spaces at the end of
// a line, hence the invisible word joiners around them.
var rule = "~~\u2060" + strings.Repeat("\u2003", 34) + "\u2060~~"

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
	`<`, `\<`, `>`, `\>`, `[`, `\[`, `]`, `\]`, `#`, `\#`, `@`, `\@`, `:`, `\:`, "\n", " ")

// escape keeps Discord from reading formatting, links or mentions into a name.
// Parentheses stay as they are: Discord shows the backslash in a link's text, and
// without square brackets they mean nothing.
func escape(s string) string { return escaper.Replace(s) }

func truncate(s string, n int) string {
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}

// runURL is the night's page on the calendar.
func (b *Bot) runURL(n *domain.DiscordNight) string { return b.nightURL(n, "") }

// nightURL is a page below runURL, such as "/comp".
func (b *Bot) nightURL(n *domain.DiscordNight, page string) string {
	u := b.appURL + "/events/" + n.EventID + page
	if at := n.Occurrence(); at != nil {
		u += "?occurrence=" + url.QueryEscape(at.Format(time.RFC3339))
	}
	return u
}

// runName is what Discord calls a run: its raid or dungeon, whatever the run's
// own name, which only stands in when neither is chosen.
func runName(run *domain.EventDTO) string {
	if i, ok := wow.InstanceByID(run.InstanceID); ok {
		return i.Name
	}
	return run.Title
}

// links go at the bottom of a post, below an empty line.
func (b *Bot) links(n *domain.DiscordNight) string {
	out := "**[Web View](" + b.runURL(n) + ")**"
	if i, ok := wow.InstanceByID(n.Run.InstanceID); ok && i.Kind == wow.Raid {
		out += " · **[Drops](" + b.appURL + "/raids/" + i.ID + ")**"
	}
	if n.Roster.Comp != nil {
		out += " · **[Raid Comp](" + b.nightURL(n, "/comp") + ")**"
	}
	return out
}

// when shows a time in each reader's own time zone.
func when(t time.Time) string { return fmt.Sprintf("<t:%d:F>", t.Unix()) }

// render is the public post about a night that isn't Gone.
func (b *Bot) render(n *domain.DiscordNight, color int) message {
	run := &n.Run
	kind, _ := wow.RunTypeByID(run.RunType)
	name := runName(run)
	if name == kind.Name {
		name = strings.TrimSuffix(name, fmt.Sprintf(" (%d)", kind.Size)) // the size comes first here
	}
	e := richEmbed{Title: truncate(fmt.Sprintf("(%d) %s", kind.Size, name), 250), URL: b.runURL(n), Color: color}
	m := message{AllowedMentions: mentions{Parse: []string{}}, Components: []component{}}
	if c := n.Roster.Cancellation; c != nil {
		// Nothing else about it matters any more; the title links to the run.
		e.Color = cancelledColor
		e.Description = b.symbol("No").String() + " **This run was cancelled.**"
		if c.Reason != "" {
			e.Description += "\n" + escape(c.Reason)
		}
		m.Embeds = []richEmbed{e}
		return m
	}
	// A real title can't show the date in each reader's own time zone; a heading
	// looks the same and can.
	title := "### [" + escape(e.Title) + "](" + e.URL + ")"
	e.Title, e.URL = "", ""
	title += fmt.Sprintf(" · <t:%d:D>", run.StartUTC.Unix())
	if !n.Roster.Open || n.Roster.Started { // nobody can sign up
		title += " 🔒"
	}
	title += "\n"

	e.Fields = b.rosterFields(n)
	leader := "\n" + b.leaderLine(n)
	if len(e.Fields) > 0 {
		leader += "\n" + blank // an empty line between the two
	}
	e.Fields = append(e.Fields, field{Name: blank, Value: b.links(n)})
	e.Description = title + b.whenLines(n) + "\n" + rule
	// Notes get what the rest leaves of the 6,000 characters.
	if notes := strings.TrimSpace(run.Description); notes != "" {
		room := maxEmbed - utf8.RuneCountInString(e.Description+"\n\n"+rule+leader)
		for _, f := range e.Fields {
			room -= utf8.RuneCountInString(f.Name + f.Value)
		}
		if room > 1 {
			e.Description += "\n" + truncate(notes, min(room, maxNotes)) + "\n" + rule
		}
	}
	e.Description += leader
	m.Embeds = []richEmbed{e}

	view := link("View run", b.runURL(n))
	if n.Roster.Open && !n.Roster.Started {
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

// whenLines goes right below the title. Discord shows the times in each
// reader's own time zone.
func (b *Bot) whenLines(n *domain.DiscordNight) string {
	run, at := &n.Run, n.Run.StartUTC.Unix()
	lines := []string{fmt.Sprintf("🕒 **<t:%d:t> - <t:%d:t>**\u2003⏳ <t:%d:R>", at, run.EndUTC.Unix(), at)}
	if run.Status == "tentative" {
		lines = append(lines, b.symbol("Maybe").String()+" *Not confirmed yet*")
	}
	return strings.Join(lines, "\n")
}

// leaderLine is who leads a run, how full it is and how loot is handed out. The
// loot type links to the soft reserve sheet. It is text, as Discord leaves a gap
// above fields, but spaced out to line up with the roster's columns.
func (b *Bot) leaderLine(n *domain.DiscordNight) string {
	run := &n.Run
	leader := person(n, run.Owner)
	plain := leader
	if n.Mentions[run.Owner.ID] != "" {
		plain = "@" + run.Owner.Name
	}
	count := headcount(n.Roster)
	out := inColumn(b.symbol("RaidLeader").String()+" "+leader, plain) +
		b.symbol("GroupFinder").String() + " " + count
	loot := wow.LootSystemName(run.LootSystem)
	// A bracket would end the link early.
	sheet := strings.NewReplacer("(", "%28", ")", "%29").Replace(run.SoftReserveURL)
	if sheet != "" && utf8.RuneCountInString(sheet) < maxFieldValue-200 {
		// The arrow tells it is a link. Discord would turn the more usual ↗ into a
		// large emoji.
		loot = "[" + cmp.Or(loot, "Soft reserves") + " ⇗](" + sheet + ")"
	}
	if loot != "" {
		out += inColumn("", strings.ReplaceAll(count, "*", "")) + b.symbol("Loot").String() + " " + loot
	}
	return out
}

// inColumn fills a text up to where the next of the three columns starts on a
// computer. The text is an icon and then what reads as plain. Discord doesn't
// tell how wide text gets, so this is close rather than exact.
func inColumn(text, plain string) string {
	const (
		column = 164.0 // a third of the 484 pixels, and the 8 between columns
		em     = 14.0
	)
	width := 1.375*em + textWidth(" "+plain)*em
	quarters := int(max(column-width, em)/(em/4) + 0.5)
	return text + strings.Repeat("\u2003", quarters/4) + strings.Repeat("\u2005", quarters%4)
}

// textWidth is about how wide a text is in a font like Discord's, in em.
func textWidth(s string) float64 {
	width := 0.0
	for _, r := range s {
		switch {
		case strings.ContainsRune("ijlI.,:;'|!", r):
			width += 0.25
		case strings.ContainsRune(" ftr/()-", r):
			width += 0.33
		case r == '@' || strings.ContainsRune("mwMW", r):
			width += 0.87
		case unicode.IsUpper(r):
			width += 0.66
		case r >= 0x1100: // such as Chinese and Korean
			width++
		default:
			width += 0.56
		}
	}
	return width
}

// headcount is how many of a run's spots are taken, "12/40". Whoever may still
// come but holds no spot is counted apart: "12/40 (+3)".
func headcount(r *domain.RosterDTO) string {
	spare := 0
	for _, s := range r.Signups {
		if s.Standby || s.Status == store.SignupTentative || s.Status == store.SignupBench {
			spare++
		}
	}
	out := fmt.Sprintf("**%d/%d**", r.Filled, r.Size)
	if spare > 0 {
		out += fmt.Sprintf(" (+%d)", spare)
	}
	return out
}

// person mentions someone, which shows their name on Discord and pings nobody
// from inside an embed. People without a Discord account go by their name.
func person(n *domain.DiscordNight, u domain.UserRef) string {
	if id := n.Mentions[u.ID]; id != "" {
		return "<@" + id + ">"
	}
	return cmp.Or(escape(u.Name), "Unknown")
}

// rosterFields lists who comes in columns, and below that who may not. Roles
// nobody plays are left out. Tanks come first with healers below them, or next
// to them while there is no DPS; then melee and ranged. Phones show columns
// below each other.
func (b *Bot) rosterFields(n *domain.DiscordNight) []field {
	line := func(s domain.SignupDTO) string {
		out := b.specIcon(s.Spec, s.Class) + " " + person(n, s.User)
		if s.Status == store.SignupLate {
			out += " (late)"
		}
		return out
	}
	var tanks, healers, melee, ranged, standby, maybe []string
	for _, s := range n.Roster.Signups {
		switch {
		case s.Standby:
			standby = append(standby, line(s))
		case s.Status == store.SignupGoing || s.Status == store.SignupLate:
			switch {
			case s.Role == "tank":
				tanks = append(tanks, line(s))
			case s.Role == "healer":
				healers = append(healers, line(s))
			case wow.Ranged(s.Class, s.Spec):
				ranged = append(ranged, line(s))
			default:
				melee = append(melee, line(s))
			}
		case s.Status == store.SignupTentative:
			maybe = append(maybe, line(s))
		}
	}
	room := maxRoster
	head := func(symbol, name string, people []string) string {
		return fmt.Sprintf("%s %s (%d)", symbol, name, len(people))
	}
	var cols []column
	add := func(symbol, name string, people []string) {
		if len(people) > 0 {
			cols = append(cols, column{head(b.symbol(symbol).String(), name, people), cut(people, &room)})
		}
	}
	add("Tank", "Tanks", tanks)
	if len(tanks) > 0 && len(healers) > 0 && len(melee)+len(ranged) > 0 {
		first := &cols[0]
		first.lines = append(first.lines, blank, "**"+head(b.symbol("Healer").String(), "Healers", healers)+"**")
		first.lines = append(first.lines, cut(healers, &room)...)
	} else {
		add("Healer", "Healers", healers)
	}
	add("DPS", "Melee", melee)
	add("DPS", "Ranged", ranged)
	var fields []field
	if len(cols) > 0 {
		for len(cols) < 3 { // Discord would make fewer columns wider than the ones above
			cols = append(cols, column{name: blank})
		}
		fields = columns(cols...)
	}
	for _, c := range []column{{head("⏳", "Standby", standby), standby}, {head(b.symbol("Maybe").String(), "Maybe", maybe), maybe}} {
		if len(c.lines) == 0 {
			continue
		}
		for i, value := range split(cut(c.lines, &room)) {
			f := field{Name: c.name, Value: value}
			if i > 0 {
				f.Name = blank
			}
			fields = append(fields, f)
		}
	}
	return fields
}

type column struct {
	name  string
	lines []string
}

// columns puts lists side by side. What doesn't fit in a field goes on in the
// same column of another row.
func columns(cols ...column) []field {
	values := make([][]string, len(cols))
	rows := 1
	for i, c := range cols {
		values[i] = split(c.lines)
		rows = max(rows, len(values[i]))
	}
	var fields []field
	for r := range rows {
		for i, c := range cols {
			f := field{Name: blank, Value: blank, Inline: true}
			if r == 0 {
				f.Name = c.name
			}
			if r < len(values[i]) {
				f.Value = values[i][r]
			}
			fields = append(fields, f)
		}
	}
	return fields
}

func specClass(spec, class string) string {
	if spec == "" {
		return wow.ClassName(class)
	}
	return wow.SpecName(spec) + " " + wow.ClassName(class)
}

// cut keeps as many lines as there is room for, and counts the others in a last
// one. room is what is left for all lists.
func cut(lines []string, room *int) []string {
	out := []string{}
	for i, l := range lines {
		n := utf8.RuneCountInString(l) + 1
		if *room < n+20 {
			return append(out, fmt.Sprintf("… and %d more", len(lines)-i))
		}
		out = append(out, l)
		*room -= n
	}
	return out
}

// split joins lines into as few texts as fit into fields.
func split(lines []string) []string {
	var out []string
	size := maxFieldValue + 1
	for _, l := range lines {
		n := utf8.RuneCountInString(l) + 1
		if size+n > maxFieldValue {
			out, size = append(out, l), n
			continue
		}
		out[len(out)-1] += "\n" + l
		size += n
	}
	return out
}

// parseColor reads "#rrggbb".
func parseColor(hex string) int {
	n, err := strconv.ParseUint(strings.TrimPrefix(hex, "#"), 16, 24)
	if err != nil {
		return defaultColor
	}
	return int(cmp.Or(n, 1)) // Discord takes 0 for no color
}
