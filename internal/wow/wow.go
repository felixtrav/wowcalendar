// Package wow is the static World of Warcraft: Forever catalog: the kinds of
// run the calendar can hold, the dungeons and raids they go to, and the
// classes and roles people sign up with.
//
// It is code rather than data on purpose. IDs are stored with events and
// sign-ups and will be used by the Discord bot, so never rename one; add new
// instances as patches release them.
package wow

import (
	"slices"
	"strings"
)

// Run type IDs.
const (
	Dungeon5  = "dungeon-5"
	Dungeon10 = "dungeon-10"
	Raid10    = "raid-10"
	Raid20    = "raid-20"
	Raid40    = "raid-40"
)

// Kinds of instance.
const (
	Dungeon = "dungeon"
	Raid    = "raid"
)

// RunType is one of the fixed kinds of run.
type RunType struct {
	ID              string `json:"id" enum:"dungeon-5,dungeon-10,raid-10,raid-20,raid-40"`
	Name            string `json:"name"`
	Kind            string `json:"kind" enum:"dungeon,raid"`
	Size            int    `json:"size"`
	DurationMinutes int    `json:"durationMinutes" doc:"Suggested length of a new run"`
}

// Instance is a dungeon or raid.
type Instance struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Short    string `json:"short"`
	Kind     string `json:"kind" enum:"dungeon,raid"`
	Zone     string `json:"zone"`
	Sizes    []int  `json:"sizes"`
	MinLevel int    `json:"minLevel"`
	MaxLevel int    `json:"maxLevel"`
	// New marks instances introduced by Forever rather than carried over.
	New bool `json:"new"`
	// The rest is filled in from details.
	Attunement string `json:"attunement" doc:"What it takes to get in; empty when nothing special"`
	// AccessItem is what members can say a character has. Not everyone needs
	// it everywhere: Attunement and Boss.Key tell.
	AccessItem string     `json:"accessItem" doc:"Item or key for this place that members can mark on their characters; empty when there is none"`
	Bosses     []Boss     `json:"bosses" doc:"Raid bosses in the usual order; empty for dungeons"`
	Entrances  []Entrance `json:"entrances" doc:"Ways in to choose from; empty when there is only one"`
}

// Entrance is one of several ways into an instance.
type Entrance struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Boss is a raid boss. Defeating one saves a character to that raid until the
// weekly reset.
type Boss struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Optional marks a secret boss that isn't needed to clear the raid.
	Optional bool `json:"optional"`
	// Key names what one person in the raid needs to reach the boss.
	Key string `json:"key" doc:"Key item one person in the raid needs to reach this boss; empty when it is open to all"`
}

type detail struct {
	attunement string
	accessItem string
	bosses     []Boss
	entrances  []Entrance
}

const brooch = "Brooch of the Wardens"

// The Barrow Deeps door: https://wow.gg/guides/wow-forever-barrow-deeps-final-bosses
// and https://www.warcrafttavern.com/forever/guides/barrow-deeps/ (December
// 2026). Umbrinoth's passage opens from Sonya Darkhallow's room behind it.
//
// Boss lists follow the raid pages of https://warcraft.wiki.gg, attunements
// its Forever page (December 2026).
var details = map[string]detail{
	"barrow-deeps": {accessItem: brooch, entrances: []Entrance{
		{"mount-hyjal", "Mount Hyjal"},
		{"winterspring", "Winterspring"},
		{"blackmaw-hold", "Blackmaw Hold"},
	}, bosses: []Boss{
		{"chillhowl", "Chillhowl", false, ""},
		{"khalith", "Khalith the Dreadspinner", false, ""},
		{"amethrax", "Amethrax", false, ""},
		{"elder-tangleclaw", "Elder Tangleclaw", false, ""},
		{"well-of-sorrow", "Well of Sorrow", false, ""},
		{"dellynar-songwood", "Del'lynar Songwood", false, brooch},
		{"ravus-darlissa", "Ravus and Darlissa", false, brooch},
		{"sonya-darkhallow", "Sonya Darkhallow", false, brooch},
		{"umbrinoth", "Umbrinoth", true, brooch},
	}},
	"hyjal-summit": {bosses: []Boss{
		{"bandalar", "Bandalar, Summit Guardian", false, ""},
		{"ancient-of-decay", "Ancient of Decay", false, ""},
		{"time-lost-battalion", "Time-Lost Battalion", false, ""},
		{"sylvestris-dusksong", "Sylvestris Dusksong", false, ""},
		{"old-gloomlurker", "Old Gloomlurker", false, ""},
		{"gharalis", "Gharalis the Abyssal", false, ""},
		{"kathris", "Kathris the Haunted", false, ""},
		{"anara-chillwind", "Anara Chillwind", false, ""},
		{"elder-minderel", "Elder Minderel", false, ""},
		{"tracker-stillwind", "Tracker Stillwind", false, ""},
		{"council-of-thorns", "Council of Thorns", false, ""},
		{"nythus", "Nythus the Dreambound", false, ""},
		{"the-wild-king", "The Wild King", false, ""},
	}},
	"onyxias-lair": {
		attunement: "Drakefire Amulet required to enter",
		accessItem: "Drakefire Amulet",
		bosses:     []Boss{{"onyxia", "Onyxia", false, ""}},
	},
	"upper-blackrock-spire": {attunement: "One player needs the Seal of Ascension", accessItem: "Seal of Ascension"},
}

