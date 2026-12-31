package api_test

import (
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/domain"
)

func TestLootSystems(t *testing.T) {
	e := newEnv(t, options{})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	if ev := bob.createEvent(map[string]any{"title": "Before"}); ev.LootSystem != "" {
		t.Fatalf("no default yet, got %q", ev.LootSystem)
	}
	var st domain.Settings
	alice.mustJSON("GET", "/api/settings", nil, 200, &st)
	st.DefaultLootSystem = "finders-keepers"
	if code := alice.status("PUT", "/api/settings", st); code != 422 {
		t.Fatalf("unknown loot system: %d", code)
	}
	st.DefaultLootSystem = "soft-reserve"
	alice.mustJSON("PUT", "/api/settings", st, 200, &st)

	run := bob.createEvent(map[string]any{"title": "Default", "rrule": "FREQ=WEEKLY"})
	if run.LootSystem != "soft-reserve" {
		t.Fatalf("default not applied: %q", run.LootSystem)
	}
	if ev := bob.createEvent(map[string]any{"title": "Own", "lootSystem": "dkp"}); ev.LootSystem != "dkp" {
		t.Fatalf("choice ignored: %q", ev.LootSystem)
	}
	if ev := bob.createEvent(map[string]any{"title": "None", "lootSystem": ""}); ev.LootSystem != "" {
		t.Fatalf("undecided ignored: %q", ev.LootSystem)
	}
	if code := bob.status("POST", "/api/events", map[string]any{"runType": "raid-40", "start": "2026-11-02T10:00:00", "end": "2026-11-02T11:00:00", "timeZone": "UTC", "lootSystem": "x"}); code != 422 {
		t.Fatalf("unknown loot system: %d", code)
	}

	// One night can differ from its series.
	bob.mustJSON("PATCH", "/api/events/"+run.ID+"?scope=this&occurrence=2026-11-09T10:00:00Z", map[string]any{"lootSystem": "loot-council"}, 200, nil, "If-Match", ver(run.Version))
	got := map[string]string{}
	for _, ev := range bob.list("2026-11-01T00:00:00Z", "2026-11-20T00:00:00Z") {
		if ev.ID == run.ID {
			got[ev.Start[:10]] = ev.LootSystem
		}
	}
	if got["2026-11-02"] != "soft-reserve" || got["2026-11-09"] != "loot-council" || got["2026-11-16"] != "soft-reserve" {
		t.Fatalf("loot by night: %v", got)
	}
}

