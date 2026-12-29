package store_test

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/store/storetest"
	"github.com/felixtrav/wow-calendar/migrations"
)

// Upper Blackrock Spire used to allow 5-player runs. The data half of 0102
// turns them into 10-player runs without touching nights that go elsewhere.
func TestUpperBlackrockSpireRunsBecomeTenPlayer(t *testing.T) {
	db := storetest.Open(t)
	now := time.Now().UTC().Truncate(time.Second)
	u := store.User{ID: store.NewID(), DiscordID: "1", Role: "admin", RoleSource: "manual", GroupsJSON: "[]", CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	const ubrs = "upper-blackrock-spire"
	event := func(instance string) string {
		e := store.Event{ID: store.NewID(), OwnerID: u.ID, Title: "e", RunType: "dungeon-5", InstanceID: instance, StartAt: now, EndAt: now.Add(time.Hour),
			TimeZone: "UTC", RRule: "FREQ=DAILY", ExdatesJSON: "[]", Status: "confirmed", Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := db.W.Create(&e).Error; err != nil {
			t.Fatal(err)
		}
		return e.ID
	}
	day := 0
	night := func(event string, runType, instance *string) string {
		day++
		o := store.EventOverride{ID: store.NewID(), EventID: event, RecurrenceID: now.AddDate(0, 0, day), RunType: runType, InstanceID: instance, CreatedAt: now, UpdatedAt: now}
		if err := db.W.Create(&o).Error; err != nil {
			t.Fatal(err)
		}
		return o.ID
	}
	p := func(s string) *string { return &s }
	spire, scholo := event(ubrs), event("scholomance")
	elsewhere, small, untouched := night(spire, nil, p("scholomance")), night(spire, p("dungeon-5"), nil), night(spire, nil, nil)
	toSpire, other := night(scholo, nil, p(ubrs)), night(scholo, p("dungeon-5"), nil)

	sql, err := fs.ReadFile(migrations.FS, db.Dialect+"/0102_loot_guild_runs.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	for _, stmt := range strings.Split(string(sql), ";") {
		if i := strings.Index(stmt, "UPDATE"); i >= 0 {
			if err := db.W.Exec(stmt[i:]).Error; err != nil {
				t.Fatal(err)
			}
		}
	}

	for id, want := range map[string]string{spire: "dungeon-10", scholo: "dungeon-5"} {
		var e store.Event
		if err := db.W.Take(&e, "id = ?", id).Error; err != nil || e.RunType != want {
			t.Errorf("%s: %s, want %s (%v)", e.InstanceID, e.RunType, want, err)
		}
	}
	for id, want := range map[string]string{elsewhere: "dungeon-5", small: "dungeon-10", untouched: "", toSpire: "dungeon-10", other: "dungeon-5"} {
		var o store.EventOverride
		if err := db.W.Take(&o, "id = ?", id).Error; err != nil {
			t.Fatal(err)
		}
		if got := o.RunType; (got == nil && want != "") || (got != nil && *got != want) {
			t.Errorf("night %d: %v, want %q", o.RecurrenceID.Sub(now)/(24*time.Hour), got, want)
		}
	}
}
