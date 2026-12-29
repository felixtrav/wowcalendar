package api_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/discordmock"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
)

func signupPath(ev Event, occ *time.Time, suffix string) string {
	p := "/api/events/" + ev.ID + "/signups" + suffix
	if occ != nil {
		p += "?occurrence=" + url.QueryEscape(occ.Format(time.RFC3339))
	}
	return p
}

func (c *client) signUp(ev Event, occ *time.Time, character, status string, want int) domain.RosterDTO {
	c.t.Helper()
	var r domain.RosterDTO
	var out any = &r
	if want != 200 {
		out = nil
	}
	c.mustJSON("PUT", signupPath(ev, occ, "/me"), map[string]any{"characterName": character, "class": "mage", "spec": "frost", "status": status}, want, out)
	return r
}

func (c *client) roster(ev Event, occ *time.Time) domain.RosterDTO {
	c.t.Helper()
	var r domain.RosterDTO
	c.mustJSON("GET", signupPath(ev, occ, ""), nil, 200, &r)
	return r
}

// future is a run that is still ahead, whenever the tests run.
func future(extra map[string]any) map[string]any {
	m := map[string]any{"start": "2099-01-04T18:00:00", "end": "2099-01-04T21:00:00", "runType": "raid-40"}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

func anonymous(t *testing.T, e *env, path string) (int, string) {
	t.Helper()
	resp := mustDo(t, e.newBrowser(), mustReq(t, "GET", e.appURL+path, nil))
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

// Visitors see what runs and when, and nothing about who.
func TestPublicRunsRevealNothingAboutMembers(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	alice, bob, carol := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "carol")
	var tag struct {
		ID string `json:"id"`
	}
	alice.mustJSON("POST", "/api/tags", map[string]any{"name": "SecretTag", "colorSlot": "tag-3"}, 201, &tag)
	ev := bob.createEvent(future(map[string]any{"instanceId": "onyxias-lair", "description": "SecretNotes", "location": "SecretSpot", "tags": []string{tag.ID}, "rrule": "FREQ=WEEKLY;COUNT=3"}))
	first := ev.StartUTC
	carol.signUp(ev, &first, "Secretcarol Stone", "going", 200)
	carol.mustJSON("POST", "/api/events/"+ev.ID+"/comments", map[string]any{"body": "SecretComment"}, 201, nil)
	bob.mustJSON("PATCH", "/api/events/"+ev.ID+"?scope=this&occurrence="+url.QueryEscape(first.Format(time.RFC3339)), map[string]any{"location": "SecretOverride"}, 200, nil, "If-Match", "1")

	const window = "from=2099-01-01T00:00:00Z&to=2099-02-01T00:00:00Z"
	st, list := anonymous(t, e, "/api/public/runs?"+window)
	if st != 200 || strings.Count(list, "Onyxia's Lair") != 3 {
		t.Fatalf("public list: %d %s", st, list)
	}
	st, one := anonymous(t, e, "/api/public/runs/"+ev.ID)
	if st != 200 || !strings.Contains(one, "Onyxia's Lair") {
		t.Fatalf("public run: %d %s", st, one)
	}
	st, info := anonymous(t, e, "/api/public/info")
	if st != 200 || !strings.Contains(info, "https://discord.gg/example") || !strings.Contains(info, "Barrow Deeps") {
		t.Fatalf("public info: %d %s", st, info)
	}
	for name, body := range map[string]string{"list": list, "one": one, "info": info} {
		for _, leak := range []string{"Secret", "secret", bob.ID, carol.ID, alice.ID, tag.ID, "Bob", "Carol", "signup", "filled", "comments", "owner"} {
			if strings.Contains(body, leak) {
				t.Errorf("%s reveals %q: %s", name, leak, body)
			}
		}
	}
	// Exactly these fields; anything new has to be decided on here.
	var runs struct {
		Runs []map[string]any `json:"runs"`
	}
	if err := json.Unmarshal([]byte(list), &runs); err != nil {
		t.Fatal(err)
	}
	allowed := []string{"id", "title", "runType", "instanceId", "start", "end", "startUtc", "endUtc", "timeZone", "rrule", "status", "occurrence"}
	for k := range runs.Runs[0] {
		if !slices.Contains(allowed, k) {
			t.Errorf("unexpected public field %q", k)
		}
	}
	// Search would reveal what notes say, so it is refused or ignored.
	if _, b := anonymous(t, e, "/api/public/runs?"+window+"&q=nothing-matches-this"); strings.Count(b, "Onyxia's Lair") != 3 {
		t.Errorf("public search has an effect: %s", b)
	}
	// Type filter works; deleted runs vanish.
	if _, b := anonymous(t, e, "/api/public/runs?"+window+"&type=dungeon-5"); strings.Contains(b, ev.ID) {
		t.Error("type filter ignored")
	}
	bob.status("DELETE", "/api/events/"+ev.ID, nil)
	if st, _ := anonymous(t, e, "/api/public/runs/"+ev.ID); st != 404 {
		t.Errorf("deleted run still public: %d", st)
	}
}

// Every documented operation outside /api/public must refuse visitors.
func TestEverythingElseNeedsSignIn(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	n := 0
	for path, item := range e.srv.OpenAPI().Paths {
		if strings.HasPrefix(path, "/api/public/") || item.Get == nil {
			continue
		}
		n++
		q := "?from=2099-01-01T00:00:00Z&to=2099-02-01T00:00:00Z"
		if st, b := anonymous(t, e, strings.ReplaceAll(path, "{id}", "x")+q); st != 401 {
			t.Errorf("GET %s: %d %s", path, st, b)
		}
	}
	if n < 10 {
		t.Fatalf("only %d operations checked", n)
	}
	// Writes without a session are refused too.
	r := mustReq(t, "PUT", e.appURL+"/api/events/x/signups/me", strings.NewReader(`{"characterName":"Eve Stone","class":"mage","spec":"frost","status":"going"}`))
	r.Header.Set("Content-Type", "application/json")
	if resp := mustDo(t, e.newBrowser(), r); resp.StatusCode != 401 && resp.StatusCode != 403 {
		t.Errorf("anonymous sign-up: %d", resp.StatusCode)
	}
}

func TestOnlyGuildMembersGetASession(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	c := e.newBrowser()
	resp := e.loginFlow(t, c, "eve", "")
	page := readAll(resp)
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(page, "https://discord.gg/example") {
		t.Fatalf("outsider: %d %s", resp.StatusCode, page)
	}
	if st := mustDo(t, c, mustReq(t, "GET", e.appURL+"/api/me", nil)).StatusCode; st != 401 {
		t.Errorf("outsider has a session: %d", st)
	}
	var users int64
	e.db.R.Model(&store.User{}).Count(&users)
	if users != 0 {
		t.Errorf("outsider was stored")
	}
	// Joined, but the rules aren't accepted yet.
	e.discord.Update("eve", func(m *discordmock.Member) { m.InGuild, m.Pending = true, true })
	if resp := e.loginFlow(t, c, "eve", ""); resp.StatusCode != http.StatusForbidden {
		t.Errorf("pending member: %d", resp.StatusCode)
	}
	e.discord.Update("eve", func(m *discordmock.Member) { m.Pending = false })
	if eve := e.login(t, "eve"); eve.Role != "viewer" {
		t.Errorf("new member's role: %s", eve.Role)
	}
	// An outage is an error, never a membership answer.
	e.discord.SetDown(true)
	if resp := e.loginFlow(t, e.newBrowser(), "bob", ""); resp.StatusCode != http.StatusBadGateway {
		t.Errorf("during an outage: %d", resp.StatusCode)
	}
}

func TestLeavingTheGuildEndsAccess(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol, dave := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	carol2 := e.login(t, "carol") // a second device
	ev := bob.createEvent(future(nil))
	carol.signUp(ev, nil, "Carolina Stone", "going", 200)
	check := func() {
		t.Helper()
		if err := e.auth.RecheckMembers(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	check()
	if st := carol.status("GET", "/api/me", nil); st != 200 {
		t.Fatalf("member lost access: %d", st)
	}
	// Discord being down doesn't throw anyone out.
	e.discord.SetDown(true)
	check()
	e.discord.SetDown(false)
	if st := carol.status("GET", "/api/me", nil); st != 200 {
		t.Fatalf("outage ended a session: %d", st)
	}
	// The check leaves roles alone: they are set here, not in Discord.
	if st := dave.status("POST", "/api/events", map[string]any{"runType": "dungeon-5", "start": "2099-01-04T18:00:00", "end": "2099-01-04T21:00:00", "timeZone": "UTC"}); st != 201 {
		t.Errorf("a raid leader lost their role in the check: %d", st)
	}

	stream := carol.stream("")
	e.discord.Update("carol", func(m *discordmock.Member) { m.InGuild = false })
	check()
	for _, c := range []*client{carol, carol2} {
		if st := c.status("GET", "/api/events/"+ev.ID+"/signups", nil); st != 401 {
			t.Errorf("former member still reads rosters: %d", st)
		}
	}
	select {
	case <-stream.done:
	case <-time.After(5 * time.Second):
		t.Error("live stream stayed open")
	}
	if r := bob.roster(ev, nil); len(r.Signups) != 0 {
		t.Errorf("former member still on the roster: %+v", r.Signups)
	}
	// Deauthorizing the app ends that session.
	e.discord.RevokeTokens()
	check()
	if st := bob.status("GET", "/api/me", nil); st != 401 {
		t.Errorf("session outlived its token: %d", st)
	}
}

func TestSignupValidationAndSummary(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(map[string]any{"runType": "dungeon-5"}))
	for name, body := range map[string]map[string]any{
		"no name":      {"characterName": " ", "class": "mage", "spec": "frost", "status": "going"},
		"bad name":     {"characterName": "<b>x</b>", "class": "mage", "spec": "frost", "status": "going"},
		"wrong class":  {"characterName": "Carolina Stone", "class": "monk", "spec": "frost", "status": "going"},
		"wrong role":   {"characterName": "Carolina Stone", "class": "mage", "spec": "holy", "status": "going"},
		"bench itself": {"characterName": "Carolina Stone", "class": "mage", "spec": "frost", "status": "bench"},
	} {
		if st := carol.status("PUT", signupPath(ev, nil, "/me"), body); st != 422 {
			t.Errorf("%s: %d", name, st)
		}
	}
	r := carol.signUp(ev, nil, "Éowyn Stone", "going", 200)
	if r.Size != 5 || r.Filled != 1 || !r.Open || len(r.Signups) != 1 || r.Signups[0].User.ID != carol.ID {
		t.Fatalf("roster: %+v", r)
	}
	carol.signUp(ev, nil, "Éowyn Stone", "tentative", 200) // changes, doesn't add
	l := carol.list("2099-01-01T00:00:00Z", "2099-01-31T00:00:00Z")
	if s := l[0].Signups; s == nil || s.Mine != "tentative" || s.Filled != 0 || s.Size != 5 {
		t.Errorf("summary: %+v", s)
	}
	// Signing up subscribes to changes; the leader hears about it, folded.
	bob.mustJSON("PATCH", "/api/events/"+ev.ID, map[string]any{"title": "Moved"}, 200, nil, "If-Match", "1")
	if items, _ := carol.inbox(); len(items) != 1 || items[0].Kind != "watch.updated" {
		t.Errorf("carol's inbox: %+v", items)
	}
	if items, _ := bob.inbox(); len(items) != 1 || items[0].Kind != "watch.signups" || items[0].Count != 2 {
		t.Errorf("bob's inbox: %+v", items)
	}
	carol.mustJSON("DELETE", signupPath(ev, nil, "/me"), nil, 200, &r)
	if len(r.Signups) != 0 {
		t.Errorf("after withdrawing: %+v", r)
	}
	if st := carol.status("DELETE", signupPath(ev, nil, "/me"), nil); st != 200 {
		t.Errorf("withdrawing twice: %d", st)
	}
	// Closed once the run is over.
	past := bob.createEvent(map[string]any{"start": "2020-01-01T10:00:00", "end": "2020-01-01T12:00:00"})
	carol.signUp(past, nil, "Carolina Stone", "going", 422)
	if carol.roster(past, nil).Open {
		t.Error("a finished run is open")
	}
}

func TestStandbyMovesUp(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol, dave := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	ev := bob.createEvent(future(map[string]any{"runType": "dungeon-5"}))
	// Four other members got there first.
	for i, name := range []string{"Aa", "Bb", "Cc", "Dd"} {
		u := store.User{ID: store.NewID(), DiscordID: "40000000000000000" + ver(int64(i)), DisplayName: name, Role: "viewer", RoleSource: "discord", GroupsJSON: "[]", Active: true}
		s := store.Signup{ID: store.NewID(), EventID: ev.ID, OccurrenceAt: store.OneOff, UserID: u.ID, CharacterName: name, Class: "rogue", Role: "dps", Status: "going", QueuedAt: time.Unix(int64(i+1), 0)}
		if err := e.db.W.Create(&u).Error; err != nil {
			t.Fatal(err)
		}
		if err := e.db.W.Create(&s).Error; err != nil {
			t.Fatal(err)
		}
	}
	onStandby := func(r domain.RosterDTO, c *client) bool {
		for _, s := range r.Signups {
			if s.User.ID == c.ID {
				return s.Standby
			}
		}
		t.Fatal("not on the roster")
		return false
	}
	carol.signUp(ev, nil, "Carolina Stone", "going", 200)
	time.Sleep(5 * time.Millisecond)
	r := dave.signUp(ev, nil, "Davos Stone", "going", 200)
	if r.Filled != 5 || onStandby(r, carol) || !onStandby(r, dave) {
		t.Fatalf("full run: %+v", r)
	}
	// Running late keeps the spot; dropping to tentative gives it up.
	if r = carol.signUp(ev, nil, "Carolina Stone", "late", 200); onStandby(r, carol) {
		t.Error("late lost the spot")
	}
	r = carol.signUp(ev, nil, "Carolina Stone", "tentative", 200)
	if onStandby(r, dave) {
		t.Error("standby did not move up")
	}
	if items, _ := dave.inbox(); len(items) == 0 || items[0].Kind != "signup.promoted" {
		t.Errorf("dave wasn't told: %+v", items)
	}
	time.Sleep(5 * time.Millisecond)
	if r = carol.signUp(ev, nil, "Carolina Stone", "going", 200); !onStandby(r, carol) {
		t.Error("coming back should mean the back of the line")
	}
}

func TestRaidLeaderManagesTheRoster(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	alice, bob, carol, dave := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	ev := bob.createEvent(future(nil))
	var r domain.RosterDTO
	carol.mustJSON("PUT", signupPath(ev, nil, "/me"), map[string]any{"characterName": "Carolina Stone", "class": "druid", "spec": "balance", "status": "going"}, 200, &r)
	path := "/api/signups/" + r.Signups[0].ID
	for _, c := range []*client{carol, dave} { // another leader's run is not dave's
		if st := c.status("PATCH", path, map[string]any{"status": "bench"}); st != 403 {
			t.Errorf("patch by %s: %d", c.Role, st)
		}
		if st := c.status("DELETE", path, nil); st != 403 {
			t.Errorf("remove by %s: %d", c.Role, st)
		}
	}
	bob.mustJSON("PATCH", path, map[string]any{"status": "bench", "spec": "feral-tank"}, 200, &r)
	if s := r.Signups[0]; s.Status != "bench" || s.Role != "tank" || r.Filled != 0 {
		t.Errorf("benched: %+v", s)
	}
	carol.signUp(ev, nil, "Carolina Stone", "going", 403)
	carol.signUp(ev, nil, "Carolina Stone", "absent", 200)
	alice.mustJSON("DELETE", path, nil, 200, &r)
	if len(r.Signups) != 0 {
		t.Errorf("removed: %+v", r)
	}
	kinds := map[string]bool{}
	items, _ := carol.inbox()
	for _, i := range items {
		kinds[i.Kind] = true
	}
	if !kinds["signup.changed"] || !kinds["signup.removed"] {
		t.Errorf("carol wasn't told: %v", kinds)
	}
	if st := bob.status("PATCH", path, map[string]any{"spec": "balance"}); st != 404 {
		t.Errorf("patching a removed sign-up: %d", st)
	}
}

// Each night of a repeating run has its own roster, and sign-ups stay with
// their night however the series is edited.
func TestRecurringSignups(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(map[string]any{"rrule": "FREQ=WEEKLY;COUNT=5"}))
	nights := func() []Event { return bob.list("2099-01-01T00:00:00Z", "2099-03-01T00:00:00Z") }
	// signedUp lists the nights (by date) carol is on.
	signedUp := func() string {
		var out []string
		for _, n := range carol.list("2099-01-01T00:00:00Z", "2099-03-01T00:00:00Z") {
			if n.Signups.Mine != "" {
				out = append(out, n.Start[5:10])
			}
		}
		return strings.Join(out, " ")
	}
	version := func(id string) string {
		var d Event
		bob.mustJSON("GET", "/api/events/"+id, nil, 200, &d)
		return ver(d.Version)
	}
	carol.signUp(ev, nil, "Carolina Stone", "going", 422) // which night?
	bogus := ev.StartUTC.Add(time.Hour)
	carol.signUp(ev, &bogus, "Carolina Stone", "going", 422)
	n := nights()
	carol.signUp(ev, n[1].Occurrence, "Carolina Stone", "going", 200)
	carol.signUp(ev, n[2].Occurrence, "Carolina Stone", "late", 200)
	carol.signUp(ev, n[3].Occurrence, "Carolina Stone", "going", 200)
	if got := signedUp(); got != "01-11 01-18 01-25" {
		t.Fatalf("signed up for %s", got)
	}

	// Move the whole series by exactly one interval, the hardest case for
	// the (event, occurrence, user) key, there and back.
	for _, d := range []struct{ start, end, want string }{
		{"2099-01-11T18:00:00", "2099-01-11T21:00:00", "01-18 01-25 02-01"},
		{"2099-01-04T18:00:00", "2099-01-04T21:00:00", "01-11 01-18 01-25"},
		{"2099-01-05T19:00:00", "2099-01-05T22:00:00", "01-12 01-19 01-26"},
	} {
		bob.mustJSON("PATCH", "/api/events/"+ev.ID, map[string]any{"start": d.start, "end": d.end}, 200, nil, "If-Match", version(ev.ID))
		if got := signedUp(); got != d.want {
			t.Fatalf("after moving to %s: %s, want %s", d.start, got, d.want)
		}
	}
	// Skip one night: its sign-up goes with it.
	n = nights()
	bob.status("DELETE", "/api/events/"+ev.ID+"?scope=this&occurrence="+url.QueryEscape(n[1].Occurrence.Format(time.RFC3339)), nil)
	// Split the series at the next one, an hour later.
	var tail Event
	bob.mustJSON("PATCH", "/api/events/"+ev.ID+"?scope=following&occurrence="+url.QueryEscape(n[2].Occurrence.Format(time.RFC3339)),
		map[string]any{"title": "Later", "start": "2099-01-19T20:00:00", "end": "2099-01-19T23:00:00"}, 200, &tail, "If-Match", version(ev.ID))
	if got := signedUp(); got != "01-19 01-26" {
		t.Fatalf("after skip and split: %s", got)
	}
	r := carol.roster(tail, ptrTime(tail.StartUTC))
	if len(r.Signups) != 1 || r.Signups[0].Status != "late" {
		t.Errorf("split-off night: %+v", r.Signups)
	}
	// Stop repeating: the first night's sign-up remains.
	bob.mustJSON("PATCH", "/api/events/"+tail.ID, map[string]any{"rrule": ""}, 200, nil, "If-Match", version(tail.ID))
	if got := signedUp(); got != "01-19" {
		t.Errorf("after ending the series: %s", got)
	}
	// And start again.
	bob.mustJSON("PATCH", "/api/events/"+tail.ID, map[string]any{"rrule": "FREQ=WEEKLY;COUNT=2"}, 200, nil, "If-Match", version(tail.ID))
	if got := signedUp(); got != "01-19" {
		t.Errorf("after repeating again: %s", got)
	}
}

func ptrTime(t time.Time) *time.Time { return &t }

func TestSignupsAreLive(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	ev := bob.createEvent(future(nil))
	s := bob.stream("")
	time.Sleep(100 * time.Millisecond)
	carol.signUp(ev, nil, "Carolina Stone", "going", 200)
	var p struct {
		EventID string `json:"eventId"`
	}
	jsonPayload(t, s.next(t, "signup.changed"), &p)
	if p.EventID != ev.ID {
		t.Errorf("payload: %+v", p)
	}
}
