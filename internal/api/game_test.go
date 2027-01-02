package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/battlenetmock"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
)

const adminPassword = "correct horse battery"

func (e *env) adminLogin(t *testing.T, name, password string) (*client, int) {
	t.Helper()
	c := &client{t: t, e: e, http: e.newBrowser()}
	if st := c.status("POST", "/auth/admin", map[string]string{"username": name, "password": password}); st != http.StatusNoContent {
		return nil, st
	}
	var me struct {
		CSRFToken string `json:"csrfToken"`
		User      struct {
			ID, Role string
			Local    bool
		} `json:"user"`
	}
	c.mustJSON("GET", "/api/me", nil, 200, &me)
	if !me.User.Local {
		t.Fatal("admin login is not marked local")
	}
	c.csrf, c.ID, c.Role = me.CSRFToken, me.User.ID, me.User.Role
	return c, http.StatusNoContent
}

func TestAdminLogin(t *testing.T) {
	e := newEnv(t, options{})
	ctx := context.Background()
	if _, st := e.adminLogin(t, "boss", adminPassword); st != 401 {
		t.Fatalf("login before any exists: %d", st)
	}
	if created, err := e.svc.EnsureAdminLogin(ctx, "Boss", adminPassword); err != nil || !created {
		t.Fatal(created, err)
	}
	if _, st := e.adminLogin(t, "boss", "wrong password!"); st != 401 {
		t.Fatalf("wrong password: %d", st)
	}
	boss, _ := e.adminLogin(t, " BOSS ", adminPassword)
	if boss == nil || boss.Role != "admin" {
		t.Fatal("no admin session")
	}

	// It runs the calendar but can't join runs or keep characters.
	ev := boss.createEvent(map[string]any{"title": "Raid", "start": "2030-01-01T10:00:00", "end": "2030-01-01T12:00:00"})
	in := map[string]any{"characterName": "Thrall Stone", "class": "shaman", "spec": "restoration", "status": "going"}
	if st := boss.status("PUT", "/api/events/"+ev.ID+"/signups/me", in); st != 403 {
		t.Fatalf("admin login signed up: %d", st)
	}
	if st := boss.status("POST", "/api/me/characters", map[string]any{"name": "Thrall Stone", "class": "shaman", "spec": "restoration"}); st != 403 {
		t.Fatalf("admin login added a character: %d", st)
	}
	carol := e.login(t, "carol")
	var roster domain.RosterDTO
	carol.mustJSON("PUT", "/api/events/"+ev.ID+"/signups/me", in, 200, &roster)
	boss.mustJSON("PATCH", "/api/signups/"+roster.Signups[0].ID, map[string]any{"status": "bench"}, 200, nil)

	// The Discord re-check must leave it alone.
	if err := e.auth.RecheckMembers(ctx); err != nil {
		t.Fatal(err)
	}
	boss.mustJSON("GET", "/api/me", nil, 200, nil)

	// More logins, and only by admins.
	second := map[string]string{"username": "second", "password": "another long phrase"}
	if st := carol.status("POST", "/api/admin-logins", second); st != 403 {
		t.Fatalf("member created an admin: %d", st)
	}
	var u domain.AdminUser
	boss.mustJSON("POST", "/api/admin-logins", second, 201, &u)
	if !u.Local || u.DiscordID != "" || u.Role != "admin" {
		t.Fatalf("%+v", u)
	}
	for _, bad := range []map[string]string{second, {"username": "third", "password": "short"}, {"username": "third", "password": "xx-third-xxxxx"}, {"username": "a b", "password": adminPassword}} {
		if st := boss.status("POST", "/api/admin-logins", bad); st != 422 {
			t.Errorf("%v: %d", bad, st)
		}
	}
	if st := boss.status("PATCH", "/api/users/"+u.ID, map[string]any{"role": "viewer"}); st != 422 {
		t.Fatalf("demoted an admin login: %d", st)
	}

	// Changing your own password needs the current one and ends other sessions.
	other, _ := e.adminLogin(t, "boss", adminPassword)
	path := "/api/me/password"
	if st := boss.status("PUT", path, map[string]string{"current": "nope", "password": "a brand new phrase"}); st != 422 {
		t.Fatalf("wrong current password: %d", st)
	}
	boss.mustJSON("PUT", path, map[string]string{"current": adminPassword, "password": "a brand new phrase"}, 204, nil)
	boss.mustJSON("GET", "/api/me", nil, 200, nil)
	if st := other.status("GET", "/api/me", nil); st != 401 {
		t.Fatalf("other session survived: %d", st)
	}
	if _, st := e.adminLogin(t, "boss", adminPassword); st != 401 {
		t.Fatalf("old password still works: %d", st)
	}
	if st := carol.status("PUT", path, map[string]string{"current": "", "password": "a brand new phrase"}); st != 403 {
		t.Fatalf("gave a Discord member a password: %d", st)
	}

	// Deactivated logins can't sign in; neither hashes nor passwords leak.
	boss.mustJSON("PATCH", "/api/users/"+u.ID, map[string]any{"active": false}, 200, nil)
	if _, st := e.adminLogin(t, "second", second["password"]); st != 401 {
		t.Fatalf("deactivated login: %d", st)
	}
	for _, p := range []string{"/api/users", "/api/activity"} {
		if b := readAll(boss.do("GET", p, nil)); strings.Contains(b, "argon2id") {
			t.Errorf("%s leaks a password hash", p)
		}
	}
	if strings.Contains(e.logs.String(), adminPassword) || strings.Contains(e.logs.String(), "argon2id") {
		t.Error("password in the logs")
	}
	if created, err := e.svc.EnsureAdminLogin(ctx, "second", adminPassword); err != nil || created {
		t.Fatal(created, err)
	}
	if _, st := e.adminLogin(t, "second", adminPassword); st != 204 {
		t.Fatalf("reset from the command line: %d", st)
	}
}

