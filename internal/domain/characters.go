package domain

import (
	"context"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/auth"
	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// maxCharacters is more than one Battle.net account can hold in Forever.
const maxCharacters = 100

// ProfessionDTO is a profession a character has learned.
type ProfessionDTO struct {
	ID             string `json:"id" doc:"alchemy, blacksmithing, enchanting, engineering, herbalism, leatherworking, mining, skinning or tailoring"`
	Specialization string `json:"specialization,omitempty" doc:"For blacksmithing armorsmith, weaponsmith, axesmith, hammersmith or swordsmith; for engineering gnomish or goblin; for leatherworking dragonscale, elemental or tribal"`
}

// PublicCharacter is what every member can see of a character that isn't hidden.
type PublicCharacter struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Class       string          `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	Spec        string          `json:"spec" doc:"Main spec; empty until one was chosen"`
	OffSpec     string          `json:"offSpec" doc:"Empty when there is none"`
	Role        string          `json:"role" enum:"tank,healer,dps" doc:"The role of the main spec; a guess while there is none"`
	Level       int             `json:"level" doc:"0 when unknown"`
	Race        string          `json:"race"`
	Faction     string          `json:"faction" enum:",alliance,horde"`
	Main        bool            `json:"main" doc:"Suggested first when signing up"`
	Access      []string        `json:"access" doc:"IDs of the instances whose accessItem it has"`
	Professions []ProfessionDTO `json:"professions"`
}

// CharacterDTO is one of the caller's own characters.
type CharacterDTO struct {
	PublicCharacter
	Source   string     `json:"source" enum:"manual,battlenet"`
	Hidden   bool       `json:"hidden" doc:"Kept off the Members page; rosters show it all the same"`
	SyncedAt *time.Time `json:"syncedAt" doc:"Last import from Battle.net"`
}

func publicCharacter(c *store.Character) PublicCharacter {
	return PublicCharacter{ID: c.ID, Name: c.Name, Class: c.Class, Spec: c.Spec, OffSpec: c.OffSpec, Role: c.Role, Level: c.Level, Race: c.Race, Faction: c.Faction,
		Main: c.Main, Access: accessOf(c), Professions: professionsOf(c)}
}

func characterDTO(c *store.Character) CharacterDTO {
	return CharacterDTO{PublicCharacter: publicCharacter(c), Source: c.Source, Hidden: c.Hidden, SyncedAt: c.SyncedAt}
}

// accessOf lists the instances whose access item the character has.
func accessOf(c *store.Character) []string { return splitIDs(c.Access) }

func splitIDs(list string) []string {
	if list == "" {
		return []string{}
	}
	return strings.Split(list, ",")
}

// professionsOf reads what checkProfessions wrote. Anything the catalog
// doesn't have (it once had Cooking and the like) is left out.
func professionsOf(c *store.Character) []ProfessionDTO {
	out := []ProfessionDTO{}
	for _, part := range splitIDs(c.Professions) {
		id, special, _ := strings.Cut(part, ":")
		if slices.ContainsFunc(wow.Professions(), func(p wow.Profession) bool { return p.ID == id }) {
			out = append(out, ProfessionDTO{ID: id, Specialization: special})
		}
	}
	return out
}

// checkProfessions validates a list of professions and puts it in catalog
// order, as "blacksmithing:armorsmith,mining".
func checkProfessions(list []ProfessionDTO) (string, error) {
	if len(list) > wow.MaxProfessions {
		return "", invalidField("professions", "a character can have two professions")
	}
	var out []string
	for _, p := range wow.Professions() {
		for _, in := range list {
			if in.ID != p.ID {
				continue
			}
			if in.Specialization == "" {
				out = append(out, p.ID)
			} else if slices.Contains(p.Specializations, in.Specialization) {
				out = append(out, p.ID+":"+in.Specialization)
			} else {
				return "", invalidField("professions", "this profession doesn't have that specialization")
			}
			break // named twice counts as a mistake below
		}
	}
	if len(out) != len(list) {
		return "", invalidField("professions", "choose different professions the game has")
	}
	return strings.Join(out, ","), nil
}

// checkAccess validates a list of instance IDs and puts it in catalog order.
func checkAccess(ids []string) (string, error) {
	var out []string
	for _, i := range wow.Instances() {
		if i.AccessItem != "" && slices.Contains(ids, i.ID) {
			out = append(out, i.ID)
		}
	}
	if len(out) != len(uniq(ids)) {
		return "", invalidField("access", "only places with an attunement or key can be marked")
	}
	return strings.Join(out, ","), nil
}

// setSpecs changes a character's specs, and the role that follows from them.
func setSpecs(c *store.Character, spec, offSpec string) error {
	role, ok := wow.SpecRole(c.Class, spec)
	if !ok {
		return invalidField("spec", "choose one of the class's specs")
	}
	if offSpec != "" {
		if _, ok := wow.SpecRole(c.Class, offSpec); !ok || offSpec == spec {
			return invalidField("offSpec", "choose another of the class's specs, or none")
		}
	}
	c.Spec, c.OffSpec, c.Role = spec, offSpec, role
	return nil
}

// CharacterInput adds a character by hand.
type CharacterInput struct {
	Name        string          `json:"name" maxLength:"32" doc:"First and last name"`
	Class       string          `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	Spec        string          `json:"spec" maxLength:"32"`
	OffSpec     string          `json:"offSpec,omitempty" maxLength:"32"`
	Level       int             `json:"level,omitempty" minimum:"0" maximum:"60"`
	Access      []string        `json:"access,omitempty" maxItems:"20" doc:"IDs of the instances whose accessItem it has"`
	Professions []ProfessionDTO `json:"professions,omitempty" maxItems:"2"`
}

