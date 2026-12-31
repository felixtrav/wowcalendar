package store_test

import (
	"io/fs"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/store/storetest"
	"github.com/felixtrav/wow-calendar/migrations"
)

// 0117 leaves each raid the oldest of the weekly runs that go on at the same time.
func TestOneGuildRun(t *testing.T) {
	db := storetest.Open(t)
	now := time.Now().UTC().Truncate(time.Second)
	u := store.User{ID: store.NewID(), DiscordID: "1", Role: "viewer", RoleSource: "manual", GroupsJSON: "[]", CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	later := now.AddDate(0, 1, 0)
	cases := []struct {
		title, raid string
		start       time.Time
		end         *time.Time
		deleted     *time.Time
		guild, want bool
	}{
		{"ended", "hyjal-summit", now.AddDate(0, -2, 0), &now, nil, true, true},
		{"trashed", "hyjal-summit", now, nil, &now, true, true},
		{"oldest", "hyjal-summit", now, nil, nil, true, true},
		{"second", "hyjal-summit", later, nil, nil, true, false},
		{"third", "hyjal-summit", now, &later, nil, true, false},
		{"other raid", "barrow-deeps", now, nil, nil, true, true},
		{"ad hoc", "hyjal-summit", now, nil, nil, false, false},
	}
	for _, c := range cases {
		e := store.Event{ID: store.NewID(), OwnerID: u.ID, Title: c.title, RunType: "raid-20", InstanceID: c.raid, StartAt: c.start, EndAt: c.start.Add(time.Hour),
			RRule: "FREQ=WEEKLY", SeriesEndAt: c.end, DeletedAt: c.deleted, GuildRun: c.guild,
			TimeZone: "UTC", ExdatesJSON: "[]", Status: "confirmed", Version: 1, CreatedAt: now, UpdatedAt: now}
		if err := db.W.Create(&e).Error; err != nil {
			t.Fatal(err)
		}
	}
	sql, err := fs.ReadFile(migrations.FS, db.Dialect+"/0117_one_guild_run.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	if err := db.W.Exec(string(sql)).Error; err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		var e store.Event
		if err := db.W.Where("title = ?", c.title).Take(&e).Error; err != nil {
			t.Fatal(err)
		}
		if e.GuildRun != c.want {
			t.Errorf("%s: %v", c.title, e.GuildRun)
		}
	}
}