// Officers manage members and raid leaders, but neither the admin logins nor
// each other.
func TestOfficersCantManageAdmins(t *testing.T) {
	e := newEnv(t, options{})
	if _, err := e.svc.EnsureAdminLogin(context.Background(), "boss", adminPassword); err != nil {
		t.Fatal(err)
	}
	boss, _ := e.adminLogin(t, "boss", adminPassword)
	alice, bob, dave := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "dave")
	// Officers can make someone an officer, and can't take it back.
	alice.mustJSON("PATCH", "/api/users/"+dave.ID, map[string]any{"role": "admin"}, 200, nil)
	dave.createEvent(future(nil))

	for _, target := range []*client{boss, dave} {
		user := "/api/users/" + target.ID
		var sessions struct{ Sessions []domain.SessionInfo }
		target.mustJSON("GET", user+"/sessions", nil, 200, &sessions) // your own
		if len(sessions.Sessions) != 1 {
			t.Fatalf("%+v", sessions)
		}
		for _, c := range []struct {
			method, path string
			body         any
		}{
			{"PATCH", user, map[string]any{"active": false}},
			{"PATCH", user, map[string]any{"role": "viewer"}},
			{"DELETE", user, nil},
			{"DELETE", user + "?transferTo=" + bob.ID, nil},
			{"GET", user + "/sessions", nil},
			{"DELETE", user + "/sessions", nil},
			{"DELETE", user + "/sessions?id=" + sessions.Sessions[0].ID, nil},
			{"POST", user + "/transfer", map[string]any{"toUserId": bob.ID}},
		} {
			if st := alice.status(c.method, c.path, c.body); st != 403 {
				t.Errorf("%s %s: %d, want 403", c.method, c.path, st)
			}
		}
		target.mustJSON("GET", "/api/me", nil, 200, nil) // still signed in
	}

	// Passwords are for the server's command line.
	pw := map[string]string{"current": adminPassword, "password": "taken over by an officer"}
	if st := alice.status("PUT", "/api/me/password", pw); st != 403 {
		t.Errorf("officer changed a password: %d", st)
	}
	if st := alice.status("PUT", "/api/admin-logins/"+boss.ID+"/password", pw); st != 404 { // how it was once possible
		t.Errorf("officer reset the admin's password: %d", st)
	}
	if st := alice.status("POST", "/api/admin-logins", map[string]string{"username": "mole", "password": adminPassword}); st != 403 {
		t.Errorf("officer added an admin login: %d", st)
	}
	if _, st := e.adminLogin(t, "boss", adminPassword); st != 204 {
		t.Errorf("the admin can't sign in anymore: %d", st)
	}

	// Admin logins manage officers.
	var moved struct{ Moved int }
	boss.mustJSON("GET", "/api/users/"+dave.ID+"/sessions", nil, 200, nil)
	boss.mustJSON("POST", "/api/users/"+dave.ID+"/transfer", map[string]any{"toUserId": bob.ID}, 200, &moved)
	if moved.Moved != 1 {
		t.Errorf("moved %d runs", moved.Moved)
	}
	boss.mustJSON("PATCH", "/api/users/"+dave.ID, map[string]any{"role": "writer"}, 200, nil)
	boss.mustJSON("DELETE", "/api/users/"+alice.ID, nil, 200, nil)
}