func init() {
	for i := range instances {
		d := details[instances[i].ID]
		instances[i].Attunement, instances[i].AccessItem = d.attunement, d.accessItem
		// Never nil, so that clients always get a list.
		instances[i].Bosses = append([]Boss{}, d.bosses...)
		instances[i].Entrances = append([]Entrance{}, d.entrances...)
	}
}

var runTypes = []RunType{
	{Dungeon5, "Dungeon (5)", Dungeon, 5, 120},
	{Dungeon10, "Dungeon (10)", Dungeon, 10, 150},
	{Raid10, "Raid (10)", Raid, 10, 180},
	{Raid20, "Raid (20)", Raid, 20, 180},
	{Raid40, "Raid (40)", Raid, 40, 180},
}

var (
	five     = []int{5}
	ten      = []int{10}
	raid20   = []int{20}
	fortyMan = []int{40}
)

// Level ranges are those of the in-game Looking for Group tool, as listed on
// https://warcraft.wiki.gg/wiki/World_of_Warcraft:_Forever (December 2026).
var instances = []Instance{
	{"barrow-deeps", "Barrow Deeps", "BD", Raid, "Mount Hyjal", ten, 60, 60, true, "", "", nil, nil},
	{"hyjal-summit", "Hyjal Summit", "HS", Raid, "Mount Hyjal", raid20, 60, 60, true, "", "", nil, nil},
	{"onyxias-lair", "Onyxia's Lair", "Ony", Raid, "Dustwallow Marsh", fortyMan, 60, 60, false, "", "", nil, nil},

	{"hall-of-thanes", "Hall of Thanes", "HoT", Dungeon, "Ironforge", five, 13, 20, true, "", "", nil, nil},
	{"ragefire-chasm", "Ragefire Chasm", "RFC", Dungeon, "Orgrimmar", five, 13, 19, false, "", "", nil, nil},
	{"ruins-of-lordaeron", "Ruins of Lordaeron", "RoL", Dungeon, "Undercity", five, 15, 22, true, "", "", nil, nil},
	{"wailing-caverns", "Wailing Caverns", "WC", Dungeon, "The Barrens", five, 15, 24, false, "", "", nil, nil},
	{"deadmines", "The Deadmines", "DM", Dungeon, "Westfall", five, 17, 26, false, "", "", nil, nil},
	{"shadowfang-keep", "Shadowfang Keep", "SFK", Dungeon, "Silverpine Forest", five, 20, 30, false, "", "", nil, nil},
	{"stockades", "Stormwind Stockades", "Stocks", Dungeon, "Stormwind City", five, 24, 32, false, "", "", nil, nil},
	{"blackfathom-deeps", "Blackfathom Deeps", "BFD", Dungeon, "Ashenvale", five, 24, 32, false, "", "", nil, nil},
	{"excavation-site-wetlands", "Excavation Site: Wetlands", "ESW", Dungeon, "Wetlands", five, 26, 33, true, "", "", nil, nil},
	{"city-of-dalaran", "City of Dalaran", "Dal", Dungeon, "Alterac Mountains", five, 28, 35, true, "", "", nil, nil},
	{"razorfen-kraul", "Razorfen Kraul", "RFK", Dungeon, "The Barrens", five, 29, 38, false, "", "", nil, nil},
	{"gnomeregan", "Gnomeregan", "Gnomer", Dungeon, "Dun Morogh", five, 29, 38, false, "", "", nil, nil},
	{"scarlet-graveyard", "Scarlet Monastery: Graveyard", "SM GY", Dungeon, "Tirisfal Glades", five, 30, 38, false, "", "", nil, nil},
	{"scarlet-library", "Scarlet Monastery: Library", "SM Lib", Dungeon, "Tirisfal Glades", five, 33, 41, false, "", "", nil, nil},
	{"drowned-city", "The Drowned City", "DC", Dungeon, "Stranglethorn Vale", five, 35, 42, true, "", "", nil, nil},
	{"scarlet-armory", "Scarlet Monastery: Armory", "SM Arm", Dungeon, "Tirisfal Glades", five, 36, 44, false, "", "", nil, nil},
	{"razorfen-downs", "Razorfen Downs", "RFD", Dungeon, "The Barrens", five, 37, 46, false, "", "", nil, nil},
	{"scarlet-cathedral", "Scarlet Monastery: Cathedral", "SM Cath", Dungeon, "Tirisfal Glades", five, 38, 46, false, "", "", nil, nil},
	{"kroldok-stronghold", "Krol'dok Stronghold", "KS", Dungeon, "Riverglades", five, 40, 47, true, "", "", nil, nil},
	{"uldaman", "Uldaman", "Uld", Dungeon, "Badlands", five, 41, 51, false, "", "", nil, nil},
	{"zulfarrak", "Zul'Farrak", "ZF", Dungeon, "Tanaris", five, 44, 54, false, "", "", nil, nil},
	{"maraudon", "Maraudon", "Mara", Dungeon, "Desolace", five, 46, 55, false, "", "", nil, nil},
	{"alcaz-prison", "Alcaz Prison", "AP", Dungeon, "Dustwallow Marsh", five, 48, 55, true, "", "", nil, nil},
	{"sunken-temple", "Sunken Temple", "ST", Dungeon, "Swamp of Sorrows", five, 50, 60, false, "", "", nil, nil},
	{"blackrock-depths", "Blackrock Depths", "BRD", Dungeon, "Blackrock Mountain", five, 52, 60, false, "", "", nil, nil},
	{"dire-maul-east", "Dire Maul East: Warpwood Quarter", "DM East", Dungeon, "Feralas", five, 54, 60, false, "", "", nil, nil},
	{"lower-blackrock-spire", "Lower Blackrock Spire", "LBRS", Dungeon, "Blackrock Mountain", five, 55, 60, false, "", "", nil, nil},
	{"blackmaw-hold", "Blackmaw Hold", "BMH", Dungeon, "Azshara", five, 55, 60, true, "", "", nil, nil},
	{"dire-maul-west", "Dire Maul West: Capital Gardens", "DM West", Dungeon, "Feralas", five, 56, 60, false, "", "", nil, nil},
	{"dire-maul-north", "Dire Maul North: Gordok Commons", "DM North", Dungeon, "Feralas", five, 56, 60, false, "", "", nil, nil},
	{"shapers-terrace", "Shaper's Terrace", "ShT", Dungeon, "Un'Goro Crater", five, 58, 60, true, "", "", nil, nil},
	{"stratholme-main-gate", "Stratholme: Main Gate", "Strat Live", Dungeon, "Eastern Plaguelands", five, 58, 60, false, "", "", nil, nil},
	{"stratholme-service-gate", "Stratholme: Service Gate", "Strat Dead", Dungeon, "Eastern Plaguelands", five, 58, 60, false, "", "", nil, nil},
	{"scholomance", "Scholomance", "Scholo", Dungeon, "Western Plaguelands", five, 58, 60, false, "", "", nil, nil},
	{"upper-blackrock-spire", "Upper Blackrock Spire", "UBRS", Dungeon, "Blackrock Mountain", ten, 59, 60, false, "", "", nil, nil},
}