// CharacterPatch changes how a character is used. Its class comes from the
// game: delete it and add it again if it was typed wrong.
type CharacterPatch struct {
	// Name corrects one typed in by hand, or adds a missing last name. Sign-ups follow.
	Name    *string `json:"name,omitempty" maxLength:"32" doc:"First and last name; Battle.net decides it for imported characters that have both"`
	Spec    *string `json:"spec,omitempty" maxLength:"32"`
	OffSpec *string `json:"offSpec,omitempty" maxLength:"32" doc:"Empty for none"`
	Main    *bool   `json:"main,omitempty"`
	// Access replaces the whole list.
	Access      *[]string        `json:"access,omitempty" maxItems:"20" doc:"IDs of the instances whose accessItem it has; replaces the list"`
	Professions *[]ProfessionDTO `json:"professions,omitempty" maxItems:"2" doc:"Replaces the list"`
	Hidden      *bool            `json:"hidden,omitempty" doc:"Keep it off the Members page; rosters show it all the same"`
}

func ownCharacters(db *gorm.DB, userID string) ([]store.Character, error) {
	var rows []store.Character
	err := db.Where("user_id = ?", userID).Order("main DESC, level DESC, name").Find(&rows).Error
	return rows, err
}

func (s *Service) characterDTOs(db *gorm.DB, userID string) ([]CharacterDTO, error) {
	rows, err := ownCharacters(db, userID)
	if err != nil {
		return nil, err
	}
	out := make([]CharacterDTO, len(rows))
	for i := range rows {
		out[i] = characterDTO(&rows[i])
	}
	return out, nil
}

// Characters lists the caller's own characters, main first.
func (s *Service) Characters(ctx context.Context, actor authz.Actor) ([]CharacterDTO, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	return s.characterDTOs(s.DB.R.WithContext(ctx), actor.ID)
}

// changeCharacters runs fn, makes sure exactly one character is the main one,
// and returns the new list.
func (s *Service) changeCharacters(ctx context.Context, actor authz.Actor, fn func(tx *Tx) error) ([]CharacterDTO, error) {
	if !authz.CanHaveCharacters(actor) {
		return nil, forbidden("sign in with Discord to keep characters")
	}
	var out []CharacterDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		if err := fn(tx); err != nil {
			return err
		}
		if err := tx.ensureMain(actor.ID); err != nil {
			return err
		}
		var err error
		out, err = s.characterDTOs(tx.db, actor.ID)
		return err
	})
	return out, err
}

// ensureMain picks the highest-level character when none is the main one.
func (t *Tx) ensureMain(userID string) error {
	rows, err := ownCharacters(t.db, userID)
	if err != nil || len(rows) == 0 || rows[0].Main {
		return err
	}
	return t.db.Model(&store.Character{}).Where("id = ?", rows[0].ID).Update("main", true).Error
}

func (t *Tx) roomForCharacter(userID string) (bool, error) {
	var n int64
	err := t.db.Model(&store.Character{}).Where("user_id = ?", userID).Count(&n).Error
	return n < maxCharacters, err
}