func TestFirstAdmin(t *testing.T) {
	setup := func(e *env, name, password string) int {
		c := &client{t: t, e: e, http: e.newBrowser()}
		return c.status("POST", "/auth/setup", map[string]string{"username": name, "password": password})
	}
	open := func(e *env) bool {
		var info domain.PublicInfo
		(&client{t: t, e: e, http: e.newBrowser()}).mustJSON("GET", "/api/public/info", nil, 200, &info)
		return info.NeedsAdmin
	}

	e := newEnv(t, options{})
	e.login(t, "carol") // members don't count
	if !open(e) {
		t.Fatal("setup not offered on a new calendar")
	}
	r := mustReq(t, "POST", e.appURL+"/auth/setup", bytes.NewBufferString(`{"username":"evil","password":"correct horse battery"}`))
	r.Header.Set("Origin", "https://evil.example")
	if resp := mustDo(t, e.newBrowser(), r); resp.StatusCode != 403 {
		t.Fatalf("cross-origin setup: %d", resp.StatusCode)
	}
	if st := setup(e, "first", "short"); st != 422 {
		t.Fatalf("short password: %d", st)
	}
	// Of several people at once, one wins.
	codes := make(chan int, 4)
	for _, n := range []string{"ann", "ben", "cat", "dan"} {
		go func() {
			err := e.svc.CreateFirstAdmin(context.Background(), domain.AdminLoginInput{Username: n, Password: adminPassword})
			if err == nil {
				codes <- 1
			} else {
				codes <- 0
			}
		}()
	}
	if won := <-codes + <-codes + <-codes + <-codes; won != 1 {
		t.Fatalf("%d first admins", won)
	}
	if open(e) {
		t.Fatal("setup still offered")
	}
	if st := setup(e, "late", adminPassword); st != 409 {
		t.Fatalf("second setup: %d", st)
	}

	// The whole way through the web, and an officer from Discord closes it too.
	e2 := newEnv(t, options{})
	if st := setup(e2, "first", adminPassword); st != 204 {
		t.Fatalf("setup: %d", st)
	}
	if c, _ := e2.adminLogin(t, "first", adminPassword); c == nil || c.Role != "admin" {
		t.Fatal("the first admin can't sign in")
	}
	e3 := newEnv(t, options{})
	e3.login(t, "alice")
	if open(e3) || setup(e3, "late", adminPassword) != 409 {
		t.Fatal("setup open although a Discord officer exists")
	}
}

func TestAdminLoginIsProtected(t *testing.T) {
	e := newEnv(t, options{})
	body := `{"username":"x","password":"y"}`
	r := mustReq(t, "POST", e.appURL+"/auth/admin", bytes.NewBufferString(body))
	r.Header.Set("Origin", "https://evil.example")
	if resp := mustDo(t, e.newBrowser(), r); resp.StatusCode != 403 {
		t.Fatalf("cross-origin sign-in: %d", resp.StatusCode)
	}
	last := 0
	for i := 0; i < 15; i++ {
		_, last = e.adminLogin(t, "x", "y")
	}
	if last != 429 {
		t.Fatalf("no limit on password guesses: %d", last)
	}
}

type characterList struct {
	Characters []domain.CharacterDTO `json:"characters"`
	CanImport  bool                  `json:"canImport"`
}

func (c *client) characters() []domain.CharacterDTO {
	c.t.Helper()
	var l characterList
	c.mustJSON("GET", "/api/me/characters", nil, 200, &l)
	if !l.CanImport {
		c.t.Fatal("import not offered")
	}
	return l.Characters
}

// importCharacters goes through the Battle.net flow and returns where it ends.
func (c *client) importCharacters() string {
	c.t.Helper()
	next := c.e.appURL + "/auth/battlenet"
	for i := 0; i < 3; i++ {
		resp := mustDo(c.t, c.http, mustReq(c.t, "GET", next, nil))
		if resp.StatusCode != 302 {
			c.t.Fatalf("%s: %d %s", next, resp.StatusCode, readAll(resp))
		}
		next = resp.Header.Get("Location")
	}
	return next
}

func names(l []domain.CharacterDTO) []string {
	out := []string{}
	for _, c := range l {
		out = append(out, c.Name)
	}
	return out
}

func TestSpecsFollowClass(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(map[string]any{"instanceId": ""}))
	for _, body := range []map[string]any{
		{"characterName": "Rexxar Stone", "name": "Rexxar Stone", "class": "hunter", "spec": "holy", "status": "going"},
		{"characterName": "Jaina Stone", "name": "Jaina Stone", "class": "mage", "spec": "holy", "status": "going"},
	} {
		if st := carol.status("PUT", signupPath(ev, nil, "/me"), body); st != 422 {
			t.Errorf("%s signs up: %d", body["name"], st)
		}
		delete(body, "characterName")
		delete(body, "status")
		if st := carol.status("POST", "/api/me/characters", body); st != 422 {
			t.Errorf("%s is added: %d", body["name"], st)
		}
	}
	// Neither the member nor the raid leader can switch to another class's spec later.
	carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Jaina Stone", "class": "mage", "spec": "frost", "status": "going"}, 200, nil)
	if st := bob.status("PATCH", "/api/signups/"+bob.roster(ev, nil).Signups[0].ID, map[string]any{"spec": "restoration"}); st != 422 {
		t.Errorf("raid leader made a mage heal: %d", st)
	}
	for _, c := range carol.characters() {
		if c.Name == "Jaina Stone" {
			if st := carol.status("PATCH", "/api/me/characters/"+c.ID, map[string]any{"spec": "protection"}); st != 422 {
				t.Errorf("mage usually tanks: %d", st)
			}
		}
	}
}

