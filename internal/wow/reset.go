package wow

import "time"

// LockoutLength is how long a raid lockout lasts in Forever.
const LockoutLength = 7 * 24 * time.Hour

// resets holds one known weekly raid reset per region, from
// https://worldofwarcraft.blizzard.com/en-us/news/24320506 . All raids of a
// region reset together. We assume resets stay put in UTC, so in places with
// daylight saving time they are an hour later on the clock in summer.
var resets = map[string]time.Time{
	"us": time.Date(2026, 12, 15, 15, 0, 0, 0, time.UTC), // Tuesday 07:00 PST
	"eu": time.Date(2026, 12, 16, 4, 0, 0, 0, time.UTC),  // Wednesday 05:00 CET
	"kr": time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC), // Thursday 08:00 KST
	"tw": time.Date(2026, 12, 16, 23, 0, 0, 0, time.UTC), // Thursday 07:00 CST
}

// DefaultRegion is used when none is configured.
const DefaultRegion = "us"

// ValidRegion reports whether the region is known.
func ValidRegion(region string) bool { _, ok := resets[region]; return ok }

// ResetAnchor returns one of the region's weekly raid resets; the others are
// whole weeks away from it.
func ResetAnchor(region string) time.Time {
	if t, ok := resets[region]; ok {
		return t
	}
	return resets[DefaultRegion]
}

// Lockout returns the raid lockout an instant falls in: [start, end).
func Lockout(region string, at time.Time) (start, end time.Time) {
	a := ResetAnchor(region)
	n := at.Sub(a) / LockoutLength
	start = a.Add(n * LockoutLength)
	if at.Before(start) { // division truncates toward zero
		start = start.Add(-LockoutLength)
	}
	return start, start.Add(LockoutLength)
}
