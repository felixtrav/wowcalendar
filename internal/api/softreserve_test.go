package api_test

import (
	"slices"
	"strings"
	"testing"
)

func TestSoftReserveLink(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	run := bob.createEvent(map[string]any{"start": "2099-01-05T20:00:00", "end": "2099-01-05T23:00:00", "timeZone": "UTC", "rrule": "FREQ=WEEKLY",
		"softReserveUrl": "https://softres.it/raid/first1?adminToken=s3cret"})
	if run.SoftReserveURL != "https://softres.it/raid/first1" {
		t.Fatalf("saved %q", run.SoftReserveURL)
	}
	if st := bob.status("POST", "/api/events", map[string]any{"runType": "raid-40", "start": "2099-01-05T20:00:00", "end": "2099-01-05T23:00:00", "timeZone": "UTC", "softReserveUrl": "javascript:alert(1)"}); st != 422 {
		t.Fatalf("not a web link: %d", st)
	}

	const window = "from=2099-01-01T00:00:00Z&to=2099-01-27T00:00:00Z"
	sheets := func(want ...string) {
		t.Helper()
		var list struct{ Events []Event }
		carol.mustJSON("GET", "/api/events?"+window, nil, 200, &list)
		var got []string
		for _, ev := range list.Events {
			got = append(got, strings.TrimPrefix(ev.SoftReserveURL, "https://softres.it/raid/"))
			if ev.Overridden {
				t.Errorf("%s counts as changed", ev.Start)
			}
		}
		if !slices.Equal(got, want) {
			t.Fatalf("sheets %q, want %q", got, want)
		}
	}
	// A link never spreads to other nights, whatever the scope it is saved with.
	sheets("first1", "", "", "")
	patch := func(id, scope, night, link string) Event {
		t.Helper()
		var cur, out Event
		bob.mustJSON("GET", "/api/events/"+id, nil, 200, &cur)
		bob.mustJSON("PATCH", "/api/events/"+id+"?scope="+scope+"&occurrence="+night+"T20:00:00Z", map[string]any{"softReserveUrl": link}, 200, &out, "If-Match", ver(cur.Version))
		return out
	}
	patch(run.ID, "this", "2099-01-12", "softres.it/raid/second")
	sheets("first1", "second", "", "")
	patch(run.ID, "all", "2099-01-19", "softres.it/raid/third")
	sheets("first1", "second", "third", "")
	patch(run.ID, "all", "2099-01-05", "")
	sheets("", "second", "third", "")
	tail := patch(run.ID, "following", "2099-01-12", "softres.it/raid/split")
	sheets("", "split", "third", "")
	patch(tail.ID, "this", "2099-01-26", "softres.it/raid/last")
	sheets("", "split", "third", "last")

	// Visitors see the runs, not the sheets.
	if st, body := anonymous(t, e, "/api/public/runs?"+window); st != 200 || strings.Contains(body, "softres") {
		t.Fatalf("public list: %d %s", st, body)
	}
}