func TestCharacterSpecs(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	add := func(body map[string]any, want int) {
		t.Helper()
		if st := carol.status("POST", "/api/me/characters", body); st != want {
			t.Errorf("%v: %d, want %d", body, st, want)
		}
	}
	add(map[string]any{"name": "Malfurion Stone", "class": "druid", "spec": ""}, 422)
	add(map[string]any{"name": "Malfurion Stone", "class": "druid", "spec": "feral-tank", "offSpec": "arms"}, 422)
	add(map[string]any{"name": "Malfurion Stone", "class": "druid", "spec": "feral-tank", "offSpec": "feral-tank"}, 422)
	add(map[string]any{"name": "Malfurion Stone", "class": "druid", "spec": "feral-tank", "offSpec": "feral-dps", "access": []string{"onyxias-lair"}}, 200)
	c := carol.characters()[0]
	if c.Spec != "feral-tank" || c.OffSpec != "feral-dps" || c.Role != "tank" || len(c.Access) != 1 {
		t.Fatalf("%+v", c)
	}
	path := "/api/me/characters/" + c.ID
	if st := carol.status("PATCH", path, map[string]any{"spec": "feral-dps"}); st != 422 {
		t.Errorf("same main and off spec: %d", st)
	}
	carol.mustJSON("PATCH", path, map[string]any{"spec": "restoration", "offSpec": ""}, 200, nil)
	if c = carol.characters()[0]; c.Spec != "restoration" || c.OffSpec != "" || c.Role != "healer" {
		t.Errorf("%+v", c)
	}

	// A sign-up may use another spec without changing the character, and the
	// raid leader may change it again.
	ev := bob.createEvent(future(nil))
	carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Malfurion Stone", "class": "druid", "spec": "balance", "status": "going"}, 200, nil)
	s := bob.roster(ev, nil).Signups[0]
	if s.Spec != "balance" || s.Role != "dps" || carol.characters()[0].Spec != "restoration" {
		t.Errorf("%+v", s)
	}
	bob.mustJSON("PATCH", "/api/signups/"+s.ID, map[string]any{"spec": "feral-tank"}, 200, nil)
	if s = bob.roster(ev, nil).Signups[0]; s.Spec != "feral-tank" || s.Role != "tank" {
		t.Errorf("%+v", s)
	}

	// An imported character has no spec until it signs up with one.
	if to := carol.importCharacters(); to != "/characters?import=3" {
		t.Fatal(to)
	}
	carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Tamsin Vale", "class": "priest", "spec": "shadow", "status": "going"}, 200, nil)
	for _, c := range carol.characters() {
		if want := map[string]string{"Tamsin Vale": "shadow", "Malfurion Stone": "restoration"}[c.Name]; c.Spec != want {
			t.Errorf("%s: %q, want %q", c.Name, c.Spec, want)
		}
	}
}

func TestCharacterProfessions(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	carol := e.login(t, "carol")
	type m = map[string]any
	carol.mustJSON("POST", "/api/me/characters", m{"name": "Jaina Stone", "class": "mage", "spec": "frost",
		"professions": []m{{"id": "mining"}, {"id": "blacksmithing", "specialization": "armorsmith"}}}, 200, nil)
	c := carol.characters()[0]
	if !slices.Equal(c.Professions, []domain.ProfessionDTO{{ID: "blacksmithing", Specialization: "armorsmith"}, {ID: "mining"}}) {
		t.Fatalf("%+v", c)
	}
	path := "/api/me/characters/" + c.ID
	for _, bad := range [][]m{
		{{"id": "mining"}, {"id": "tailoring"}, {"id": "alchemy"}},
		{{"id": "mining"}, {"id": "mining"}},
		{{"id": "cooking"}},
		{{"id": "jewelcrafting"}},
		{{"id": "mining", "specialization": "armorsmith"}},
		{{"id": "leatherworking", "specialization": "goblin"}},
	} {
		if st := carol.status("PATCH", path, m{"professions": bad}); st != 422 {
			t.Errorf("%v: %d", bad, st)
		}
	}
	carol.mustJSON("PATCH", path, m{"professions": []m{{"id": "leatherworking", "specialization": "tribal"}}}, 200, nil)
	if c = carol.characters()[0]; !slices.Equal(c.Professions, []domain.ProfessionDTO{{ID: "leatherworking", Specialization: "tribal"}}) {
		t.Errorf("%+v", c)
	}
	// Saved while Cooking and the like could still be picked.
	if err := e.db.W.Exec("UPDATE characters SET professions = 'alchemy,cooking,fishing'").Error; err != nil {
		t.Fatal(err)
	}
	if c = carol.characters()[0]; !slices.Equal(c.Professions, []domain.ProfessionDTO{{ID: "alchemy"}}) {
		t.Errorf("%+v", c)
	}
	carol.mustJSON("PATCH", path, m{"professions": []m{}}, 200, nil)
	if c = carol.characters()[0]; len(c.Professions) != 0 {
		t.Errorf("%+v", c)
	}
}

