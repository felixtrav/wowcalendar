package api_test

import (
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

func TestCancellingARun(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	start := time.Now().UTC().Add(-time.Hour).Truncate(time.Second)
	run := func(extra map[string]any) Event {
		m := map[string]any{"timeZone": "UTC", "runType": "raid-10", "instanceId": "barrow-deeps",
			"start": start.Format("2006-01-02T15:04:05"), "end": start.Add(3 * time.Hour).Format("2006-01-02T15:04:05")}
		for k, v := range extra {
			m[k] = v
		}
		return bob.createEvent(m)
	}
	cancel := func(c *client, ev Event, occ *time.Time, on bool, reason string, want int) (r domain.RosterDTO) {
		t.Helper()
		p := "/api/events/" + ev.ID + "/cancelled"
		if occ != nil {
			p += "?occurrence=" + url.QueryEscape(occ.Format(time.RFC3339))
		}
		var out any
		if want == 200 {
			out = &r
		}
		c.mustJSON("PUT", p, map[string]any{"cancelled": on, "reason": reason}, want, out)
		return r
	}
	saved := func() int { return len(carol.lockouts(start).Characters) }

	ev := run(nil)
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	raid, _ := wow.InstanceByID("barrow-deeps")
	bosses := map[string]any{"bosses": []string{raid.Bosses[0].ID}}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/defeated", bosses, 200, nil)
	if saved() != 1 {
		t.Fatal("nobody is saved")
	}

	cancel(carol, ev, nil, true, "", 403)
	cancel(bob, ev, nil, true, strings.Repeat("x", 201), 422)
	r := cancel(bob, ev, nil, true, "  Not enough\nhealers ", 200)
	if r.Open || r.Cancellation == nil || r.Cancellation.Reason != "Not enough healers" || len(r.Signups) != 1 {
		t.Fatalf("cancelled: %+v", r)
	}
	// Nothing about it can change, and it saves nobody.
	carol.signUp(ev, nil, "Jaina Stone", "late", 422)
	for _, st := range []int{
		carol.status("DELETE", "/api/events/"+ev.ID+"/signups/me", nil),
		bob.status("PATCH", "/api/signups/"+r.Signups[0].ID, map[string]any{"noShow": true}),
		bob.status("PUT", "/api/events/"+ev.ID+"/started", map[string]any{"started": true}),
		bob.status("PUT", "/api/events/"+ev.ID+"/closed", map[string]any{"closed": true}),
		bob.status("PUT", "/api/events/"+ev.ID+"/defeated", bosses),
	} {
		if st != 422 {
			t.Errorf("changed a cancelled run: %d", st)
		}
	}
	if saved() != 0 {
		t.Error("saved by a cancelled run")
	}
	var box struct{ Items []domain.NotificationDTO }
	carol.mustJSON("GET", "/api/inbox", nil, 200, &box)
	if len(box.Items) != 1 || box.Items[0].Kind != "watch.cancelled" {
		t.Errorf("inbox: %+v", box.Items)
	}

	// Visitors see that it is cancelled, but not why.
	status, body := anonymous(t, e, "/api/public/runs/"+ev.ID)
	if status != 200 || !strings.Contains(body, `"cancelled":true`) || strings.Contains(body, "healers") {
		t.Errorf("visitors: %d %s", status, body)
	}

	if r = cancel(bob, ev, nil, false, "", 200); !r.Open || r.Cancellation != nil || len(r.Defeated) != 1 || saved() != 1 {
		t.Errorf("restored: %+v", r)
	}

	// Each night is cancelled on its own, and stays so when the series moves.
	weekly := run(map[string]any{"rrule": "FREQ=WEEKLY"})
	first := weekly.StartUTC
	next := first.Add(7 * 24 * time.Hour)
	cancel(bob, weekly, &next, true, "", 200)
	if carol.roster(weekly, &first).Cancellation != nil || carol.roster(weekly, &next).Cancellation == nil {
		t.Error("cancelling one night")
	}
	bob.mustJSON("PATCH", "/api/events/"+weekly.ID+"?scope=all&occurrence="+url.QueryEscape(first.Format(time.RFC3339)),
		map[string]any{"start": first.Add(-time.Hour).Format("2006-01-02T15:04:05"), "end": first.Format("2006-01-02T15:04:05")}, 200, nil, "If-Match", ver(weekly.Version))
	moved := next.Add(-time.Hour)
	if carol.roster(weekly, &moved).Cancellation == nil {
		t.Error("restored by moving the series")
	}
	bob.mustJSON("DELETE", "/api/events/"+weekly.ID+"?scope=this&occurrence="+url.QueryEscape(moved.Format(time.RFC3339)), nil, 204, nil)
	var n int64
	e.db.R.Model(&store.RunCancellation{}).Where("event_id = ?", weekly.ID).Count(&n)
	if n != 0 {
		t.Errorf("%d cancellations left behind", n)
	}
}
