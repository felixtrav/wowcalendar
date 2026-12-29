package api_test

import (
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

	// Every night can have a sheet of its own.
	bob.mustJSON("PATCH", "/api/events/"+run.ID+"?scope=this&occurrence=2099-01-12T20:00:00Z", map[string]any{"softReserveUrl": "softres.it/raid/second"}, 200, nil, "If-Match", ver(run.Version))
	const window = "from=2099-01-01T00:00:00Z&to=2099-01-20T00:00:00Z"
	var list struct{ Events []Event }
	carol.mustJSON("GET", "/api/events?"+window, nil, 200, &list)
	got := map[string]string{}
	for _, ev := range list.Events {
		got[ev.Start[:10]] = ev.SoftReserveURL
	}
	if got["2099-01-05"] != "https://softres.it/raid/first1" || got["2099-01-12"] != "https://softres.it/raid/second" || got["2099-01-19"] != "https://softres.it/raid/first1" {
		t.Fatalf("%v", got)
	}

	// Visitors see the runs, not the sheets.
	if st, body := anonymous(t, e, "/api/public/runs?"+window); st != 200 || strings.Contains(body, "softres") {
		t.Fatalf("public list: %d %s", st, body)
	}
}
