package api_test

import (
	"testing"
	"time"

	"github.com/felixtrav/wow-calendar/internal/domain"
)

func TestRegionRulesetFaction(t *testing.T) {
	e := newEnv(t, options{})
	alice, carol := e.login(t, "alice"), e.login(t, "carol")
	anon := &client{t: t, e: e, http: e.newBrowser()}
	info := func() (i domain.PublicInfo) {
		t.Helper()
		anon.mustJSON("GET", "/api/public/info", nil, 200, &i)
		return i
	}
	lockout := func() (l domain.Lockouts) {
		t.Helper()
		carol.mustJSON("GET", "/api/lockouts?at=2026-12-29T12:00:00Z", nil, 200, &l)
		return l
	}
	if i := info(); i.Instance.Region != "us" || i.Instance.Ruleset != "" || i.Instance.Faction != "" {
		t.Fatalf("defaults: %+v", i.Instance)
	}
	if l := lockout(); l.End.Weekday() != time.Tuesday {
		t.Fatalf("US raids reset on %s", l.End.Weekday())
	}

	var st domain.Settings
	alice.mustJSON("GET", "/api/settings", nil, 200, &st)
	for name, change := range map[string]func(*domain.Settings){
		"region":  func(s *domain.Settings) { s.Region = "cn" },
		"none":    func(s *domain.Settings) { s.Region = "" },
		"ruleset": func(s *domain.Settings) { s.Ruleset = "seasonal" },
		"faction": func(s *domain.Settings) { s.Faction = "scourge" },
	} {
		bad := st
		change(&bad)
		if code := alice.status("PUT", "/api/settings", bad); code != 422 {
			t.Errorf("%s: %d", name, code)
		}
	}
	st.Region, st.Ruleset, st.Faction = "eu", "rp-pvp", "horde"
	alice.mustJSON("PUT", "/api/settings", st, 200, nil)

	i := info()
	if i.Instance.Region != "eu" || i.Instance.Ruleset != "rp-pvp" || i.Instance.Faction != "horde" || i.RaidReset.Region != "eu" {
		t.Fatalf("saved: %+v %+v", i.Instance, i.RaidReset)
	}
	// Resets and imports follow the region.
	if l := lockout(); l.End.Weekday() != time.Wednesday {
		t.Fatalf("EU raids reset on %s", l.End.Weekday())
	}
	if to := carol.importCharacters(); to != "/characters?import=3" {
		t.Fatal(to)
	}
	if ns := e.bnet.Namespace(); ns != "profile-forever-eu" {
		t.Fatalf("imported from %s", ns)
	}
}
