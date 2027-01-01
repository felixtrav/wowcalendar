package discordbot

import (
	"encoding/json"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/felixtrav/wow-calendar/internal/discordmock"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// However many sign up, Discord has to accept the post.
func TestRenderStaysWithinLimits(t *testing.T) {
	id := strings.Repeat("9", 19) // as long as Discord's are until 2090
	b := &Bot{appURL: "https://cal.example.com", emoji: map[string]string{"Hunter": id, "BeastMasteryHunter": id}}
	for _, s := range symbols {
		b.emoji[s.name] = id
	}
	for _, people := range []int{0, 1, 40, 300} {
		n := &domain.DiscordNight{EventID: strings.Repeat("e", 36), Key: store.OneOff,
			Run:    domain.EventDTO{Title: strings.Repeat("ü", 200), RunType: "raid-40", InstanceID: "hyjal-summit", StartUTC: time.Unix(1e9, 0)},
			Roster: &domain.RosterDTO{Size: 40, Open: true}}
		for i := range people {
			n.Roster.Signups = append(n.Roster.Signups, domain.SignupDTO{CharacterName: strings.Repeat("ä", 15) + " " + strings.Repeat("'", 16),
				Class: "hunter", Spec: "beast-mastery", Role: []string{"tank", "healer", "dps"}[i%3], Status: store.SignupLate, Standby: i >= 40})
		}
		n.Mentions = map[string]string{}
		for i := range n.Roster.Signups {
			user := fmt.Sprint(i)
			n.Roster.Signups[i].User.ID, n.Mentions[user] = user, id
		}
		m := b.render(n, defaultColor)
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if problem := discordmock.CheckMessage(data); problem != "" {
			t.Errorf("%d people: Discord would refuse the post: %s", people, problem)
		}
		if people <= 40 && strings.Contains(string(data), "… and ") {
			t.Error("a full raid must be listed in full")
		}
		if people == 300 && !strings.Contains(string(data), "… and ") {
			t.Error("a cut list must say so")
		}
	}
}

// oneSpace leaves out how far apart things are.
func oneSpace(s string) string {
	return regexp.MustCompile(`[\x{2003}\x{2005}]+`).ReplaceAllString(s, "\u2003")
}

func TestRenderNotes(t *testing.T) {
	b := &Bot{}
	n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{Open: true}, Run: domain.EventDTO{RunType: "raid-40", InstanceID: "onyxias-lair",
		Description: " Bring **fire** resistance.\nInvites at 19:45. \n", Owner: domain.UserRef{Name: "Leaf"}}}
	n.Run.StartUTC, n.Run.EndUTC = time.Unix(1e9, 0), time.Unix(1e9+3600, 0)
	n.Roster.Size, n.Roster.Filled = 40, 3
	e := b.render(n, defaultColor).Embeds[0]
	when := "### [(40) Onyxia's Lair](/events/) · <t:1000000000:D>\n🕒 **<t:1000000000:t> - <t:1000003600:t>**\u2003⏳ <t:1000000000:R>\n" + rule
	links := []field{{Name: blank, Value: "**[Web View](/events/)** · **[Drops](/raids/onyxias-lair)**"}}
	leader := "\n👑 Leaf\u2003👥 **3/40**"
	if want := when + "\nBring **fire** resistance.\nInvites at 19:45.\n" + rule + leader; oneSpace(e.Description) != oneSpace(want) || !slices.Equal(e.Fields, links) {
		t.Errorf("got  %q\nwant %q", e.Description, want)
	}
	n.Run.Description = ""
	for _, c := range [][3]string{
		{"", "", ""},
		{"", "https://softres.it/raid/a(b)", "\u2003🎲 [Soft reserves ⇗](https://softres.it/raid/a%28b%29)"},
		{"ms-os", "https://softres.it/raid/a(b)", "\u2003🎲 [MS > OS ⇗](https://softres.it/raid/a%28b%29)"},
		{"ms-os", "", "\u2003🎲 MS > OS"},
	} {
		n.Run.LootSystem, n.Run.SoftReserveURL = c[0], c[1]
		if got, want := b.render(n, defaultColor).Embeds[0].Description, when+leader+c[2]; oneSpace(got) != oneSpace(want) {
			t.Errorf("without notes there is one line\ngot  %q\nwant %q", got, want)
		}
	}
	n.Run.SoftReserveURL = "https://softres.it/" + strings.Repeat("(", 481) // the longest there is
	n.Run.Description = strings.Repeat("é", 20000)
	for _, people := range []int{0, 40, 300} {
		n.Roster.Signups = nil
		for range people {
			n.Roster.Signups = append(n.Roster.Signups, domain.SignupDTO{User: domain.UserRef{Name: strings.Repeat("n", 40)}, Class: "rogue", Spec: "combat", Role: "dps", Status: store.SignupGoing})
		}
		data, _ := json.Marshal(b.render(n, defaultColor))
		if problem := discordmock.CheckMessage(data); problem != "" {
			t.Errorf("%d people: %s", people, problem)
		}
	}
}

