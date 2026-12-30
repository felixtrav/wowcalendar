package wow

import (
	"slices"
	"strings"
	"testing"
	"time"
)

// Every instance must be reachable from some run type and every run type
// must have somewhere to go, or the form would offer a dead end.
func TestCatalogIsConsistent(t *testing.T) {
	ids := map[string]bool{}
	used := map[string]bool{}
	for _, i := range Instances() {
		if ids[i.ID] {
			t.Errorf("duplicate instance id %s", i.ID)
		}
		ids[i.ID] = true
		if i.Name == "" || i.Short == "" || i.Zone == "" || i.MinLevel < 1 || i.MaxLevel > 60 || i.MinLevel > i.MaxLevel {
			t.Errorf("incomplete instance %+v", i)
		}
		fits := 0
		for _, rt := range RunTypes() {
			if i.Fits(rt) {
				fits++
				used[rt.ID] = true
			}
		}
		if fits != len(i.Sizes) {
			t.Errorf("%s: %d run types for sizes %v", i.ID, fits, i.Sizes)
		}
	}
	for _, rt := range RunTypes() {
		if !used[rt.ID] {
			t.Errorf("no instance for %s", rt.ID)
		}
	}
}

func TestRaidsHaveBosses(t *testing.T) {
	seen := map[string]bool{}
	for _, i := range Instances() {
		if (i.Kind == Raid) != (len(i.Bosses) > 0) {
			t.Errorf("%s (%s) has %d bosses", i.ID, i.Kind, len(i.Bosses))
		}
		for _, b := range i.Bosses {
			if b.ID == "" || b.Name == "" || seen[b.ID] {
				t.Errorf("%s: bad or duplicate boss %+v", i.ID, b)
			}
			seen[b.ID] = true
			if !i.HasBoss(b.ID) {
				t.Errorf("%s: HasBoss(%s) is false", i.ID, b.ID)
			}
		}
	}
	for id := range details {
		if _, ok := InstanceByID(id); !ok {
			t.Errorf("details for unknown instance %s", id)
		}
	}
}

func TestUpperBlackrockSpireIsForTen(t *testing.T) {
	i, _ := InstanceByID("upper-blackrock-spire")
	if !slices.Equal(i.Sizes, []int{10}) {
		t.Errorf("sizes %v", i.Sizes)
	}
}

func TestLockedBosses(t *testing.T) {
	i, _ := InstanceByID("barrow-deeps")
	var locked []string
	for _, b := range i.Bosses {
		if b.Key != "" {
			locked = append(locked, b.ID)
		}
	}
	if want := []string{"dellynar-songwood", "ravus-darlissa", "sonya-darkhallow", "umbrinoth"}; !slices.Equal(locked, want) {
		t.Errorf("locked bosses %v", locked)
	}
}

func TestLockout(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct{ region, at, start string }{
		{"us", "2026-12-15T15:00:00Z", "2026-12-15T15:00:00Z"},
		{"us", "2026-12-15T14:59:59Z", "2026-12-08T15:00:00Z"},
		{"us", "2026-12-08T15:00:00Z", "2026-12-08T15:00:00Z"},
		{"us", "2027-01-01T00:00:00Z", "2026-12-29T15:00:00Z"},
		{"eu", "2026-12-20T18:00:00Z", "2026-12-16T04:00:00Z"},
		{"tw", "2026-12-24T00:00:00Z", "2026-12-23T23:00:00Z"},
		{"", "2026-12-16T00:00:00Z", "2026-12-15T15:00:00Z"},
	} {
		start, end := Lockout(c.region, at(c.at))
		if !start.Equal(at(c.start)) || end.Sub(start) != LockoutLength {
			t.Errorf("%s %s: got %s to %s", c.region, c.at, start, end)
		}
	}
}

func TestRanged(t *testing.T) {
	for _, id := range rangedSpecs {
		if !slices.ContainsFunc(Classes, func(c string) bool { role, ok := SpecRole(c, id); return ok && role == "dps" }) {
			t.Errorf("%s isn't a DPS spec", id)
		}
	}
	for _, c := range []struct {
		class, spec string
		want        bool
	}{{"shaman", "elemental", true}, {"shaman", "enhancement", false}, {"druid", "feral-dps", false}, {"druid", "balance", true},
		{"paladin", "retribution", false}, {"mage", "", true}, {"hunter", "survival", false}, {"hunter", "", true}, {"rogue", "", false}} {
		if Ranged(c.class, c.spec) != c.want {
			t.Errorf("%s %s: want ranged %v", c.spec, c.class, c.want)
		}
	}
}

func TestCanPlay(t *testing.T) {
	for class, want := range map[string]string{
		"druid": "tank healer dps", "hunter": "dps", "mage": "dps", "paladin": "tank healer dps", "priest": "healer dps",
		"rogue": "dps", "shaman": "healer dps", "warlock": "dps", "warrior": "tank dps",
	} {
		var got []string
		for _, r := range Roles {
			if CanPlay(class, r) {
				got = append(got, r)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%s: %v, want %s", class, got, want)
		}
	}
	if len(classSpecs) != len(Classes) {
		t.Error("a class has no specs")
	}
	for class, specs := range classSpecs {
		for _, s := range specs {
			if role, ok := SpecRole(class, s.ID); !ok || role != s.Role || !slices.Contains(Roles, role) {
				t.Errorf("%s %s: %q", class, s.ID, role)
			}
		}
	}
	if _, ok := SpecRole("priest", "arms"); ok {
		t.Error("a priest with a warrior's spec")
	}
	if CanPlay("monk", "dps") {
		t.Error("unknown class")
	}
}
