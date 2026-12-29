package api_test

import (
	"testing"

	"github.com/felixtrav/wow-calendar/internal/domain"
)

func TestGuildDays(t *testing.T) {
	e := newEnv(t, options{})
	alice, bob := e.login(t, "alice"), e.login(t, "bob")
	anon := &client{t: t, e: e, http: e.newBrowser()}
	list := func() []domain.GuildDayDTO {
		t.Helper()
		var out struct {
			GuildDays []domain.GuildDayDTO `json:"guildDays"`
		}
		anon.mustJSON("GET", "/api/public/guild-days", nil, 200, &out)
		return out.GuildDays
	}
	body := func(over map[string]any) map[string]any {
		b := map[string]any{"title": " No raids ", "note": "Happy holidays", "start": "2026-12-24", "end": "2027-01-01", "yearly": true}
		for k, v := range over {
			b[k] = v
		}
		return b
	}
	var day domain.GuildDayDTO
	alice.mustJSON("POST", "/api/guild-days", body(nil), 201, &day)
	want := domain.GuildDayDTO{ID: day.ID, Title: "No raids", Note: "Happy holidays", Start: "2026-12-24", End: "2027-01-01", Yearly: true}
	if got := list(); len(got) != 1 || got[0] != want {
		t.Fatalf("visitors see %+v", got)
	}

	// Raid leaders can't touch them.
	path := "/api/guild-days/" + day.ID
	for _, r := range [][2]string{{"POST", "/api/guild-days"}, {"PUT", path}, {"DELETE", path}} {
		if st := bob.status(r[0], r[1], body(nil)); st != 403 {
			t.Errorf("bob %s: %d", r[0], st)
		}
	}
	for name, over := range map[string]map[string]any{
		"blank":     {"title": "  "},
		"backwards": {"end": "2026-12-23"},
		"too long":  {"end": "2027-02-22"},
		"no date":   {"start": "2026-02-30"},
		"far away":  {"start": "1999-01-01", "end": "1999-01-01"},
	} {
		if st := alice.status("POST", "/api/guild-days", body(over)); st != 422 {
			t.Errorf("%s: %d", name, st)
		}
	}
	alice.mustJSON("PUT", path, body(map[string]any{"title": "Break", "end": "2026-12-24", "yearly": false, "note": ""}), 200, &day)
	if day.Title != "Break" || day.Yearly || day.Note != "" || day.End != "2026-12-24" {
		t.Fatalf("updated: %+v", day)
	}
	if st := alice.status("DELETE", path, nil); st != 204 {
		t.Fatalf("delete: %d", st)
	}
	if st := alice.status("DELETE", path, nil); st != 404 {
		t.Fatalf("delete again: %d", st)
	}
	if got := list(); len(got) != 0 {
		t.Fatalf("still there: %+v", got)
	}
	var info domain.PublicInfo
	anon.mustJSON("GET", "/api/public/info", nil, 200, &info)
	if len(info.WorldEvents) == 0 {
		t.Error("no in-game events for visitors")
	}
}
