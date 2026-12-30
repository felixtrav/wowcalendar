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

// The data half of 0107 gives characters whose class can't play their usual
// role the one every class can, and leaves the others alone.
func TestCharactersKeepOnlyRolesTheyCanPlay(t *testing.T) {
	db := storetest.Open(t)
	now := time.Now().UTC().Truncate(time.Second)
	u := store.User{ID: store.NewID(), DiscordID: "1", Role: "viewer", RoleSource: "manual", GroupsJSON: "[]", CreatedAt: now, UpdatedAt: now}
	if err := db.W.Create(&u).Error; err != nil {
		t.Fatal(err)
	}
	for _, class := range wow.Classes {
		for _, role := range wow.Roles {
			c := store.Character{ID: store.NewID(), UserID: u.ID, Name: class + " " + role, Class: class, Role: role, Source: store.CharacterManual, CreatedAt: now, UpdatedAt: now}
			if err := db.W.Create(&c).Error; err != nil {
				t.Fatal(err)
			}
		}
	}
	sql, err := fs.ReadFile(migrations.FS, db.Dialect+"/0107_character_access.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	i := strings.Index(string(sql), "UPDATE")
	if err := db.W.Exec(strings.TrimSuffix(strings.TrimSpace(string(sql[i:])), ";")).Error; err != nil {
		t.Fatal(err)
	}
	var list []store.Character
	if err := db.W.Find(&list).Error; err != nil {
		t.Fatal(err)
	}
	for _, c := range list {
		want := strings.Fields(c.Name)[1]
		// Shamans could still be tanks at the time.
		if !wow.CanPlay(c.Class, want) && c.Name != "shaman tank" {
			want = "dps"
		}
		if c.Role != want {
			t.Errorf("%s: %s, want %s", c.Name, c.Role, want)
		}
	}
}