func TestGuildRuns(t *testing.T) {
	e := newEnv(t, options{})
	alice, bob, carol := e.login(t, "alice"), e.login(t, "bob"), e.login(t, "carol")
	clock := time.Date(2026, 12, 16, 20, 30, 0, 0, time.UTC)
	e.svc.Now = func() time.Time { return clock }
	body := func() map[string]any {
		return map[string]any{"runType": "raid-10", "instanceId": "barrow-deeps", "start": "2026-12-09T20:00:00", "end": "2026-12-09T23:00:00",
			"timeZone": "UTC", "rrule": "FREQ=WEEKLY;BYDAY=WE", "guildRun": true}
	}
	if code := bob.status("POST", "/api/events", body()); code != 403 {
		t.Fatalf("a raid leader set up a guild run: %d", code)
	}
	once := body()
	once["rrule"] = ""
	if code := alice.status("POST", "/api/events", once); code != 422 {
		t.Fatalf("a guild run that doesn't repeat: %d", code)
	}
	run := alice.createEvent(body())
	// Anyone may still plan their own run to the same raid.
	bob.createEvent(map[string]any{"runType": "raid-10", "instanceId": "barrow-deeps", "start": "2026-12-23T20:00:00", "end": "2026-12-23T23:00:00"})
	if code := bob.status("PATCH", "/api/events/"+run.ID, map[string]any{"guildRun": false}, "If-Match", "1"); code != 403 {
		t.Fatalf("a raid leader unmarked a guild run: %d", code)
	}

	// A raid has one weekly run; another raid can have its own.
	if code := alice.status("POST", "/api/events", body()); code != 422 {
		t.Fatalf("a second weekly run to the raid: %d", code)
	}
	other := body()
	other["instanceId"], other["runType"] = "hyjal-summit", "raid-20"
	hyjal := alice.createEvent(other)
	if !hyjal.GuildRun {
		t.Fatal("no weekly run to another raid")
	}
	// Sent to the taken raid, it goes on as an ordinary run.
	alice.mustJSON("PATCH", "/api/events/"+hyjal.ID, map[string]any{"instanceId": "barrow-deeps", "runType": "raid-10"}, 200, &hyjal, "If-Match", ver(hyjal.Version))
	if hyjal.GuildRun || hyjal.RRule == "" {
		t.Fatalf("second weekly run by editing: %+v", hyjal)
	}
	if code := alice.status("PATCH", "/api/events/"+hyjal.ID, map[string]any{"guildRun": true}, "If-Match", ver(hyjal.Version)); code != 422 {
		t.Fatalf("marked a second weekly run: %d", code)
	}
	if code := alice.status("DELETE", "/api/events/"+hyjal.ID, nil); code >= 300 {
		t.Fatalf("delete: %d", code)
	}

	list := func(c *client) []domain.GuildRun {
		var b struct{ Runs []domain.GuildRun }
		c.mustJSON("GET", "/api/guild-runs", nil, 200, &b)
		return b.Runs
	}
	// Tonight's run has started, so changes begin next week.
	runs := list(carol)
	if len(runs) != 1 || runs[0].Run.ID != run.ID || runs[0].Next.Start != "2026-12-23T20:00:00" {
		t.Fatalf("guild runs: %+v", runs)
	}
	// The lockout tells the guild's night from Bob's.
	for _, n := range carol.lockouts(clock.Add(7 * 24 * time.Hour)).Runs {
		if n.GuildRun != (n.EventID == run.ID) {
			t.Errorf("lockout night: %+v", n)
		}
	}
	next := runs[0].Next.Occurrence.Format(time.RFC3339)
	var moved Event
	alice.mustJSON("PATCH", "/api/events/"+run.ID+"?scope=following&occurrence="+next, map[string]any{"start": "2026-12-24T19:00:00", "end": "2026-12-24T22:00:00"},
		200, &moved, "If-Match", ver(runs[0].Run.Version))
	if runs = list(carol); len(runs) != 1 || runs[0].Run.ID != moved.ID || runs[0].Next.Start != "2026-12-24T19:00:00" || !runs[0].Run.GuildRun {
		t.Fatalf("after moving: %+v", runs)
	}
	if past := bob.list("2026-12-08T00:00:00Z", "2026-12-18T00:00:00Z"); len(past) != 2 || past[1].Start != "2026-12-16T20:00:00" {
		t.Fatalf("past nights changed: %+v", past)
	}
	// Restored after another took its place, a run is an ordinary one.
	if code := alice.status("DELETE", "/api/events/"+moved.ID, nil); code >= 300 {
		t.Fatalf("delete: %d", code)
	}
	fresh := body()
	fresh["start"], fresh["end"], fresh["rrule"] = "2026-12-25T20:00:00", "2026-12-25T23:00:00", "FREQ=WEEKLY;BYDAY=FR"
	second := alice.createEvent(fresh)
	alice.mustJSON("POST", "/api/events/"+moved.ID+"/restore", nil, 200, &moved)
	if moved.GuildRun || !second.GuildRun {
		t.Fatalf("restored: %+v", moved)
	}
	moved = second
	// Ending the series ends the default.
	alice.mustJSON("PATCH", "/api/events/"+moved.ID, map[string]any{"rrule": ""}, 200, &moved, "If-Match", ver(moved.Version))
	if moved.GuildRun || len(list(carol)) != 0 {
		t.Fatal("a single run is still a weekly default")
	}
	if code := (&client{t: t, e: e, http: e.newBrowser()}).status("GET", "/api/guild-runs", nil); code != 401 {
		t.Fatalf("visitor: %d", code)
	}
}