func TestRenderStaysWithinFields(t *testing.T) {
	b := &Bot{}
	n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{}, Run: domain.EventDTO{RunType: "raid-40", Status: "tentative", Description: strings.Repeat("n", 5000)}}
	for melee := 0; melee <= 100; melee += 5 {
		for standby := 0; standby <= 60; standby += 5 {
			n.Roster.Signups = nil
			for i := range melee + standby + 60 {
				s := domain.SignupDTO{User: domain.UserRef{Name: strings.Repeat("n", 40)}, Class: "rogue", Spec: "combat", Role: "dps", Status: store.SignupGoing}
				s.Standby = i >= melee
				if i >= melee+standby {
					s.Standby, s.Status = false, store.SignupTentative
				}
				n.Roster.Signups = append(n.Roster.Signups, s)
			}
			data, _ := json.Marshal(b.render(n, defaultColor))
			if problem := discordmock.CheckMessage(data); problem != "" {
				t.Fatalf("%d melee, %d standby: %s", melee, standby, problem)
			}
		}
	}
}

func TestRosterColumns(t *testing.T) {
	b := &Bot{}
	n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{}, Run: domain.EventDTO{RunType: "raid-40"}}
	sign := func(name, class, spec, role, status string) {
		n.Roster.Signups = append(n.Roster.Signups, domain.SignupDTO{User: domain.UserRef{Name: name}, Class: class, Spec: spec, Role: role, Status: status})
	}
	sign("Tia", "warrior", "protection", "tank", store.SignupGoing)
	sign("Hal", "priest", "holy", "healer", store.SignupGoing)
	sign("Mel", "shaman", "enhancement", "dps", store.SignupGoing)
	sign("Ray", "shaman", "elemental", "dps", store.SignupLate)
	sign("May", "mage", "fire", "dps", store.SignupTentative)
	e := b.render(n, defaultColor).Embeds[0]
	got := e.Fields
	want := []field{
		{"🛡️ Tanks (1)", "**Protection Warrior** Tia\n" + blank + "\n**💚 Healers (1)**\n**Holy Priest** Hal", true},
		{"⚔️ Melee (1)", "**Enhancement Shaman** Mel", true},
		{"⚔️ Ranged (1)", "**Elemental Shaman** Ray (late)", true},
		{"❔ Maybe (1)", "**Fire Mage** May", false},
		{blank, "**[Web View](/events/)**", false}, // no raid chosen, so no drops
	}
	if !strings.HasSuffix(oneSpace(e.Description), "👑 Unknown\u2003👥 **0/0** (+1)\n"+blank) {
		t.Errorf("no space above the roster: %q", e.Description)
	}
	if !slices.Equal(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}

	// A long list goes on below, in its own column.
	for range 60 {
		sign("Somebody Withalongname", "rogue", "combat", "dps", store.SignupGoing)
	}
	got = b.render(n, defaultColor).Embeds[0].Fields
	if len(got) < 7 || got[3].Value != blank || !strings.Contains(got[4].Value, "Combat Rogue") || got[5].Value != blank || !got[5].Inline {
		t.Errorf("second row: %+v", got)
	}
}

