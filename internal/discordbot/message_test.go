package discordbot

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/discordmock"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// However many sign up, Discord has to accept the post.
func TestRenderStaysWithinLimits(t *testing.T) {
	b := &Bot{appURL: "https://cal.example.com", emoji: map[string]string{"BeastMasteryHunter": strings.Repeat("9", 20)}}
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
			id := fmt.Sprint(i)
			n.Roster.Signups[i].User.ID, n.Mentions[id] = id, strings.Repeat("9", 20)
		}
		m := b.render(n, defaultColor)
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		if problem := discordmock.CheckMessage(data); problem != "" {
			t.Errorf("%d people: Discord would refuse the post: %s", people, problem)
		}
		if people <= 40 && strings.Contains(string(data), "more") {
			t.Error("a full raid must be listed in full")
		}
		if people == 300 && !strings.Contains(string(data), "more") {
			t.Error("a cut list must say so")
		}
	}
}

func TestRenderTitle(t *testing.T) {
	b := &Bot{}
	for _, c := range [][4]string{
		{"raid-20", "hyjal-summit", "Hyjal Summit", "(20) Hyjal Summit"},
		{"raid-40", "", "Raid (40)", "(40) Raid"},
	} {
		n := &domain.DiscordNight{Key: store.OneOff, Roster: &domain.RosterDTO{},
			Run: domain.EventDTO{RunType: c[0], InstanceID: c[1], Title: c[2], PlannedBosses: []string{"nythus"}, Owner: domain.UserRef{Name: "raidboss"}}}
		m := b.render(n, defaultColor)
		if e := m.Embeds[0]; e.Title != c[3] || strings.Contains(e.Description, "Nythus") || !strings.Contains(e.Description, "raidboss") {
			t.Errorf("post: %+v", e)
		}
	}
}

func TestEverySpecHasAnEmoji(t *testing.T) {
	files, err := emojiFiles.ReadDir("emoji")
	if err != nil {
		t.Fatal(err)
	}
	specs := 0
	for _, class := range wow.Classes {
		for _, spec := range wow.SpecsOf(class) {
			specs++
			name := emojiName(spec, class)
			if _, err := emojiFiles.ReadFile("emoji/" + name + ".png"); err != nil || len(name) > 32 {
				t.Errorf("%s: %v", name, err)
			}
		}
	}
	if len(files) != specs {
		t.Errorf("%d emoji for %d specs", len(files), specs)
	}
}

func TestEscape(t *testing.T) {
	for in, want := range map[string]string{
		"Leaf Willow":        "Leaf Willow",
		"D'Arc O-Brien":      "D'Arc O-Brien",
		"<@123> *x* [a](b)":  `\<\@123\> \*x\* \[a\]\(b\)`,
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