// LootSystem is a way to hand out loot.
type LootSystem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Hint string `json:"hint"`
}

var lootSystems = []LootSystem{
	{"ms-os", "MS > OS", "Roll for loot; main spec beats off spec."},
	{"soft-reserve", "Soft reserve", "Reserve items beforehand; whoever reserved an item rolls for it first."},
	{"dkp", "DKP", "Spend points earned by raiding."},
	{"epgp", "EPGP", "Priority is effort points divided by gear points."},
	{"loot-council", "Loot council", "Officers decide who gets what."},
	{"group-loot", "Need before greed", "Roll in the game's own loot window."},
}

// LootSystems lists the loot systems in display order.
func LootSystems() []LootSystem { return slices.Clone(lootSystems) }

// LootSystemName is a loot system's name, empty for an unknown ID.
func LootSystemName(id string) string {
	for _, l := range lootSystems {
		if l.ID == id {
			return l.Name
		}
	}
	return ""
}

// ValidLootSystem reports whether id is a loot system, or empty for undecided.
func ValidLootSystem(id string) bool {
	return id == "" || slices.ContainsFunc(lootSystems, func(l LootSystem) bool { return l.ID == id })
}

// Rulesets are the kinds of world Forever has instead of realms, one of each
// per region: https://news.blizzard.com/en-us/article/24302070
var Rulesets = []string{"normal", "pvp", "rp", "rp-pvp", "hardcore"}