func TestInColumn(t *testing.T) {
	short, long := inColumn("", "@Al"), inColumn("", "@Alexandra")
	if utf8.RuneCountInString(short) <= utf8.RuneCountInString(long) {
		t.Errorf("a shorter name needs more space: %q, %q", short, long)
	}
	if got := inColumn("x", strings.Repeat("m", 32)); got != "x\u2003" {
		t.Errorf("too long for the column: %q", got)
	}
}

func TestHeadcount(t *testing.T) {
	r := &domain.RosterDTO{Size: 2, Filled: 2, Signups: []domain.SignupDTO{{Status: store.SignupGoing}, {Status: store.SignupLate}, {Status: store.SignupAbsent}}}
	if got := headcount(r); got != "**2/2**" {
		t.Errorf("nobody spare: %q", got)
	}
	r.Signups = append(r.Signups, domain.SignupDTO{Status: store.SignupTentative}, domain.SignupDTO{Status: store.SignupBench}, domain.SignupDTO{Status: store.SignupGoing, Standby: true})
	if got := headcount(r); got != "**2/2** (+3)" {
		t.Errorf("three spare: %q", got)
	}
}

func TestRosterWithoutSomeRoles(t *testing.T) {
	b := &Bot{}
	specs := map[string][3]string{"tank": {"warrior", "protection", "tank"}, "healer": {"priest", "holy", "healer"}, "melee": {"rogue", "combat", "dps"}, "ranged": {"mage", "fire", "dps"}}
	const tanks, healers, melee, ranged = "🛡️ Tanks (1)", "💚 Healers (1)", "⚔️ Melee (1)", "⚔️ Ranged (1)"
	for _, c := range []struct {
		who, want string
		below     bool // healers below the tanks
	}{
		{"tank healer", tanks + "|" + healers + "|" + blank, false},
		{"tank healer melee", tanks + "|" + melee + "|" + blank, true},
		{"tank healer ranged", tanks + "|" + ranged + "|" + blank, true},
		{"tank healer melee ranged", tanks + "|" + melee + "|" + ranged, true},
		{"healer melee ranged", healers + "|" + melee + "|" + ranged, false},
		{"healer ranged", healers + "|" + ranged + "|" + blank, false},
		{"tank melee ranged", tanks + "|" + melee + "|" + ranged, false},
		{"tank", tanks + "|" + blank + "|" + blank, false},
		{"healer", healers + "|" + blank + "|" + blank, false},
		{"melee ranged", melee + "|" + ranged + "|" + blank, false},
	} {
		n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{Open: true}, Run: domain.EventDTO{RunType: "dungeon-5"}}
		for _, w := range strings.Fields(c.who) {
			s := specs[w]
			n.Roster.Signups = append(n.Roster.Signups, domain.SignupDTO{User: domain.UserRef{Name: w}, Class: s[0], Spec: s[1], Role: s[2], Status: store.SignupGoing})
		}
		fields := b.rosterFields(n)
		names := []string{}
		for _, f := range fields {
			names = append(names, f.Name)
		}
		if got := strings.Join(names, "|"); got != c.want || strings.Contains(fields[0].Value, healers) != c.below {
			t.Errorf("%s: %q, first column %q", c.who, got, fields[0].Value)
		}
	}
}

func TestRenderTitle(t *testing.T) {
	b := &Bot{}
	for _, c := range [][4]string{
		{"raid-20", "hyjal-summit", "Hyjal Summit", "(20) Hyjal Summit"},
		{"raid-20", "hyjal-summit", "Alt night", "(20) Hyjal Summit"},
		{"raid-40", "", "Raid (40)", "(40) Raid"},
		{"raid-40", "", "Far *away*", "(40) Far *away*"},
	} {
		n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{},
			Run: domain.EventDTO{RunType: c[0], InstanceID: c[1], Title: c[2], PlannedBosses: []string{"nythus"}, Owner: domain.UserRef{Name: "raidboss"}}}
		m := b.render(n, defaultColor)
		if e := m.Embeds[0]; e.Title != "" || !strings.HasPrefix(e.Description, "### ["+escape(c[3])+"](") || strings.Contains(e.Description, "Nythus") || !strings.Contains(e.Description, "raidboss") {
			t.Errorf("post: %+v", e)
		}
	}
}

