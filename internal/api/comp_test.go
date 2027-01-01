package api_test

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/discordmock"
	"github.com/felixtrav/wow-calendar/internal/domain"
	"github.com/felixtrav/wow-calendar/internal/store"
)

func TestRaidComp(t *testing.T) {
	e := newEnv(t, options{})
	bob, carol, dave := e.login(t, "bob"), e.login(t, "carol"), e.login(t, "dave")
	path := func(ev Event, occ *time.Time) string {
		p := "/api/events/" + ev.ID + "/comp"
		if occ != nil {
			p += "?occurrence=" + url.QueryEscape(occ.Format(time.RFC3339))
		}
		return p
	}
	slots := func(ids ...string) map[string]any { return map[string]any{"slots": append([]string{}, ids...)} }

	ev := bob.createEvent(future(map[string]any{"runType": "raid-10"}))
	carol.signUp(ev, nil, "Jaina Stone", "going", 200)
	r := dave.signUp(ev, nil, "Thrall Stone", "tentative", 200)
	jaina, thrall := r.Signups[0].ID, r.Signups[1].ID
	if r.Comp != nil {
		t.Fatalf("a comp before there is one: %+v", r.Comp)
	}

	// Only the raid leader plans, and only with whoever may come.
	carol.mustJSON("PUT", path(ev, nil), slots(jaina), 403, nil)
	bob.mustJSON("PUT", path(ev, nil), slots(jaina, jaina), 422, nil)
	bob.mustJSON("PUT", path(ev, nil), slots("nobody"), 422, nil)
	bob.mustJSON("PUT", path(ev, nil), slots(make([]string, 11)...), 422, nil)
	bob.mustJSON("PUT", path(ev, nil), slots(thrall, "", "", "", "", "", jaina), 200, nil)
	c := carol.roster(ev, nil).Comp
	if c == nil || len(c.Slots) != 10 || c.Slots[0] != thrall || c.Slots[6] != jaina || len(c.Dropped) != 0 {
		t.Fatalf("members see %+v", c)
	}

	// Whoever drops out frees the slot, and the raid leader learns who it was.
	carol.signUp(ev, nil, "Jaina Stone", "absent", 200)
	dave.mustJSON("DELETE", "/api/events/"+ev.ID+"/signups/me", nil, 200, nil)
	c = bob.roster(ev, nil).Comp
	want := []domain.CompDropped{{CharacterName: "Thrall Stone", Class: "mage", Group: 1}, {CharacterName: "Jaina Stone", Class: "mage", Group: 2}}
	if c == nil || !slices.Equal(c.Slots, make([]string, 10)) || !slices.Equal(c.Dropped, want) {
		t.Fatalf("after they dropped out: %+v", c)
	}
	bob.mustJSON("PUT", path(ev, nil), slots(jaina), 422, nil)
	carol.signUp(ev, nil, "Jaina Stone", "late", 200)
	if c = bob.roster(ev, nil).Comp; c.Slots[6] != jaina || len(c.Dropped) != 1 {
		t.Fatalf("back before anyone took the slot: %+v", c)
	}
	bob.mustJSON("PUT", path(ev, nil), slots(jaina), 200, &r)
	if len(r.Comp.Dropped) != 0 || r.Comp.Slots[0] != jaina {
		t.Fatalf("saving again settles it: %+v", r.Comp)
	}
	r = domain.RosterDTO{}
	bob.mustJSON("PUT", path(ev, nil), slots(), 200, &r)
	if r.Comp != nil {
		t.Fatalf("an empty comp is none: %+v", r.Comp)
	}

	dungeon := bob.createEvent(future(map[string]any{"runType": "dungeon-5"}))
	bob.mustJSON("PUT", path(dungeon, nil), slots(), 422, nil)

	// Every night of a series has its own, which follows the night.
	weekly := bob.createEvent(future(map[string]any{"runType": "raid-10", "rrule": "FREQ=WEEKLY"}))
	first := weekly.StartUTC
	next := first.Add(7 * 24 * time.Hour)
	id := carol.signUp(weekly, &next, "Jaina Stone", "going", 200).Signups[0].ID
	bob.mustJSON("PUT", path(weekly, nil), slots(id), 422, nil)
	bob.mustJSON("PUT", path(weekly, &next), slots(id), 200, nil)
	if carol.roster(weekly, &first).Comp != nil || carol.roster(weekly, &next).Comp == nil {
		t.Error("planning one night")
	}
	moved := next.Add(-time.Hour)
	bob.mustJSON("PATCH", "/api/events/"+weekly.ID+"?scope=all&occurrence="+url.QueryEscape(first.Format(time.RFC3339)),
		map[string]any{"start": first.Add(-time.Hour).Format("2006-01-02T15:04:05"), "end": first.Format("2006-01-02T15:04:05")}, 200, nil, "If-Match", ver(weekly.Version))
	if c := carol.roster(weekly, &moved).Comp; c == nil || c.Slots[0] != id {
		t.Errorf("after moving the series: %+v", c)
	}
	bob.mustJSON("DELETE", "/api/events/"+weekly.ID+"?scope=this&occurrence="+url.QueryEscape(moved.Format(time.RFC3339)), nil, 204, nil)
	var n int64
	if e.db.R.Model(&store.RunComp{}).Where("event_id = ?", weekly.ID).Count(&n); n != 0 {
		t.Errorf("%d comps left behind", n)
	}
}

func TestRaidCompOnDiscord(t *testing.T) {
	t.Parallel()
	e := newEnv(t, options{bot: true})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	alice.useBot(discordmock.ChannelRaids)
	ev := bob.createEvent(inDays(2, nil))
	id := bob.signUp(ev, nil, "Bob Boulder", "going", 200).Signups[0].ID
	link := "[Raid Comp](" + e.appURL + "/events/" + ev.ID + "/comp)"
	e.posts(t, "no comp, no link", func(m []discordmock.Message) bool { return says(0, "1/40")(m) && !says(0, "Raid Comp")(m) })
	set := func(slots ...string) {
		bob.mustJSON("PUT", "/api/events/"+ev.ID+"/comp", map[string]any{"slots": append([]string{}, slots...)}, 200, nil)
	}
	set(id)
	e.posts(t, "the post links to the comp", says(0, link))
	set()
	e.posts(t, "the link goes with the comp", func(m []discordmock.Message) bool { return len(m) == 1 && !says(0, "Raid Comp")(m) })
}