// AddCharacter adds one by hand.
func (s *Service) AddCharacter(ctx context.Context, actor authz.Actor, in CharacterInput) ([]CharacterDTO, error) {
	in.Name = strings.TrimSpace(in.Name)
	var fe fieldErrors
	if !validFullName(in.Name) {
		fe.add("name", needFullName)
	}
	if !slices.Contains(wow.Classes, in.Class) {
		fe.add("class", "choose a class")
	}
	if in.Level < 0 || in.Level > 60 {
		fe.add("level", "must be 1–60")
	}
	if err := fe.err(); err != nil {
		return nil, err
	}
	c := store.Character{ID: store.NewID(), UserID: actor.ID, Name: in.Name, Class: in.Class, Level: in.Level, Source: store.CharacterManual}
	if err := setSpecs(&c, in.Spec, in.OffSpec); err != nil {
		return nil, err
	}
	var err error
	if c.Access, err = checkAccess(in.Access); err != nil {
		return nil, err
	}
	if c.Professions, err = checkProfessions(in.Professions); err != nil {
		return nil, err
	}
	return s.changeCharacters(ctx, actor, func(tx *Tx) error {
		if err := checkNotTaken(tx.db, actor.ID, "name", in.Name); err != nil {
			return err
		}
		found, err := findCharacter(tx.db, actor.ID, in.Name)
		if err != nil {
			return err
		}
		if found != nil {
			return invalidField("name", "you already have a character with this name")
		}
		ok, err := tx.roomForCharacter(actor.ID)
		if err != nil {
			return err
		}
		if !ok {
			return limit("you have too many characters; remove some first")
		}
		c.CreatedAt, c.UpdatedAt = tx.now, tx.now
		return tx.db.Create(&c).Error
	})
}

// ownCharacter loads a character of the caller; others' look like they don't exist.
func ownCharacter(db *gorm.DB, actor authz.Actor, id string) (*store.Character, error) {
	c, err := take[store.Character](db, id, "character")
	if err != nil {
		return nil, err
	}
	if c.UserID != actor.ID {
		return nil, notFound("character")
	}
	return &c, nil
}

// UpdateCharacter changes how a character is set up, or makes it the main one.
func (s *Service) UpdateCharacter(ctx context.Context, actor authz.Actor, id string, in CharacterPatch) ([]CharacterDTO, error) {
	var access, professions string
	if in.Professions != nil {
		var err error
		if professions, err = checkProfessions(*in.Professions); err != nil {
			return nil, err
		}
	}
	if in.Access != nil {
		var err error
		if access, err = checkAccess(*in.Access); err != nil {
			return nil, err
		}
	}
	return s.changeCharacters(ctx, actor, func(tx *Tx) error {
		c, err := ownCharacter(tx.db, actor, id)
		if err != nil {
			return err
		}
		shown := in.Access != nil && access != c.Access // rosters show it
		if in.Spec != nil || in.OffSpec != nil {
			spec, offSpec := c.Spec, c.OffSpec
			if in.Spec != nil {
				spec = *in.Spec
			}
			if in.OffSpec != nil {
				offSpec = *in.OffSpec
			}
			shown = shown || spec != c.Spec || offSpec != c.OffSpec
			if err := setSpecs(c, spec, offSpec); err != nil {
				return err
			}
		}
		if in.Name != nil && strings.TrimSpace(*in.Name) != c.Name {
			if err := tx.renameCharacter(c, strings.TrimSpace(*in.Name)); err != nil {
				return err
			}
			shown = true
		}
		if in.Professions != nil {
			c.Professions = professions
		}
		if in.Access != nil {
			c.Access = access
		}
		if in.Hidden != nil {
			c.Hidden = *in.Hidden
		}
		if in.Main != nil && *in.Main && !c.Main {
			if err := tx.db.Model(&store.Character{}).Where("user_id = ?", actor.ID).Update("main", false).Error; err != nil {
				return err
			}
			c.Main = true
		}
		c.UpdatedAt = tx.now
		if err := tx.db.Save(c).Error; err != nil || !shown {
			return err
		}
		return tx.lockoutsChanged("")
	})
}

// renameCharacter changes the name on a character and on its sign-ups, which
// lockouts go by.
func (t *Tx) renameCharacter(c *store.Character, name string) error {
	if c.Source == store.CharacterBattleNet && validFullName(c.Name) {
		return invalidField("name", "this name comes from Battle.net; import again after a rename")
	}
	if !validFullName(name) {
		return invalidField("name", needFullName)
	}
	if err := checkNotTaken(t.db, c.UserID, "name", name); err != nil {
		return err
	}
	other, err := findCharacter(t.db, c.UserID, name)
	if err != nil {
		return err
	}
	if other != nil && other.ID != c.ID {
		return invalidField("name", "you already have a character with this name")
	}
	var rows []store.Signup
	if err := t.db.Select("id", "character_name").Where("user_id = ?", c.UserID).Find(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		if strings.EqualFold(r.CharacterName, c.Name) {
			if err := t.db.Model(&store.Signup{}).Where("id = ?", r.ID).Update("character_name", name).Error; err != nil {
				return err
			}
		}
	}
	c.Name = name
	return nil
}