// Factions can't group with each other.
var Factions = []string{"alliance", "horde"}

// Classes are what a sign-up may name; the spec says which of the Roles it is.
var (
	Classes = []string{"druid", "hunter", "mage", "paladin", "priest", "rogue", "shaman", "warlock", "warrior"}
	Roles   = []string{"tank", "healer", "dps"}
)

// Spec is a talent specialization of a class. IDs are unique per class.
type Spec struct{ ID, Role string }

// classSpecs are the specs of each class in talent tree order, as listed on
// https://www.warcrafttavern.com/forever/guides/classes/ (December 2026). The
// spec says which role someone plays, so Feral, which fills two, is two specs
// here. The web app has the same list (CLASS_SPECS).
var classSpecs = map[string][]Spec{
	"druid":   {{"balance", "dps"}, {"feral-dps", "dps"}, {"feral-tank", "tank"}, {"restoration", "healer"}},
	"hunter":  {{"beast-mastery", "dps"}, {"marksmanship", "dps"}, {"survival", "dps"}},
	"mage":    {{"arcane", "dps"}, {"fire", "dps"}, {"frost", "dps"}},
	"paladin": {{"holy", "healer"}, {"protection", "tank"}, {"retribution", "dps"}},
	"priest":  {{"discipline", "healer"}, {"holy", "healer"}, {"shadow", "dps"}},
	"rogue":   {{"assassination", "dps"}, {"combat", "dps"}, {"subtlety", "dps"}},
	"shaman":  {{"elemental", "dps"}, {"enhancement", "dps"}, {"restoration", "healer"}},
	"warlock": {{"affliction", "dps"}, {"demonology", "dps"}, {"destruction", "dps"}},
	"warrior": {{"arms", "dps"}, {"fury", "dps"}, {"protection", "tank"}},
}

// rangedSpecs are the DPS specs that fight from afar; the others are melee.
// Survival can do both in Forever and counts as melee.
var rangedSpecs = []string{
	"balance", "beast-mastery", "marksmanship", "arcane", "fire", "frost", "shadow", "elemental",
	"affliction", "demonology", "destruction",
}

// Ranged reports whether a class's DPS spec fights from afar. Without a spec
// it goes by the first one the class has.
func Ranged(class, spec string) bool {
	if spec == "" {
		for _, s := range classSpecs[class] {
			if s.Role == "dps" {
				spec = s.ID
				break
			}
		}
	}
	return slices.Contains(rangedSpecs, spec)
}