func TestLinks(t *testing.T) {
	b := &Bot{appURL: "https://cal.example.com"}
	for instance, want := range map[string]string{
		"barrow-deeps":     " · **[Drops](https://cal.example.com/raids/barrow-deeps)**",
		"ragefire-chasm":   "",
		"":                 "",
		"no-such-instance": "",
	} {
		n := &domain.DiscordNight{EventID: "e", Key: store.OneOff, Roster: &domain.RosterDTO{}, Run: domain.EventDTO{InstanceID: instance}}
		if got := b.links(n); got != "**[Web View](https://cal.example.com/events/e)**"+want {
			t.Errorf("%s: %q", instance, got)
		}
	}
	// A planned comp has a page too, each night of a weekly raid its own.
	n := &domain.DiscordNight{EventID: "e", Key: time.Date(2027, 1, 8, 20, 0, 0, 0, time.UTC), Roster: &domain.RosterDTO{Comp: &domain.CompDTO{}}}
	if got := b.links(n); !strings.HasSuffix(got, " · **[Raid Comp](https://cal.example.com/events/e/comp?occurrence=2027-01-08T20%3A00%3A00Z)**") {
		t.Errorf("comp: %q", got)
	}
}

func TestEmojiNames(t *testing.T) {
	seen := map[string]bool{}
	for _, s := range symbols {
		seen[s.name] = true
	}
	for _, r := range roles {
		if !seen[r.one] {
			t.Errorf("%s has no icon", r.one)
		}
	}
	for _, class := range wow.Classes {
		for _, spec := range append([]string{""}, wow.SpecsOf(class)...) {
			name := emojiName(spec, class)
			if seen[name] || !regexp.MustCompile(`^[A-Za-z]{2,32}$`).MatchString(name) {
				t.Errorf("%q can't be used", name)
			}
			seen[name] = true
		}
	}
}

func TestEscape(t *testing.T) {
	for in, want := range map[string]string{
		"Leaf Willow":        "Leaf Willow",
		"D'Arc O-Brien":      "D'Arc O-Brien",
		"<@123> *x* [a](b)":  `\<\@123\> \*x\* \[a\](b)`,
		"two\nlines `code`_": "two lines \\`code\\`\\_",
	} {
		if got := escape(in); got != want {
			t.Errorf("escape(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCanPost(t *testing.T) {
	const guild, me, role = "1", "2", "3"
	all := permPost
	cases := []struct {
		name       string
		everyone   permission
		mine       permission
		overwrites []overwrite
		want       bool
	}{
		{"nothing granted", 0, 0, nil, false},
		{"everyone may", all, 0, nil, true},
		{"by role", 0, all, nil, true},
		{"no embeds", permViewChannel | permSendMessages, 0, nil, false},
		{"admin", 0, permAdministrator, []overwrite{{ID: guild, Deny: all}}, true},
		{"private channel", all, 0, []overwrite{{ID: guild, Deny: permViewChannel}}, false},
		{"private, let in by role", all, 0, []overwrite{{ID: guild, Deny: permViewChannel}, {ID: role, Allow: permViewChannel}}, true},
		{"private, let in itself", all, 0, []overwrite{{ID: me, Allow: permViewChannel}, {ID: guild, Deny: permViewChannel}}, true},
		{"kept out itself", all, 0, []overwrite{{ID: me, Deny: permSendMessages}, {ID: role, Allow: all}}, false},
	}
	for _, c := range cases {
		granted := map[string]permission{guild: c.everyone, role: c.mine}
		if got := canPost(channel{Overwrites: c.overwrites}, guild, me, []string{role}, granted); got != c.want {
			t.Errorf("%s: %v", c.name, got)
		}
	}
	var p permission
	if err := json.Unmarshal([]byte(`"2147483648"`), &p); err != nil || p != 1<<31 {
		t.Fatal(p, err)
	}
	if fmt.Sprint(parseColor(""), parseColor("#ff0000"), parseColor("#000000")) != fmt.Sprint(defaultColor, 0xff0000, 1) {
		t.Error("parseColor")
	}
}