// DeleteCharacter forgets a character. Sign-ups made with it stay.
func (s *Service) DeleteCharacter(ctx context.Context, actor authz.Actor, id string) ([]CharacterDTO, error) {
	return s.changeCharacters(ctx, actor, func(tx *Tx) error {
		c, err := ownCharacter(tx.db, actor, id)
		if err != nil {
			return err
		}
		if err := tx.db.Delete(&store.Character{}, "id = ?", c.ID).Error; err != nil {
			return err
		}
		return tx.lockoutsChanged("")
	})
}

// findCharacter finds a member's character by name, ignoring case as the game does.
func findCharacter(db *gorm.DB, userID, name string) (*store.Character, error) {
	rows, err := ownCharacters(db, userID)
	if err != nil {
		return nil, err
	}
	for i := range rows {
		if strings.EqualFold(rows[i].Name, name) {
			return &rows[i], nil
		}
	}
	return nil, nil
}

// rememberCharacter keeps a character someone typed into a sign-up. One that
// has no main spec yet gets the one it signed up with.
func (t *Tx) rememberCharacter(userID string, in SignupInput) error {
	found, err := findCharacter(t.db, userID, in.CharacterName)
	if err != nil {
		return err
	}
	if found != nil {
		if found.Spec != "" || setSpecs(found, in.Spec, "") != nil {
			return nil // or it is another class than was signed up
		}
		found.UpdatedAt = t.now
		return t.db.Save(found).Error
	}
	if ok, err := t.roomForCharacter(userID); err != nil || !ok {
		return err
	}
	c := store.Character{ID: store.NewID(), UserID: userID, Name: in.CharacterName, Class: in.Class,
		Source: store.CharacterManual, CreatedAt: t.now, UpdatedAt: t.now}
	if err := setSpecs(&c, in.Spec, ""); err != nil {
		return err
	}
	if err := t.db.Create(&c).Error; err != nil {
		return err
	}
	return t.ensureMain(userID)
}

// ImportCharacters implements auth.CharacterImporter: it adds the characters
// of a Battle.net account and refreshes ones it already knows, following
// renames. Characters it doesn't list are left alone, since members may have
// a second account or have added some by hand.
func (s *Service) ImportCharacters(ctx context.Context, userID string, from auth.ImportedAccount) (int, error) {
	var u store.User
	if err := s.DB.R.WithContext(ctx).Where("id = ?", userID).Take(&u).Error; err != nil {
		return 0, err
	}
	n := 0
	_, err := s.changeCharacters(ctx, auth.ActorOf(&u), func(tx *Tx) error {
		if err := tx.claimAccount(userID, from); err != nil {
			return err
		}
		list := slices.DeleteFunc(slices.Clone(from.Characters), func(in auth.ImportedCharacter) bool {
			return !validCharacterName(in.Name) || !slices.Contains(wow.Classes, in.Class)
		})
		if err := tx.keepLastNames(userID, list); err != nil {
			return err
		}
		if err := tx.freeOldNames(userID, list); err != nil {
			return err
		}
		for _, in := range list {
			ok, err := tx.importCharacter(userID, in)
			if err != nil {
				return err
			}
			if ok {
				n++
			}
		}
		return tx.record("character.imported", "user", userID, nil, nil, map[string]int{"count": n})
	})
	return n, err
}

// claimAccount ties a Battle.net account to the member who first imports from
// it, and refuses everyone else.
func (t *Tx) claimAccount(userID string, from auth.ImportedAccount) error {
	if from.ID != "" {
		var known store.BattleNetAccount
		err := t.db.Where("id = ?", from.ID).Take(&known).Error
		switch {
		case err == nil && known.UserID != userID:
			return auth.ErrAccountTaken
		case err == nil:
			return nil
		case !isNotFound(err):
			return err
		}
	}
	// Imports from before accounts were recorded left only their characters.
	ids := make([]string, len(from.Characters))
	for i, c := range from.Characters {
		ids[i] = c.ExternalID
	}
	if len(ids) > 0 {
		var first []store.Character
		if err := t.db.Where("external_id IN ?", ids).Order("created_at, id").Limit(1).Find(&first).Error; err != nil {
			return err
		}
		if len(first) > 0 && first[0].UserID != userID {
			return auth.ErrAccountTaken
		}
	}
	if from.ID == "" {
		return nil
	}
	return t.db.Create(&store.BattleNetAccount{ID: from.ID, UserID: userID, CreatedAt: t.now}).Error
}