func TestCharacterNames(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(nil))
	carol.signUp(ev, nil, "Jaina", "going", 422)
	carol.signUp(ev, nil, "Jaina P", "going", 422)

	// A character and sign-up from before last names were asked for.
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	if err := e.db.W.Exec("UPDATE characters SET name = 'Jaina'").Error; err != nil {
		t.Fatal(err)
	}
	if err := e.db.W.Exec("UPDATE signups SET character_name = 'Jaina'").Error; err != nil {
		t.Fatal(err)
	}
	carol.signUp(ev, nil, "Jaina", "late", 200)
	path := "/api/me/characters/" + carol.characters()[0].ID
	if st := carol.status("PATCH", path, map[string]any{"name": "Jaina"}); st != 200 {
		t.Errorf("unchanged name: %d", st)
	}
	if st := carol.status("PATCH", path, map[string]any{"name": "Jayna"}); st != 422 {
		t.Errorf("no last name: %d", st)
	}
	carol.mustJSON("PATCH", path, map[string]any{"name": "Jaina Proud"}, 200, nil)
	if c, s := carol.characters()[0], bob.roster(ev, nil).Signups[0]; c.Name != "Jaina Proud" || s.CharacterName != "Jaina Proud" || s.Status != "late" {
		t.Errorf("%+v %+v", c, s)
	}
	if len(carol.characters()) != 1 {
		t.Error("the sign-up added a second one")
	}

	// Battle.net decides the names of imported characters, except for a last
	// name it leaves out.
	e.bnet.SetCharacters(battlenetmock.Character{ID: 1, Name: "Borin", Surname: "Emberforge", ClassID: 1, Level: 60},
		battlenetmock.Character{ID: 2, Name: "Tamsin", ClassID: 5, Level: 50})
	carol.importCharacters()
	byName := func(name string) string {
		for _, c := range carol.characters() {
			if c.Name == name {
				return "/api/me/characters/" + c.ID
			}
		}
		t.Fatalf("no %s in %+v", name, carol.characters())
		return ""
	}
	if st := carol.status("PATCH", byName("Borin Emberforge"), map[string]any{"name": "Borin Stone"}); st != 422 {
		t.Errorf("renamed an imported character: %d", st)
	}
	tamsin := byName("Tamsin")
	if st := carol.status("PATCH", tamsin, map[string]any{"name": "Jaina Proud"}); st != 422 {
		t.Errorf("took another's name: %d", st)
	}
	carol.mustJSON("PATCH", tamsin, map[string]any{"name": "Tamsin Vale"}, 200, nil)
	carol.importCharacters()
	if byName("Tamsin Vale") != tamsin {
		t.Error("the import replaced the character")
	}
}

func TestCharacterAccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ony := bob.createEvent(future(map[string]any{"runType": "raid-40", "instanceId": "onyxias-lair"}))
	hyjal := bob.createEvent(future(map[string]any{"runType": "raid-20", "instanceId": "hyjal-summit"}))
	for _, ev := range []Event{ony, hyjal} {
		if r := carol.signUp(ev, nil, "Jaina Stone", "going", 200); r.Signups[0].Access {
			t.Error("access without a mark")
		}
	}
	id := carol.characters()[0].ID
	path := "/api/me/characters/" + id
	for _, bad := range []string{"hyjal-summit", "nowhere"} {
		if st := carol.status("PATCH", path, map[string]any{"access": []string{bad}}); st != 422 {
			t.Errorf("%s: %d", bad, st)
		}
	}
	if st := bob.status("PATCH", path, map[string]any{"access": []string{"onyxias-lair"}}); st != 404 {
		t.Errorf("bob marked carol's character: %d", st)
	}
	carol.mustJSON("PATCH", path, map[string]any{"access": []string{"upper-blackrock-spire", "onyxias-lair", "barrow-deeps"}}, 200, nil)
	if c := carol.characters()[0]; !slices.Equal(c.Access, []string{"barrow-deeps", "onyxias-lair", "upper-blackrock-spire"}) {
		t.Errorf("%+v", c)
	}
	// Other changes leave it alone, and rosters show it where it matters.
	carol.mustJSON("PATCH", path, map[string]any{"main": true}, 200, nil)
	if !bob.roster(ony, nil).Signups[0].Access || bob.roster(hyjal, nil).Signups[0].Access {
		t.Error("roster shows the wrong access")
	}
	carol.mustJSON("PATCH", path, map[string]any{"access": []string{}}, 200, nil)
	if c := carol.characters()[0]; len(c.Access) != 0 || bob.roster(ony, nil).Signups[0].Access {
		t.Errorf("%+v", c)
	}
}

