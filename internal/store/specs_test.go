package store_test

import (
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/store/storetest"
	"github.com/felixtrav/wow-calendar/internal/wow"
	"github.com/felixtrav/wow-calendar/migrations"
)

// The data half of 0108 fills in specs only where class and role leave one.
func TestSpecsFollowFromRoles(t *testing.T) {
	db := storetest.Open(t)
	now := time.Now().UTC().Truncate(time.Second)
	u := store.User{ID: store.NewID(), DiscordID: "1", Role: "viewer", RoleSource: "manual", GroupsJSON: "[]", CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	e := store.Event{ID: store.NewID(), OwnerID: u.ID, Title: "e", RunType: "raid-20", StartAt: now, EndAt: now.Add(time.Hour),
		TimeZone: "UTC", ExdatesJSON: "[]", Status: "confirmed", Version: 1, CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&e).Error; err != nil {
		t.Fatal(err)
	}
	night := 0
	for _, class := range wow.Classes {
		for _, role := range wow.Roles {
			if !wow.CanPlay(class, role) {
				continue
			}
			night++
			name := class + " " + role
			c := store.Character{ID: store.NewID(), UserID: u.ID, Name: name, Class: class, Role: role, Source: store.CharacterManual, CreatedAt: now, UpdatedAt: now}
			s := store.Signup{ID: store.NewID(), EventID: e.ID, OccurrenceAt: now.AddDate(0, 0, night), UserID: u.ID, CharacterName: name, Class: class, Role: role,
				Status: "going", QueuedAt: now, CreatedAt: now, UpdatedAt: now}
			for _, row := range []any{&c, &s} {
				if err := db.W.Create(row).Error; err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	sql, err := fs.ReadFile(migrations.FS, db.Dialect+"/0108_specs.up.sql")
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
	want := map[string]string{"druid tank": "feral-tank", "druid healer": "restoration", "paladin tank": "protection", "paladin healer": "holy",
		"shaman healer": "restoration", "warrior tank": "protection"}
	var chars []store.Character
	var signups []store.Signup
	if err := db.W.Find(&chars).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.W.Find(&signups).Error; err != nil {
		t.Fatal(err)
	}
	for _, c := range chars {
		if c.Spec != want[c.Name] {
			t.Errorf("character %s: %q", c.Name, c.Spec)
		}
	}
	// Whoever signed up as DPS meant it.
	want["paladin dps"], want["priest dps"] = "retribution", "shadow"
	for _, s := range signups {
		if s.Spec != want[s.CharacterName] {
			t.Errorf("sign-up %s: %q", s.CharacterName, s.Spec)
		}
		if role, ok := wow.SpecRole(s.Class, s.Spec); s.Spec != "" && (!ok || role != s.Role) {
			t.Errorf("%s: %s plays %q", s.CharacterName, s.Spec, role)
		}
	}
}

func TestOneEnhancement(t *testing.T) {
	db := storetest.Open(t)
	now := time.Now().UTC().Truncate(time.Second)
	u := store.User{ID: store.NewID(), DiscordID: "1", Role: "viewer", RoleSource: "manual", GroupsJSON: "[]", CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	// Name to spec, off spec and role, before and after.
	cases := map[string][2][3]string{
		"a": {{"enhancement-tank", "enhancement-dps", "tank"}, {"enhancement", "", "dps"}},
		"b": {{"enhancement-dps", "restoration", "dps"}, {"enhancement", "restoration", "dps"}},
		"c": {{"restoration", "enhancement-tank", "healer"}, {"restoration", "enhancement", "healer"}},
	}
	for name, c := range cases {
		row := store.Character{ID: store.NewID(), UserID: u.ID, Name: name, Class: "shaman", Spec: c[0][0], OffSpec: c[0][1], Role: c[0][2],
			Source: store.CharacterManual, CreatedAt: now, UpdatedAt: now}
		if err := db.W.Create(&row).Error; err != nil {
			t.Fatal(err)
		}
	}
	sql, err := fs.ReadFile(migrations.FS, db.Dialect+"/0114_one_enhancement.up.sql")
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
	var chars []store.Character
	if err := db.W.Find(&chars).Error; err != nil {
		t.Fatal(err)
	}
	for _, c := range chars {
		if got := [3]string{c.Spec, c.OffSpec, c.Role}; got != cases[c.Name][1] {
			t.Errorf("%s: %v", c.Name, got)
		}
	}
}