// checkNotTaken refuses a character that another member imported, so typing
// it in by hand is no way around claimAccount.
func checkNotTaken(db *gorm.DB, userID, field, name string) error {
	var rows []store.Character
	if err := db.Select("id", "user_id", "name", "external_id", "created_at").Where("source = ?", store.CharacterBattleNet).
		Order("created_at, id").Find(&rows).Error; err != nil {
		return err
	}
	rows = slices.DeleteFunc(rows, func(c store.Character) bool { return !strings.EqualFold(c.Name, name) })
	mine := slices.IndexFunc(rows, func(c store.Character) bool { return c.UserID == userID })
	for i, c := range rows {
		// Characters of different regions can share a name. The same one twice,
		// from before this rule, belongs to whoever had it first.
		if c.UserID != userID && (mine < 0 || (i < mine && c.ExternalID == rows[mine].ExternalID)) {
			return invalidField(field, "another member imported this character from Battle.net")
		}
	}
	return nil
}

// keepLastNames fills in last names members added themselves, in case
// Battle.net leaves one out.
func (t *Tx) keepLastNames(userID string, list []auth.ImportedCharacter) error {
	rows, err := ownCharacters(t.db, userID)
	if err != nil {
		return err
	}
	for i := range list {
		if validFullName(list[i].Name) {
			continue
		}
		for _, c := range rows {
			if first, _, _ := strings.Cut(c.Name, " "); c.ExternalID == list[i].ExternalID && strings.EqualFold(first, list[i].Name) {
				list[i].Name = c.Name
			}
		}
	}
	return nil
}

// freeOldNames moves characters that were renamed since the last import out
// of the way, so one can take over a name another has just given up.
func (t *Tx) freeOldNames(userID string, list []auth.ImportedCharacter) error {
	rows, err := ownCharacters(t.db, userID)
	if err != nil {
		return err
	}
	for _, c := range rows {
		for _, in := range list {
			if c.ExternalID != in.ExternalID || strings.EqualFold(c.Name, in.Name) {
				continue
			}
			id := strings.ReplaceAll(c.ID, "-", "")
			if err := t.db.Model(&store.Character{}).Where("id = ?", c.ID).Update("name", "~"+id[len(id)-31:]).Error; err != nil {
				return err
			}
		}
	}
	return nil
}

func (t *Tx) importCharacter(userID string, in auth.ImportedCharacter) (bool, error) {
	named, err := findCharacter(t.db, userID, in.Name)
	if err != nil {
		return false, err
	}
	var c store.Character
	err = t.db.Where("user_id = ? AND external_id = ?", userID, in.ExternalID).Take(&c).Error
	switch {
	case err == nil:
		if named != nil && named.ID != c.ID {
			// Another entry already has the character's new name; it is the same
			// character now.
			if err := t.db.Delete(&store.Character{}, "id = ?", named.ID).Error; err != nil {
				return false, err
			}
			c.Main = c.Main || named.Main
			c.Hidden = c.Hidden || named.Hidden
			if c.Access == "" {
				c.Access = named.Access
			}
			if c.Professions == "" {
				c.Professions = named.Professions
			}
			if c.Spec == "" {
				c.Spec, c.OffSpec, c.Role = named.Spec, named.OffSpec, named.Role
			}
		}
	case !isNotFound(err):
		return false, err
	case named != nil:
		c = *named // typed in by hand before
	default:
		if ok, err := t.roomForCharacter(userID); err != nil || !ok {
			return false, err
		}
		c = store.Character{ID: store.NewID(), UserID: userID, Role: "dps", CreatedAt: t.now}
	}
	c.Name, c.Class, c.Level, c.Race, c.Faction = in.Name, in.Class, in.Level, truncateRunes(in.Race, 32), in.Faction
	if setSpecs(&c, c.Spec, c.OffSpec) != nil {
		// None chosen yet, or it was typed in with another class before.
		c.Spec, c.OffSpec = "", ""
		if !wow.CanPlay(c.Class, c.Role) {
			c.Role = "dps"
		}
	}
	c.Source, c.ExternalID, c.SyncedAt, c.UpdatedAt = store.CharacterBattleNet, in.ExternalID, &t.now, t.now
	return true, t.db.Save(&c).Error
}