func TestCharacters(t *testing.T) {
	e := newEnv(t, options{})
	carol, bob := e.login(t, "carol"), e.login(t, "bob")
	carol.mustJSON("POST", "/api/me/characters", map[string]any{"name": "elowen dawnsong", "class": "druid", "spec": "restoration"}, 200, nil)
	for _, bad := range []map[string]any{
		{"name": "Elowen Dawnsong", "class": "druid", "spec": "restoration"}, // the same one
		{"name": "Malfurion", "class": "druid", "spec": "restoration"},       // no last name
		{"name": "One Two Three", "class": "druid", "spec": "restoration"},
		{"name": "L33t", "class": "druid", "spec": "restoration"},
	} {
		if st := carol.status("POST", "/api/me/characters", bad); st != 422 {
			t.Errorf("%v: %d", bad, st)
		}
	}

	if to := carol.importCharacters(); to != "/characters?import=3" {
		t.Fatal(to)
	}
	got := carol.characters()
	if !slices.Equal(names(got), []string{"Elowen Dawnsong", "Borin Emberforge", "Tamsin Vale"}) {
		t.Fatalf("%+v", got)
	}
	// The typed-in one was adopted and kept its spec; new ones have none.
	if got[1].Spec != "" {
		t.Errorf("%+v", got[1])
	}
	if c := got[0]; !c.Main || c.Role != "healer" || c.Level != 60 || c.Source != "battlenet" || c.Class != "druid" || c.Faction != "alliance" {
		t.Fatalf("%+v", c)
	}

	// Renames follow the character, even when two swap names.
	carol.mustJSON("PATCH", "/api/me/characters/"+got[1].ID, map[string]any{"spec": "protection", "offSpec": "arms", "main": true}, 200, nil)
	e.bnet.SetCharacters(
		battlenetmock.Character{ID: 101, Name: "Borin", Surname: "Emberforge", ClassID: 11, Level: 60, Race: "Night Elf", Faction: "ALLIANCE"},
		battlenetmock.Character{ID: 102, Name: "Elowen", Surname: "Dawnsong", ClassID: 1, Level: 48, Race: "Dwarf", Faction: "ALLIANCE"},
		battlenetmock.Character{ID: 104, Name: "Unknown", Surname: "Class", ClassID: 99, Level: 5},
	)
	if to := carol.importCharacters(); to != "/characters?import=2" {
		t.Fatal(to)
	}
	after := carol.characters()
	if len(after) != 3 || after[0].ID != got[1].ID || after[0].Name != "Elowen Dawnsong" || after[0].Role != "tank" || after[0].OffSpec != "arms" || after[0].Class != "warrior" ||
		after[1].ID != got[0].ID || after[1].Name != "Borin Emberforge" || after[1].Role != "healer" {
		t.Fatalf("%+v", after)
	}

	// Private to their owner.
	if n := len(bob.characters()); n != 0 {
		t.Fatalf("bob sees %d", n)
	}
	if st := bob.status("DELETE", "/api/me/characters/"+got[0].ID, nil); st != 404 {
		t.Fatalf("bob deleted carol's character: %d", st)
	}
	// Deleting the main promotes another.
	carol.mustJSON("DELETE", "/api/me/characters/"+after[0].ID, nil, 200, nil)
	if l := carol.characters(); len(l) != 2 || !l[0].Main {
		t.Fatalf("%+v", l)
	}

	// A callback nobody started, or started by someone else, imports nothing.
	resp := mustDo(t, bob.http, mustReq(t, "GET", e.appURL+"/auth/battlenet/callback?code=x&state=y", nil))
	if to := resp.Header.Get("Location"); to != "/characters?import=expired" {
		t.Fatal(to)
	}
	resp = mustDo(t, e.newBrowser(), mustReq(t, "GET", e.appURL+"/auth/battlenet", nil))
	if to := resp.Header.Get("Location"); to != "/characters" {
		t.Fatalf("visitor was sent to %s", to)
	}
}

