package wow

import "slices"

// WorldEvent is an in-game event such as a holiday. Start and End are realm
// dates (YYYY-MM-DD). End is the last full day: most events close early the
// next morning.
type WorldEvent struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Note  string `json:"note"`
	Start string `json:"start"`
	End   string `json:"end"`
	// Weekly events come back every seven days, with no end date.
	Weekly bool `json:"weekly"`
}

const (
	faireElwynn  = "In Elwynn Forest, south of Goldshire."
	faireMulgore = "In Mulgore, at the foot of Thunder Bluff."
	winterVeil   = "Greatfather Winter visits Ironforge and Orgrimmar. Presents can be opened from December 25."
)

// worldEvents comes from the game's own calendar data (build 1.60.1), checked
// in December 2026 against several guides. Only Winter Veil 2026 has been
// announced, so Blizzard may still move the others. Children's Week is not in
// that data. The weekly battleground bonus is left out: it
// would fill every week. Dated events end with 2027, so add the next year's dates once they are known.
var worldEvents = []WorldEvent{
	{"fishing-extravaganza", "Fishing Extravaganza", "Stranglethorn Vale, 2–4 PM server time. Catch 40 Speckled Tastyfish and be the first to bring them to Booty Bay.", "2026-11-08", "2026-11-08", true},
	{"darkmoon-faire-2026-11", "Darkmoon Faire", faireElwynn, "2026-11-09", "2026-11-15", false},
	{"darkmoon-faire-2026-12", "Darkmoon Faire", faireMulgore, "2026-12-07", "2026-12-13", false},
	{"winter-veil-2026", "Feast of Winter Veil", winterVeil, "2026-12-15", "2027-01-01", false},
	{"darkmoon-faire-2027-01", "Darkmoon Faire", faireElwynn, "2027-01-04", "2027-01-10", false},
	{"lunar-festival-2027", "Lunar Festival", "Visit the elders for coins, and celebrate in Moonglade.", "2027-02-02", "2027-02-15", false},
	{"darkmoon-faire-2027-02", "Darkmoon Faire", faireMulgore, "2027-02-08", "2027-02-14", false},
	{"love-is-in-the-air-2027", "Love is in the Air", "Find out why the cities are suddenly infatuated.", "2027-02-11", "2027-02-15", false},
	{"darkmoon-faire-2027-03", "Darkmoon Faire", faireElwynn, "2027-03-08", "2027-03-14", false},
	{"noblegarden-2027", "Noblegarden", "An egg hunt in the starting towns.", "2027-03-29", "2027-03-29", false},
	{"darkmoon-faire-2027-04", "Darkmoon Faire", faireMulgore, "2027-04-05", "2027-04-11", false},
	{"darkmoon-faire-2027-05", "Darkmoon Faire", faireElwynn, "2027-05-03", "2027-05-09", false},
	{"darkmoon-faire-2027-06", "Darkmoon Faire", faireMulgore, "2027-06-07", "2027-06-13", false},
	{"midsummer-2027", "Midsummer Fire Festival", "Bonfires burn across Azeroth.", "2027-06-21", "2027-07-04", false},
	{"fireworks-2027", "Fireworks Spectacular", "Fireworks over the capital cities.", "2027-07-04", "2027-07-04", false},
	{"darkmoon-faire-2027-07", "Darkmoon Faire", faireElwynn, "2027-07-05", "2027-07-11", false},
	{"darkmoon-faire-2027-08", "Darkmoon Faire", faireMulgore, "2027-08-09", "2027-08-15", false},
	{"darkmoon-faire-2027-09", "Darkmoon Faire", faireElwynn, "2027-09-06", "2027-09-12", false},
	{"harvest-festival-2027", "Harvest Festival", "Honor the fallen heroes of the Alliance and the Horde.", "2027-09-11", "2027-09-17", false},
	{"darkmoon-faire-2027-10", "Darkmoon Faire", faireMulgore, "2027-10-04", "2027-10-10", false},
	{"hallows-end-2027", "Hallow's End", "Trick or treat at the inns.", "2027-10-18", "2027-11-01", false},
	{"darkmoon-faire-2027-11", "Darkmoon Faire", faireElwynn, "2027-11-08", "2027-11-14", false},
	{"darkmoon-faire-2027-12", "Darkmoon Faire", faireMulgore, "2027-12-06", "2027-12-12", false},
	{"winter-veil-2027", "Feast of Winter Veil", winterVeil, "2027-12-15", "2028-01-01", false},
}

// WorldEvents lists the known in-game events by start date.
func WorldEvents() []WorldEvent { return slices.Clone(worldEvents) }
