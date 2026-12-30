package api_test

import (
	"slices"
	"strings"
	"testing"
)

func TestPlannedBossesAndEntrance(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	raid := func(extra map[string]any) map[string]any {
		b := map[string]any{"runType": "raid-10", "instanceId": "barrow-deeps", "start": "2099-01-05T20:00:00", "end": "2099-01-05T23:00:00", "timeZone": "UTC", "rrule": "FREQ=WEEKLY"}
		for k, v := range extra {
			b[k] = v
		}
		return b
	}
	for _, bad := range []map[string]any{{"plannedBosses": []string{"onyxia"}}, {"entrance": "stormwind"}} {
		if st := bob.status("POST", "/api/events", raid(bad)); st != 422 {
			t.Errorf("%v: %d", bad, st)
		}
	}
	run := bob.createEvent(raid(map[string]any{"plannedBosses": []string{"khalith", "chillhowl", "khalith"}, "entrance": "winterspring"}))
	if !slices.Equal(run.PlannedBosses, []string{"chillhowl", "khalith"}) || run.Entrance != "winterspring" {
		t.Fatalf("created %v %q", run.PlannedBosses, run.Entrance)
	}

	// One night can go for other bosses, or somewhere else entirely.
	version := run.Version
	night := func(at string, body map[string]any) {
		t.Helper()
		var out Event
		bob.mustJSON("PATCH", "/api/events/"+run.ID+"?scope=this&occurrence="+at+"T20:00:00Z", body, 200, &out, "If-Match", ver(version))
		version = out.Version
	}
	night("2099-01-12", map[string]any{"plannedBosses": []string{"umbrinoth"}, "entrance": ""})
	night("2099-01-19", map[string]any{"runType": "raid-40", "instanceId": "onyxias-lair"})
	const window = "from=2099-01-01T00:00:00Z&to=2099-01-27T00:00:00Z"
	var list struct{ Events []Event }
	carol.mustJSON("GET", "/api/events?"+window, nil, 200, &list)
	want := []string{"chillhowl,khalith winterspring", "umbrinoth ", " ", "chillhowl,khalith winterspring"}
	for i, ev := range list.Events {
		if got := strings.Join(ev.PlannedBosses, ",") + " " + ev.Entrance; got != want[i] {
			t.Errorf("night %d: %q, want %q", i, got, want[i])
		}
	}

	// Another destination drops the plan for the old one.
	var out Event
	bob.mustJSON("PATCH", "/api/events/"+run.ID, map[string]any{"runType": "raid-20", "instanceId": "hyjal-summit"}, 200, &out, "If-Match", ver(version))
	if len(out.PlannedBosses) != 0 || out.Entrance != "" {
		t.Errorf("kept %v %q", out.PlannedBosses, out.Entrance)
	}
	if st, body := anonymous(t, e, "/api/public/runs?"+window); st != 200 || strings.Contains(body, "plannedBosses") || strings.Contains(body, "entrance") {
		t.Errorf("public list: %d %s", st, body)
	}
}