// One Battle.net account is for one member; one member can have several.
func TestBattleNetAccountsHaveOneMember(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol, alice := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "alice")
	ev := bob.createEvent(future(nil))
	if to := carol.importCharacters(); to != "/characters?import=3" {
		t.Fatal(to)
	}
	for range 2 {
		if to := bob.importCharacters(); to != "/characters?import=taken" || len(bob.characters()) != 0 {
			t.Fatal(to, bob.characters())
		}
	}
	// Deleting the characters doesn't free the account, nor does it having none left.
	for _, c := range carol.characters() {
		carol.mustJSON("DELETE", "/api/me/characters/"+c.ID, nil, 200, nil)
	}
	e.bnet.SetCharacters(battlenetmock.Character{ID: 900, Name: "New", Surname: "Face", ClassID: 1, Level: 1})
	if to := bob.importCharacters(); to != "/characters?import=taken" {
		t.Fatal(to)
	}
	if to := carol.importCharacters(); to != "/characters?import=1" {
		t.Fatal(to)
	}
	// A second account adds to the first.
	e.bnet.SetAccount(2)
	e.bnet.SetCharacters(battlenetmock.Character{ID: 901, Name: "Second", Surname: "Account", ClassID: 8, Level: 60})
	if to := carol.importCharacters(); to != "/characters?import=1" || len(carol.characters()) != 2 {
		t.Fatal(to, carol.characters())
	}

	// Typing the character in is no way around it.
	mage := map[string]any{"name": "second account", "class": "mage", "spec": "frost"}
	if st := bob.status("POST", "/api/me/characters", mage); st != 422 {
		t.Errorf("added another member's character: %d", st)
	}
	bob.signUp(ev, nil, "Second Account", "going", 422)
	bob.signUp(ev, nil, "Somebody Else", "going", 200)
	if st := bob.status("PATCH", "/api/me/characters/"+bob.characters()[0].ID, map[string]any{"name": "Second Account"}); st != 422 {
		t.Errorf("renamed to another member's character: %d", st)
	}
	r := carol.signUp(ev, nil, "Second Account", "going", 200)

	// Imports from before accounts were recorded count by their characters.
	if err := e.db.W.Where("1 = 1").Delete(&store.BattleNetAccount{}).Error; err != nil {
		t.Fatal(err)
	}
	if to := bob.importCharacters(); to != "/characters?import=taken" {
		t.Fatal(to)
	}
	if to := carol.importCharacters(); to != "/characters?import=1" {
		t.Fatal(to)
	}
	// Erasing a member frees their accounts.
	alice.mustJSON("DELETE", "/api/users/"+r.Signups[1].User.ID, nil, 200, nil)
	if to := bob.importCharacters(); to != "/characters?import=1" {
		t.Fatal(to)
	}
}

func TestRosterTellsMainSpec(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(nil))
	carol.mustJSON("POST", "/api/me/characters", map[string]any{"name": "Elowen Dawnsong", "class": "druid", "spec": "restoration", "offSpec": "balance"}, 200, nil)
	kind := func() string { return bob.roster(ev, nil).Signups[0].SpecKind }
	for spec, want := range map[string]string{"restoration": "main", "balance": "off", "feral-tank": ""} {
		carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Elowen Dawnsong", "class": "druid", "spec": spec, "status": "going"}, 200, nil)
		if got := kind(); got != want {
			t.Errorf("%s: %q", spec, got)
		}
	}
}

func (c *client) lockouts(at time.Time) domain.Lockouts {
	c.t.Helper()
	var l domain.Lockouts
	c.mustJSON("GET", "/api/lockouts?at="+at.UTC().Format(time.RFC3339), nil, 200, &l)
	return l
}