// SpecName is a spec's name in the game. Specs that differ only in their role
// share it: "feral-tank" and "feral-dps" are both Feral.
func SpecName(id string) string {
	return TitleCase(strings.TrimSuffix(strings.TrimSuffix(id, "-dps"), "-tank"))
}

// ClassName is a class's name in the game.
func ClassName(id string) string { return TitleCase(id) }

// TitleCase turns an ID into words: "beast-mastery" into "Beast Mastery".
func TitleCase(id string) string {
	words := strings.Split(id, "-")
	for i, w := range words {
		if w != "" {
			words[i] = strings.ToUpper(w[:1]) + w[1:]
		}
	}
	return strings.Join(words, " ")
}

// SpecsOf lists the IDs of a class's specs.
func SpecsOf(class string) []string {
	out := make([]string, len(classSpecs[class]))
	for i, s := range classSpecs[class] {
		out[i] = s.ID
	}
	return out
}

// SpecRole is the role a class's spec plays; ok is false when the class has no such spec.
func SpecRole(class, spec string) (role string, ok bool) {
	for _, s := range classSpecs[class] {
		if s.ID == spec {
			return s.Role, true
		}
	}
	return "", false
}

// CanPlay reports whether a class has a spec for the role.
func CanPlay(class, role string) bool {
	return slices.ContainsFunc(classSpecs[class], func(s Spec) bool { return s.Role == role })
}

// MaxProfessions is how many primary professions a character can learn.
const MaxProfessions = 2

// Profession is a primary profession and what one can specialize in.
type Profession struct {
	ID              string
	Specializations []string
}

// professions leaves out Cooking, First Aid and Fishing, which everyone can
// have. As listed on https://www.warcrafttavern.com/forever/guides/professions/
// and its pages on specializations (December 2026). Weaponsmiths can go on to
// master one kind of weapon, which is a specialization of its own here. The
// web app has the same list.
var professions = []Profession{
	{"alchemy", nil},
	{"blacksmithing", []string{"armorsmith", "weaponsmith", "axesmith", "hammersmith", "swordsmith"}},
	{"enchanting", nil},
	{"engineering", []string{"gnomish", "goblin"}},
	{"herbalism", nil},
	{"leatherworking", []string{"dragonscale", "elemental", "tribal"}},
	{"mining", nil},
	{"skinning", nil},
	{"tailoring", nil},
}

// Professions lists the primary professions by name.
func Professions() []Profession { return slices.Clone(professions) }

// RunTypes lists the run types in display order.
func RunTypes() []RunType { return slices.Clone(runTypes) }

// Instances lists every dungeon and raid, raids first and then by level.
func Instances() []Instance { return slices.Clone(instances) }

// RunTypeByID finds a run type.
func RunTypeByID(id string) (RunType, bool) {
	for _, t := range runTypes {
		if t.ID == id {
			return t, true
		}
	}
	return RunType{}, false
}

// InstanceByID finds a dungeon or raid.
func InstanceByID(id string) (Instance, bool) {
	for _, i := range instances {
		if i.ID == id {
			return i, true
		}
	}
	return Instance{}, false
}

// HasBoss reports whether the boss is in this instance.
func (i Instance) HasBoss(id string) bool {
	return slices.ContainsFunc(i.Bosses, func(b Boss) bool { return b.ID == id })
}

// HasEntrance reports whether id is one of the ways in.
func (i Instance) HasEntrance(id string) bool {
	return slices.ContainsFunc(i.Entrances, func(e Entrance) bool { return e.ID == id })
}

// Fits reports whether the instance can be run as this type.
func (i Instance) Fits(t RunType) bool { return i.Kind == t.Kind && slices.Contains(i.Sizes, t.Size) }

// InstancesMatching returns the IDs of instances whose name or abbreviation
// contains the lower-cased term, so searches find "ubrs" and "blackrock".
func InstancesMatching(contains func(name string) bool) []string {
	var out []string
	for _, i := range instances {
		if contains(i.Name) || contains(i.Short) {
			out = append(out, i.ID)
		}
	}
	return out
}
