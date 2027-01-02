package api_test

import (
	"context"
	"slices"
	"testing"

	"github.com/felixtrav/wow-calendar/internal/domain"
)

func TestMembers(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	alice, bob, carol := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "carol")
	if _, err := e.svc.EnsureAdminLogin(context.Background(), "boss", adminPassword); err != nil {
		t.Fatal(err)
	}
	usernames := func() []string {
		var l struct{ Members []domain.Member }
		bob.mustJSON("GET", "/api/members", nil, 200, &l)
		out := []string{}
		for _, m := range l.Members {
			out = append(out, m.Username)
		}
		slices.Sort(out)
		return out
	}
	if got := usernames(); !slices.Equal(got, []string{"alice", "bob", "carol"}) {
		t.Fatalf("members, without the admin login: %v", got)
	}
	if st, _ := anonymous(t, e, "/api/members"); st != 401 {
		t.Errorf("visitors can list members: %d", st)
	}
	if st, _ := anonymous(t, e, "/api/members/"+carol.ID); st != 401 {
		t.Errorf("visitors can look up a member: %d", st)
	}

	// Characters show unless they are hidden, also to officers.
	shown := func(c *client) []string {
		var m domain.MemberDetail
		c.mustJSON("GET", "/api/members/"+carol.ID, nil, 200, &m)
		if m.Username != "carol" || m.Role != "viewer" || m.JoinedAt.IsZero() {
			t.Errorf("%+v", m)
		}
		out := []string{}
		for _, ch := range m.Characters {
			out = append(out, ch.Name)
		}
		return out
	}
	ev := bob.createEvent(future(nil))
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	hide := func(c *client, name string, hidden bool) {
		for _, ch := range c.characters() {
			if ch.Name == name {
				c.mustJSON("PATCH", "/api/me/characters/"+ch.ID, map[string]any{"hidden": hidden}, 200, nil)
			}
		}
	}
	carol.mustJSON("POST", "/api/me/characters", map[string]any{"name": "Secret Alt", "class": "druid", "spec": "restoration"}, 200, nil)
	if got := shown(bob); !slices.Equal(got, []string{"Jaina Stone", "Secret Alt"}) {
		t.Errorf("shown from the start: %v", got)
	}
	hide(carol, "Secret Alt", true)
	for _, c := range []*client{alice, bob, carol} {
		if got := shown(c); !slices.Equal(got, []string{"Jaina Stone"}) {
			t.Errorf("shown: %v", got)
		}
	}
	hide(carol, "Jaina Stone", true)
	if got := shown(bob); len(got) != 0 {
		t.Errorf("hidden: %v", got)
	}
	// Rosters keep showing it, and so does the owner's list, where other changes leave it hidden.
	if r := bob.roster(ev, nil); len(r.Signups) != 1 || r.Signups[0].CharacterName != "Jaina Stone" {
		t.Errorf("roster: %+v", r.Signups)
	}
	carol.mustJSON("PATCH", "/api/me/characters/"+carol.characters()[1].ID, map[string]any{"main": true}, 200, nil)
	if l := carol.characters(); len(l) != 2 || !l[0].Hidden || !l[1].Hidden {
		t.Errorf("own list: %+v", l)
	}
	hide(carol, "Jaina Stone", false)
	if got := shown(bob); !slices.Equal(got, []string{"Jaina Stone"}) {
		t.Errorf("shown again: %v", got)
	}

	alice.mustJSON("PATCH", "/api/users/"+carol.ID, map[string]any{"active": false}, 200, nil)
	if got := usernames(); !slices.Equal(got, []string{"alice", "bob"}) {
		t.Errorf("after deactivating carol: %v", got)
	}
	for _, id := range []string{carol.ID, "nobody"} {
		if st := bob.status("GET", "/api/members/"+id, nil); st != 404 {
			t.Errorf("%s: %d", id, st)
		}
	}
}

// An import that takes over a character typed in by hand keeps it hidden.
func TestImportKeepsCharactersHidden(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	carol := e.login(t, "carol")
	carol.mustJSON("POST", "/api/me/characters", map[string]any{"name": "Elowen Dawnsong", "class": "druid", "spec": "restoration"}, 200, nil)
	carol.mustJSON("PATCH", "/api/me/characters/"+carol.characters()[0].ID, map[string]any{"hidden": true}, 200, nil)
	carol.importCharacters()
	for _, c := range carol.characters() {
		if c.Hidden != (c.Name == "Elowen Dawnsong") {
			t.Errorf("%s: hidden %v", c.Name, c.Hidden)
		}
	}
}