func TestLockouts(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol, dave := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	// Tuesday 2026-12-15 15:00 UTC is a reset; the run is two days later.
	clock := time.Date(2026, 12, 17, 0, 0, 0, 0, time.UTC)
	e.svc.Now = func() time.Time { return clock }
	run := bob.createEvent(map[string]any{"title": "Barrow Deeps", "runType": "raid-10", "instanceId": "barrow-deeps",
		"start": "2026-12-17T20:00:00", "end": "2026-12-17T23:00:00", "rrule": "FREQ=WEEKLY"})
	q := "?occurrence=2026-12-17T20:00:00Z"
	sign := func(c *client, name string) string {
		var r domain.RosterDTO
		c.mustJSON("PUT", "/api/events/"+run.ID+"/signups/me"+q, map[string]any{"characterName": name, "class": "mage", "spec": "frost", "status": "going"}, 200, &r)
		for _, s := range r.Signups {
			if s.CharacterName == name {
				return s.ID
			}
		}
		t.Fatal("not on the roster")
		return ""
	}
	sign(carol, "Jaina Proudmoore")
	daveID := sign(dave, "Khadgar Stone")
	if l := carol.characters(); len(l) != 1 || l[0].Name != "Jaina Proudmoore" {
		t.Fatalf("sign-up did not remember the character: %+v", l)
	}

	path := "/api/events/" + run.ID + "/defeated" + q
	kills := map[string]any{"bosses": []string{"amethrax", "chillhowl"}}
	if st := bob.status("PUT", path, kills); st != 422 {
		t.Fatalf("marked before the start: %d", st)
	}
	if st := bob.status("PATCH", "/api/signups/"+daveID, map[string]any{"noShow": true}); st != 422 {
		t.Fatalf("no-show before the start: %d", st)
	}
	clock = time.Date(2026, 12, 18, 1, 0, 0, 0, time.UTC) // over
	for who, c := range map[string]*client{"member": carol, "other leader": dave} {
		if st := c.status("PUT", path, kills); st != 403 {
			t.Errorf("%s marked bosses: %d", who, st)
		}
	}
	if st := bob.status("PUT", path, map[string]any{"bosses": []string{"onyxia"}}); st != 422 {
		t.Fatalf("boss of another raid: %d", st)
	}
	var r domain.RosterDTO
	bob.mustJSON("PUT", path, kills, 200, &r)
	if !slices.Equal(r.Defeated, []string{"chillhowl", "amethrax"}) || r.InstanceID != "barrow-deeps" {
		t.Fatalf("%+v", r)
	}

	// Someone who didn't come can be marked after the run was closed; nothing else can change.
	bob.mustJSON("PUT", strings.Replace(path, "/defeated", "/closed", 1), map[string]any{"closed": true}, 200, nil)
	l := carol.lockouts(clock)
	if len(l.Runs) != 1 || len(l.Characters) != 2 || !l.End.Equal(time.Date(2026, 12, 22, 15, 0, 0, 0, time.UTC)) {
		t.Fatalf("%+v", l)
	}
	if st := bob.status("PATCH", "/api/signups/"+daveID, map[string]any{"status": "absent"}); st != 422 {
		t.Fatalf("roster changed after the run: %d", st)
	}
	bob.mustJSON("PATCH", "/api/signups/"+daveID, map[string]any{"noShow": true}, 200, nil)

	// Dave didn't come, so only Jaina is saved.
	jaina := carol.characters()[0].ID
	l = bob.lockouts(clock)
	if len(l.Characters) != 1 {
		t.Fatalf("%+v", l.Characters)
	}
	if c := l.Characters[0]; c.CharacterID != jaina || c.User.ID != carol.ID || c.InstanceID != "barrow-deeps" || !slices.Equal(c.Defeated, []string{"chillhowl", "amethrax"}) {
		t.Errorf("%+v", c)
	}
	// Members can't add bosses themselves.
	if st := carol.status("PUT", "/api/me/characters/"+jaina+"/lockout", map[string]any{"instanceId": "onyxias-lair", "bosses": []string{"onyxia"}}); st != 404 {
		t.Errorf("marked a boss: %d", st)
	}
	// The next lockout starts clean, with next week's run.
	if next := bob.lockouts(clock.Add(7 * 24 * time.Hour)); len(next.Characters) != 0 || len(next.Runs) != 1 || len(next.Runs[0].Defeated) != 0 {
		t.Fatalf("%+v", next)
	}

	// Visitors learn nothing of it.
	anon := &client{t: t, e: e, http: e.newBrowser()}
	if st := anon.status("GET", "/api/lockouts", nil); st != 401 {
		t.Fatalf("visitor read lockouts: %d", st)
	}
	var pub map[string]json.RawMessage
	anon.mustJSON("GET", "/api/public/runs/"+run.ID, nil, 200, &pub)
	if _, has := pub["defeated"]; has {
		t.Error("public run shows defeated bosses")
	}

	// Kills follow the series when it is moved, and go with a deleted night.
	bob.mustJSON("PATCH", "/api/events/"+run.ID+"?scope=all&occurrence=2026-12-17T20:00:00Z", map[string]any{"start": "2026-12-17T19:00:00", "end": "2026-12-17T22:00:00"}, 200, nil, "If-Match", ver(run.Version))
	if l := bob.lockouts(clock); len(l.Runs) != 1 || len(l.Runs[0].Defeated) != 2 {
		t.Fatalf("after moving: %+v", l.Runs)
	}
	bob.mustJSON("DELETE", "/api/events/"+run.ID+"?scope=this&occurrence=2026-12-17T19:00:00Z", nil, 204, nil)
	var n int64
	e.db.R.Model(&store.RunKill{}).Count(&n)
	if n != 0 {
		t.Fatalf("%d kills left behind", n)
	}
}
