package api_test

import (
	"net/url"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

func TestClosingARun(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol := e.login(t, "bob"), e.login(t, "carol")
	at := func(d time.Duration) string { return time.Now().UTC().Add(d).Format("2006-01-02T15:04:05") }
	run := func(start, end time.Duration, extra map[string]any) Event {
		m := map[string]any{"timeZone": "UTC", "runType": "raid-10", "instanceId": "barrow-deeps", "start": at(start), "end": at(end)}
		for k, v := range extra {
			m[k] = v
		}
		return bob.createEvent(m)
	}
	closeRun := func(c *client, ev Event, occ *time.Time, closed bool, want int) (r domain.RosterDTO) {
		t.Helper()
		path := "/api/events/" + ev.ID + "/closed"
		if occ != nil {
			path += "?occurrence=" + url.QueryEscape(occ.Format(time.RFC3339))
		}
		var out any
		if want == 200 {
			out = &r
		}
		c.mustJSON("PUT", path, map[string]any{"closed": closed}, want, out)
		return r
	}

	// Running past its scheduled end, a run stays open; defeating bosses doesn't close it either.
	ev := run(-3*time.Hour, -time.Hour, nil)
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	raid, _ := wow.InstanceByID("barrow-deeps")
	all := []string{}
	for _, b := range raid.Bosses {
		all = append(all, b.ID)
	}
	var r domain.RosterDTO
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/defeated", map[string]any{"bosses": all}, 200, &r)
	if !r.Open || len(r.Defeated) != len(all) {
		t.Fatalf("after the last boss: %+v", r)
	}
	bob.mustJSON("PUT", "/api/events/"+ev.ID+"/defeated", map[string]any{"bosses": []string{}}, 200, &r)
	if !r.Open || len(r.Defeated) != 0 {
		t.Fatalf("after taking it back: %+v", r)
	}

	// Closing is up to the raid leader, and can be undone.
	closeRun(carol, ev, nil, true, 403)
	if r := closeRun(bob, ev, nil, true, 200); r.Open || len(r.Signups) != 1 {
		t.Fatalf("closed: %+v", r)
	}
	carol.signUp(ev, nil, "Jaina Stone", "late", 422)
	if st := bob.status("PATCH", "/api/signups/"+r.Signups[0].ID, map[string]any{"status": "bench"}); st != 422 {
		t.Fatalf("benched on a closed run: %d", st)
	}
	if r := closeRun(bob, ev, nil, false, 200); !r.Open {
		t.Fatal("not reopened")
	}
	carol.signUp(ev, nil, "Jaina Stone", "late", 200)

	// Forgotten runs close after a day, and can still be reopened.
	old := run(-30*time.Hour, -25*time.Hour, nil)
	if carol.roster(old, nil).Open {
		t.Error("open a day after its end")
	}
	if !closeRun(bob, old, nil, false, 200).Open {
		t.Error("an old run can't be reopened")
	}
	closeRun(bob, run(time.Hour, 2*time.Hour, nil), nil, true, 422)

	// Moving a closed run ahead opens it again.
	closeRun(bob, ev, nil, true, 200)
	bob.mustJSON("PATCH", "/api/events/"+ev.ID, map[string]any{"start": at(24 * time.Hour), "end": at(26 * time.Hour)}, 200, nil, "If-Match", ver(ev.Version))
	if !carol.roster(ev, nil).Open {
		t.Error("a moved run is still closed")
	}

	// Each night of a series is closed on its own, and keeps that when the series moves.
	weekly := run(-3*time.Hour, -2*time.Hour, map[string]any{"rrule": "FREQ=WEEKLY"})
	first := weekly.StartUTC
	next := first.Add(7 * 24 * time.Hour)
	closeRun(bob, weekly, nil, true, 422)
	if closeRun(bob, weekly, &first, true, 200).Open || !carol.roster(weekly, &next).Open {
		t.Error("closing one night")
	}
	bob.mustJSON("PATCH", "/api/events/"+weekly.ID+"?scope=all&occurrence="+url.QueryEscape(first.Format(time.RFC3339)),
		map[string]any{"start": first.Add(-time.Hour).Format("2006-01-02T15:04:05"), "end": first.Format("2006-01-02T15:04:05")}, 200, nil, "If-Match", ver(weekly.Version))
	moved := first.Add(-time.Hour)
	if carol.roster(weekly, &moved).Open {
		t.Error("reopened by moving the series")
	}
	bob.mustJSON("DELETE", "/api/events/"+weekly.ID+"?scope=this&occurrence="+url.QueryEscape(moved.Format(time.RFC3339)), nil, 204, nil)
	var n int64
	e.db.R.Model(&store.RunClosing{}).Where("event_id = ?", weekly.ID).Count(&n)
	if n != 0 {
		t.Errorf("%d closings left behind", n)
	}
}

func TestStartingARun(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol, dave := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	start := time.Now().UTC().Add(48 * time.Hour).Truncate(time.Second)
	run := func(extra map[string]any) Event {
		m := map[string]any{"timeZone": "UTC", "runType": "raid-10", "instanceId": "barrow-deeps",
			"start": start.Format("2006-01-02T15:04:05"), "end": start.Add(time.Hour).Format("2006-01-02T15:04:05")}
		for k, v := range extra {
			m[k] = v
		}
		return bob.createEvent(m)
	}
	path := func(ev Event, occ *time.Time) string {
		p := "/api/events/" + ev.ID + "/started"
		if occ != nil {
			p += "?occurrence=" + url.QueryEscape(occ.Format(time.RFC3339))
		}
		return p
	}

	// Started ahead of time, the roster is locked for members but not for the raid leader.
	ev := run(nil)
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	carol.mustJSON("PUT", path(ev, nil), map[string]any{"started": true}, 403, nil)
	var r domain.RosterDTO
	for range 2 { // twice is fine
		bob.mustJSON("PUT", path(ev, nil), map[string]any{"started": true}, 200, &r)
	}
	if !r.Started || !r.Open {
		t.Fatalf("started: %+v", r)
	}
	carol.signUp(ev, nil, "Jaina Stone", "late", 422)
	dave.signUp(ev, nil, "Thrall Stone", "going", 422)
	if st := carol.status("DELETE", "/api/events/"+ev.ID+"/signups/me", nil); st != 422 {
		t.Errorf("left a started run: %d", st)
	}
	if st := bob.status("PATCH", "/api/signups/"+r.Signups[0].ID, map[string]any{"status": "bench"}); st != 200 {
		t.Errorf("the raid leader benching: %d", st)
	}
	var n int64
	e.db.R.Model(&store.Activity{}).Where("event_id = ? AND action = ?", ev.ID, "event.started").Count(&n)
	if n != 1 {
		t.Errorf("recorded %d times", n)
	}
	bob.mustJSON("PUT", path(ev, nil), map[string]any{"started": false}, 200, &r)
	if r.Started {
		t.Error("still locked")
	}
	dave.signUp(ev, nil, "Thrall Stone", "going", 200)
	if st := carol.status("DELETE", "/api/events/"+ev.ID+"/signups/me", nil); st >= 300 {
		t.Errorf("leaving after unlocking: %d", st)
	}

	// Each night of a series starts on its own, and stays started when the series moves.
	weekly := run(map[string]any{"rrule": "FREQ=WEEKLY"})
	first := weekly.StartUTC
	next := first.Add(7 * 24 * time.Hour)
	bob.mustJSON("PUT", path(weekly, &first), map[string]any{"started": true}, 200, nil)
	if !carol.roster(weekly, &first).Started || carol.roster(weekly, &next).Started {
		t.Error("starting one night")
	}
	moved := first.Add(-time.Hour)
	bob.mustJSON("PATCH", "/api/events/"+weekly.ID+"?scope=all&occurrence="+url.QueryEscape(first.Format(time.RFC3339)),
		map[string]any{"start": moved.Format("2006-01-02T15:04:05"), "end": first.Format("2006-01-02T15:04:05")}, 200, nil, "If-Match", ver(weekly.Version))
	if !carol.roster(weekly, &moved).Started {
		t.Error("unlocked by moving the series")
	}
	bob.mustJSON("DELETE", "/api/events/"+weekly.ID+"?scope=this&occurrence="+url.QueryEscape(moved.Format(time.RFC3339)), nil, 204, nil)
	e.db.R.Model(&store.RunStart{}).Where("event_id = ?", weekly.ID).Count(&n)
	if n != 0 {
		t.Errorf("%d starts left behind", n)
	}
}
