package wow

import (
	"strings"
	"testing"
	"time"
)

func TestWorldEvents(t *testing.T) {
	seen := map[string]bool{}
	prev := ""
	for _, e := range WorldEvents() {
		start, err1 := time.Parse(time.DateOnly, e.Start)
		end, err2 := time.Parse(time.DateOnly, e.End)
		if err1 != nil || err2 != nil || end.Before(start) || end.Sub(start) > 31*24*time.Hour {
			t.Errorf("%s: bad dates %s – %s", e.ID, e.Start, e.End)
		}
		if seen[e.ID] || e.ID == "" || e.Name == "" || e.Start < prev {
			t.Errorf("%s: duplicate, unnamed or out of order", e.ID)
		}
		seen[e.ID], prev = true, e.Start
		if e.Weekly && (e.ID != "fishing-extravaganza" || start.Weekday() != time.Sunday || e.Start != e.End) {
			t.Errorf("%s: the only weekly event is the fishing contest, on Sundays", e.ID)
		}
		if !strings.HasPrefix(e.ID, "darkmoon-faire") {
			continue
		}
		// The faire runs Monday to Sunday: Elwynn in odd months, Mulgore in even ones.
		want := faireMulgore
		if start.Month()%2 == 1 {
			want = faireElwynn
		}
		if start.Weekday() != time.Monday || end.Weekday() != time.Sunday || e.Note != want {
			t.Errorf("%s: unexpected week or place", e.ID)
		}
	}
}
