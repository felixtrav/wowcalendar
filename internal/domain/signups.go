package domain

import (
	"context"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

const maxSignupNote = 200

// Inbox kinds raised by sign-ups.
const (
	kindSignupPromoted = "signup.promoted" // a spot opened up and you left standby
	kindSignupChanged  = "signup.changed"  // a raid leader changed your sign-up
	kindSignupRemoved  = "signup.removed"  // a raid leader took you off the roster
	kindWatchSignups   = "watch.signups"   // folded: sign-ups on a run you lead
)

// characterName accepts what the game does, loosely: letters of any script.
// Characters in Forever have a first and a last name, which fullName asks for;
// only ones from before the calendar did may lack the last name.
var (
	characterName = regexp.MustCompile(`^\p{L}[\p{L}\p{M}'-]*( [\p{L}\p{M}'-]+)?$`)
	fullName      = regexp.MustCompile(`^\p{L}[\p{L}\p{M}'-]+ \p{L}[\p{L}\p{M}'-]+$`)
)

const needFullName = "enter a first and a last name, up to 32 letters together"

func validFullName(name string) bool {
	return validCharacterName(name) && fullName.MatchString(name)
}

func validCharacterName(name string) bool {
	n := utf8.RuneCountInString(name)
	return n >= 2 && n <= 32 && characterName.MatchString(name)
}

// SignupSummary is the roster in numbers, for calendar chips.
type SignupSummary struct {
	Filled int `json:"filled" doc:"Members holding a spot"`
	Size   int `json:"size"`
	// Mine is the reader's own status; empty when they haven't answered.
	Mine string `json:"mine,omitempty" enum:"going,late,tentative,bench,absent"`
	// Closed is set once the raid leader closed or reopened the run.
	Closed    *bool `json:"closed,omitempty" doc:"What the raid leader decided; without it a run closes a day after its scheduled end"`
	Cancelled bool  `json:"cancelled,omitempty" doc:"The raid leader cancelled the run; its roster says why"`
}

// SignupDTO is one roster line.
type SignupDTO struct {
	ID            string  `json:"id"`
	User          UserRef `json:"user"`
	CharacterName string  `json:"characterName"`
	Class         string  `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	Role          string  `json:"role" enum:"tank,healer,dps"`
	Spec          string  `json:"spec" doc:"Empty on sign-ups from before there were specs"`
	SpecKind      string  `json:"specKind" enum:",main,off" doc:"Whether spec is the character's main or off spec; empty for neither"`
	Status        string  `json:"status" enum:"going,late,tentative,bench,absent"`
	Note          string  `json:"note"`
	// Standby marks someone who wants to come while the run is full. They
	// move up on their own, in sign-up order, when a spot opens.
	Standby  bool      `json:"standby"`
	NoShow   bool      `json:"noShow" doc:"Had a spot but didn't come; not saved to the run's bosses"`
	Access   bool      `json:"access" doc:"The member marked the character as having the accessItem of this destination"`
	QueuedAt time.Time `json:"queuedAt"`
}

// RosterDTO is the sign-ups of one occurrence.
type RosterDTO struct {
	EventID    string     `json:"eventId"`
	Occurrence *time.Time `json:"occurrence"`
	Size       int        `json:"size"`
	Filled     int        `json:"filled"`
	Open       bool       `json:"open" doc:"Whether sign-ups can still change: the run hasn't been closed, or was reopened"`
	Started    bool       `json:"started" doc:"The raid leader started the run, which locks the roster: members can't sign up, change their answer or withdraw"`
	// Cancellation is set while the run is cancelled, which also closes sign-ups.
	Cancellation *Cancellation `json:"cancellation,omitempty" doc:"Set while the run is cancelled"`
	Signups      []SignupDTO   `json:"signups"`
	// InstanceID, StartUTC and Defeated are about this night; one night of a
	// series can differ from the others.
	InstanceID string    `json:"instanceId"`
	StartUTC   time.Time `json:"startUtc"`
	Defeated   []string  `json:"defeated" doc:"IDs of the raid bosses this run defeated"`
	Comp       *CompDTO  `json:"comp,omitempty" doc:"The planned raid groups, once the raid leader saved some"`
}

// Cancellation says that a run doesn't take place.
type Cancellation struct {
	Reason string `json:"reason" doc:"May be empty"`
}

// SignupInput is a member's answer.
type SignupInput struct {
	CharacterName string `json:"characterName" maxLength:"32"`
	Class         string `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	Spec          string `json:"spec" maxLength:"32" doc:"Decides the role"`
	Status        string `json:"status" enum:"going,late,tentative,absent"`
	Note          string `json:"note,omitempty" maxLength:"200"`
}

// SignupPatch is a raid leader's change to someone's sign-up.
type SignupPatch struct {
	Spec   *string `json:"spec,omitempty" maxLength:"32" doc:"Decides the role"`
	Status *string `json:"status,omitempty" enum:"going,late,tentative,bench,absent"`
	// NoShow can be set once the run has started, also after it closed.
	NoShow *bool `json:"noShow,omitempty"`
}

// wantsSpot reports whether a status competes for one of the run's spots.
func wantsSpot(status string) bool {
	return status == store.SignupGoing || status == store.SignupLate
}

// runSlot is one occurrence of a run, resolved for signing up.
type runSlot struct {
	key  time.Time // store.Signup.OccurrenceAt
	size int
	raid bool
	end  time.Time

	start    time.Time
	instance string
}

func (r runSlot) occurrence() *time.Time {
	if r.key.Equal(store.OneOff) {
		return nil
	}
	return &r.key
}

// resolveSlot finds the occurrence a sign-up is about. Recurring runs need
// one named: every week has its own roster.
func resolveSlot(db *gorm.DB, e *store.Event, occurrence *time.Time) (runSlot, error) {
	kind, _ := wow.RunTypeByID(e.RunType)
	if e.RRule == "" {
		return runSlot{key: store.OneOff, size: kind.Size, raid: kind.Kind == wow.Raid, start: e.StartAt, end: e.EndAt, instance: e.InstanceID}, nil
	}
	if occurrence == nil {
		return runSlot{}, invalidField("occurrence", "occurrence is required for repeating runs")
	}
	at := occurrence.UTC().Truncate(time.Second)
	if !isEventOccurrence(e, at) {
		return runSlot{}, invalidField("occurrence", "not an occurrence of this run")
	}
	slot := runSlot{key: at, size: kind.Size, raid: kind.Kind == wow.Raid, start: at, end: at.Add(e.EndAt.Sub(e.StartAt)), instance: e.InstanceID}
	var ov store.EventOverride
	err := db.Where("event_id = ? AND recurrence_id = ?", e.ID, at).Take(&ov).Error
	if err != nil {
		if isNotFound(err) {
			return slot, nil
		}
		return runSlot{}, err
	}
	if ov.Cancelled {
		return runSlot{}, invalidField("occurrence", "this run was cancelled")
	}
	if ov.RunType != nil {
		kind, _ = wow.RunTypeByID(*ov.RunType)
		slot.size, slot.raid = kind.Size, kind.Kind == wow.Raid
	}
	if ov.InstanceID != nil {
		slot.instance = *ov.InstanceID
	}
	if ov.StartAt != nil {
		slot.start = *ov.StartAt
	}
	if ov.EndAt != nil {
		slot.end = *ov.EndAt
	}
	return slot, nil
}

func loadSignups(db *gorm.DB, eventID string, key time.Time) ([]store.Signup, error) {
	var rows []store.Signup
	err := db.Where("event_id = ? AND occurrence_at = ?", eventID, key).Order("queued_at, id").Find(&rows).Error
	return rows, err
}

// standby returns the IDs of users who want a spot but are past the size.
// rows must be in queue order.
func standby(rows []store.Signup, size int) (waiting map[string]bool, filled int) {
	waiting = map[string]bool{}
	for _, r := range rows {
		if !wantsSpot(r.Status) {
			continue
		}
		if filled < size {
			filled++
		} else {
			waiting[r.UserID] = true
		}
	}
	return waiting, filled
}

func (s *Service) roster(db *gorm.DB, e *store.Event, slot runSlot) (*RosterDTO, error) {
	rows, err := loadSignups(db, e.ID, slot.key)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	refs, err := userRefs(db, ids)
	if err != nil {
		return nil, err
	}
	defeated, err := defeatedBosses(db, e.ID, slot)
	if err != nil {
		return nil, err
	}
	over, err := isOver(db, e.ID, slot, s.now())
	if err != nil {
		return nil, err
	}
	started, err := isStarted(db, e.ID, slot)
	if err != nil {
		return nil, err
	}
	cancelled, err := cancellation(db, e.ID, slot)
	if err != nil {
		return nil, err
	}
	chars, err := rosterCharacters(db, ids)
	if err != nil {
		return nil, err
	}
	groups, err := comp(db, e.ID, slot, rows)
	if err != nil {
		return nil, err
	}
	waiting, filled := standby(rows, slot.size)
	out := &RosterDTO{Comp: groups, InstanceID: slot.instance, StartUTC: slot.start.UTC(), Defeated: defeated,
		EventID: e.ID, Occurrence: slot.occurrence(), Size: slot.size, Filled: filled, Open: !over && cancelled == nil, Started: started, Cancellation: cancelled, Signups: make([]SignupDTO, len(rows))}
	for i, r := range rows {
		c := chars[characterKey(r.UserID, r.CharacterName)]
		out.Signups[i] = SignupDTO{ID: r.ID, User: refs[r.UserID], CharacterName: r.CharacterName, Class: r.Class, Role: r.Role, Spec: r.Spec,
			Status: r.Status, Note: r.Note, Standby: waiting[r.UserID], NoShow: r.NoShow, QueuedAt: r.QueuedAt.UTC(),
			Access: slices.Contains(accessOf(&c), slot.instance), SpecKind: specKind(&r, &c)}
	}
	return out, nil
}

func characterKey(userID, name string) string { return userID + "|" + strings.ToLower(name) }

// rosterCharacters loads these members' characters by characterKey.
func rosterCharacters(db *gorm.DB, users []string) (map[string]store.Character, error) {
	out := map[string]store.Character{}
	if len(users) == 0 {
		return out, nil
	}
	var chars []store.Character
	if err := db.Where("user_id IN ?", uniq(users)).Find(&chars).Error; err != nil {
		return nil, err
	}
	for _, c := range chars {
		out[characterKey(c.UserID, c.Name)] = c
	}
	return out, nil
}

// specKind tells whether a sign-up plays its character's main or off spec.
func specKind(r *store.Signup, c *store.Character) string {
	switch {
	case r.Spec == "" || r.Class != c.Class:
		return ""
	case r.Spec == c.Spec:
		return "main"
	case r.Spec == c.OffSpec:
		return "off"
	}
	return ""
}

// Roster lists who signed up for a run. Members only.
func (s *Service) Roster(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time) (*RosterDTO, error) {
	if !authz.CanViewSignups(actor) {
		return nil, forbidden("not allowed")
	}
	db := s.DB.R.WithContext(ctx)
	e, err := s.loadEvent(db, eventID, false)
	if err != nil {
		return nil, err
	}
	slot, err := resolveSlot(db, e, occurrence)
	if err != nil {
		return nil, err
	}
	return s.roster(db, e, slot)
}

func (in *SignupInput) check() error {
	var fe fieldErrors
	in.CharacterName, in.Note = strings.TrimSpace(in.CharacterName), strings.TrimSpace(in.Note)
	if !validCharacterName(in.CharacterName) {
		fe.add("characterName", needFullName)
	}
	if !slices.Contains(wow.Classes, in.Class) {
		fe.add("class", "choose a class")
	} else if _, ok := wow.SpecRole(in.Class, in.Spec); !ok {
		fe.add("spec", "choose one of the class's specs")
	}
	if !oneOf(in.Status, store.SignupGoing, store.SignupLate, store.SignupTentative, store.SignupAbsent) {
		fe.add("status", "unknown status")
	}
	if utf8.RuneCountInString(in.Note) > maxSignupNote {
		fe.add("note", "note is limited to %d characters", maxSignupNote)
	}
	return fe.err()
}

func errRunOver() error { return invalid("this run is closed; its raid leader can reopen it") }

// checkUnlocked refuses a member's own change once the raid leader started
// the run.
func checkUnlocked(tx *Tx, e *store.Event, slot runSlot) error {
	started, err := isStarted(tx.db, e.ID, slot)
	if err == nil && started {
		err = invalid("this run has started, so its roster is locked; ask the raid leader")
	}
	return err
}

func canSignUp(actor authz.Actor) func(*store.Event) bool {
	return func(e *store.Event) bool { return authz.CanSignUp(actor, authzEvent(e)) }
}

// rosterChange is how long something about a run can be changed.
type rosterChange int

const (
	untilClosed rosterChange = iota
	untilCancelled
	always
)

// changeRoster runs fn on one occurrence and handles what follows from it:
// whoever moved off standby is told, and open browsers refetch. until says up
// to when the change is possible.
func (s *Service) changeRoster(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, allowed func(e *store.Event) bool, until rosterChange, fn func(tx *Tx, e *store.Event, slot runSlot) error) (*RosterDTO, error) {
	var out *RosterDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		e, err := s.loadEvent(tx.db, eventID, false)
		if err != nil {
			return err
		}
		if !allowed(e) {
			return forbidden("not allowed to change this roster")
		}
		slot, err := resolveSlot(tx.db, e, occurrence)
		if err != nil {
			return err
		}
		cancelled, err := cancellation(tx.db, e.ID, slot)
		if err != nil {
			return err
		}
		if cancelled != nil && until != always {
			return errCancelled()
		}
		over, err := isOver(tx.db, e.ID, slot, tx.now)
		if err != nil {
			return err
		}
		if over && until == untilClosed {
			return errRunOver()
		}
		rows, err := loadSignups(tx.db, e.ID, slot.key)
		if err != nil {
			return err
		}
		before, _ := standby(rows, slot.size)
		if err := fn(tx, e, slot); err != nil {
			return err
		}
		if rows, err = loadSignups(tx.db, e.ID, slot.key); err != nil {
			return err
		}
		after, _ := standby(rows, slot.size)
		for _, r := range rows {
			if before[r.UserID] && !after[r.UserID] && wantsSpot(r.Status) {
				if err := tx.notify(r.UserID, kindSignupPromoted, "event", e.ID, &e.ID); err != nil {
					return err
				}
			}
		}
		if out, err = s.roster(tx.db, e, slot); err != nil {
			return err
		}
		return tx.emit("signup.changed", e.ID, 0, map[string]any{"eventId": e.ID, "occurrence": slot.occurrence()}, "")
	})
	return out, err
}

type signupSnapshot struct {
	User          string `json:"userId"`
	CharacterName string `json:"characterName"`
	Class         string `json:"class"`
	Role          string `json:"role"`
	Spec          string `json:"spec,omitempty"`
	Status        string `json:"status"`
	NoShow        bool   `json:"noShow,omitempty"`
}

func snapSignup(r store.Signup) signupSnapshot {
	return signupSnapshot{User: r.UserID, CharacterName: r.CharacterName, Class: r.Class, Role: r.Role, Spec: r.Spec, Status: r.Status, NoShow: r.NoShow}
}

// setStatus changes a sign-up's status. Someone who starts competing for a
// spot joins the back of the line; switching between going and late keeps
// their place.
func setStatus(r *store.Signup, status string, now time.Time) {
	if wantsSpot(status) && !wantsSpot(r.Status) {
		r.QueuedAt = now
	}
	r.Status = status
}

// SignUp records or changes the caller's own sign-up.
func (s *Service) SignUp(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, in SignupInput) (*RosterDTO, error) {
	if err := in.check(); err != nil {
		return nil, err
	}
	if actor.Local {
		return nil, forbidden("sign in with Discord to join runs; admin logins only manage them")
	}
	return s.changeRoster(ctx, actor, eventID, occurrence, canSignUp(actor), untilClosed, func(tx *Tx, e *store.Event, slot runSlot) error {
		if err := checkUnlocked(tx, e, slot); err != nil {
			return err
		}
		var r store.Signup
		err := tx.db.Where("event_id = ? AND occurrence_at = ? AND user_id = ?", e.ID, slot.key, actor.ID).Take(&r).Error
		isNew := isNotFound(err)
		if err != nil && !isNew {
			return err
		}
		if in.Status != store.SignupAbsent {
			if err := checkNotTaken(tx.db, actor.ID, "characterName", in.CharacterName); err != nil {
				return err
			}
		}
		if !validFullName(in.CharacterName) && (isNew || !strings.EqualFold(r.CharacterName, in.CharacterName)) {
			known, err := findCharacter(tx.db, actor.ID, in.CharacterName)
			if err != nil {
				return err
			}
			if known == nil {
				return invalidField("characterName", needFullName)
			}
		}
		var before any
		if isNew {
			r = store.Signup{ID: store.NewID(), EventID: e.ID, OccurrenceAt: slot.key, UserID: actor.ID, Status: in.Status, QueuedAt: tx.now, CreatedAt: tx.now}
		} else {
			before = snapSignup(r)
			if r.Status == store.SignupBench && wantsSpot(in.Status) {
				// Benched by the raid leader. Withdrawing and signing up again is
				// possible, but starts at the back of the line.
				return forbidden("the raid leader has benched you; ask them to add you back")
			}
			setStatus(&r, in.Status, tx.now)
		}
		r.CharacterName, r.Class, r.Spec, r.Note, r.UpdatedAt = in.CharacterName, in.Class, in.Spec, in.Note, tx.now
		r.Role, _ = wow.SpecRole(r.Class, r.Spec) // checked above
		if err := tx.db.Save(&r).Error; err != nil {
			return err
		}
		if r.Status != store.SignupAbsent {
			// So they hear about changes to the run.
			if err := tx.addWatch(actor.ID, e.ID); err != nil {
				return err
			}
			// Next time they can pick the character, and lockouts can name it.
			if err := tx.rememberCharacter(actor.ID, in); err != nil {
				return err
			}
		}
		action := "signup.updated"
		if isNew {
			action = "signup.created"
		}
		if err := tx.record(action, "signup", r.ID, &e.ID, before, snapSignup(r)); err != nil {
			return err
		}
		return s.tellLeader(tx, e)
	})
}

// tellLeader adds to the run owner's folded sign-up item, if they still
// watch the run.
func (s *Service) tellLeader(tx *Tx, e *store.Event) error {
	watching, err := s.isWatching(tx.db, e.OwnerID, e.ID)
	if err != nil || !watching {
		return err
	}
	return tx.notifyWatch(e.OwnerID, kindWatchSignups, e.ID)
}

// Withdraw removes the caller's own sign-up. Withdrawing twice is a no-op.
func (s *Service) Withdraw(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time) (*RosterDTO, error) {
	if actor.Local {
		return nil, forbidden("sign in with Discord to join runs; admin logins only manage them")
	}
	return s.changeRoster(ctx, actor, eventID, occurrence, canSignUp(actor), untilClosed, func(tx *Tx, e *store.Event, slot runSlot) error {
		if err := checkUnlocked(tx, e, slot); err != nil {
			return err
		}
		var r store.Signup
		err := tx.db.Where("event_id = ? AND occurrence_at = ? AND user_id = ?", e.ID, slot.key, actor.ID).Take(&r).Error
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return err
		}
		if err := tx.db.Delete(&store.Signup{}, "id = ?", r.ID).Error; err != nil {
			return err
		}
		if err := tx.record("signup.withdrawn", "signup", r.ID, &e.ID, snapSignup(r), nil); err != nil {
			return err
		}
		return s.tellLeader(tx, e)
	})
}

// manageSignup loads someone's sign-up for its raid leader (or an admin).
func (s *Service) manageSignup(ctx context.Context, actor authz.Actor, id string, until rosterChange, fn func(tx *Tx, e *store.Event, slot runSlot, r store.Signup) error) (*RosterDTO, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	found, err := take[store.Signup](s.DB.R.WithContext(ctx), id, "sign-up")
	if err != nil {
		return nil, err
	}
	var occ *time.Time
	if !found.OccurrenceAt.Equal(store.OneOff) {
		occ = &found.OccurrenceAt
	}
	manage := func(e *store.Event) bool { return authz.CanManageSignups(actor, authzEvent(e)) }
	return s.changeRoster(ctx, actor, found.EventID, occ, manage, until, func(tx *Tx, e *store.Event, slot runSlot) error {
		// Read again inside the transaction: it may have changed since.
		r, err := take[store.Signup](tx.db, id, "sign-up")
		if err != nil {
			return err
		}
		return fn(tx, e, slot, r)
	})
}

// UpdateSignup lets a raid leader change someone's spec or status, which is
// also how members are benched and brought back.
func (s *Service) UpdateSignup(ctx context.Context, actor authz.Actor, id string, in SignupPatch) (*RosterDTO, error) {
	if in.Spec == nil && in.Status == nil && in.NoShow == nil {
		return nil, invalid("nothing to change")
	}
	if in.Status != nil && !oneOf(*in.Status, store.SignupGoing, store.SignupLate, store.SignupTentative, store.SignupBench, store.SignupAbsent) {
		return nil, invalidField("status", "unknown status")
	}
	return s.manageSignup(ctx, actor, id, untilCancelled, func(tx *Tx, e *store.Event, slot runSlot, r store.Signup) error {
		if in.Spec != nil || in.Status != nil {
			over, err := isOver(tx.db, e.ID, slot, tx.now)
			if err != nil {
				return err
			}
			if over {
				return errRunOver()
			}
		}
		if in.NoShow != nil && tx.now.Before(slot.start) {
			return invalidField("noShow", "this run hasn't started yet")
		}
		before := snapSignup(r)
		if in.NoShow != nil {
			r.NoShow = *in.NoShow
		}
		if in.Spec != nil {
			role, ok := wow.SpecRole(r.Class, *in.Spec)
			if !ok {
				return invalidField("spec", "choose one of the class's specs")
			}
			r.Spec, r.Role = *in.Spec, role
		}
		if in.Status != nil {
			setStatus(&r, *in.Status, tx.now)
		}
		if snapSignup(r) == before {
			return nil
		}
		r.UpdatedAt = tx.now
		if err := tx.db.Save(&r).Error; err != nil {
			return err
		}
		if err := tx.record("signup.managed", "signup", r.ID, &e.ID, before, snapSignup(r)); err != nil {
			return err
		}
		if before.NoShow != r.NoShow {
			if err := tx.lockoutsChanged(e.ID); err != nil {
				return err
			}
		}
		if in.Spec == nil && in.Status == nil {
			return nil // attendance is bookkeeping, not news for the member
		}
		return tx.notify(r.UserID, kindSignupChanged, "event", e.ID, &e.ID)
	})
}

// RemoveSignup lets a raid leader take someone off the roster.
func (s *Service) RemoveSignup(ctx context.Context, actor authz.Actor, id string) (*RosterDTO, error) {
	return s.manageSignup(ctx, actor, id, untilClosed, func(tx *Tx, e *store.Event, _ runSlot, r store.Signup) error {
		if err := tx.db.Delete(&store.Signup{}, "id = ?", r.ID).Error; err != nil {
			return err
		}
		if err := tx.record("signup.removed", "signup", r.ID, &e.ID, snapSignup(r), nil); err != nil {
			return err
		}
		return tx.notify(r.UserID, kindSignupRemoved, "event", e.ID, &e.ID)
	})
}

// addSignupSummaries fills Signups on a list of occurrences.
func (s *Service) addSignupSummaries(db *gorm.DB, actor authz.Actor, evs []EventDTO) error {
	if len(evs) == 0 {
		return nil
	}
	ids := make([]string, len(evs))
	for i := range evs {
		ids[i] = evs[i].ID
	}
	type key struct {
		id string
		at int64
	}
	wanting, mine := map[key]int{}, map[key]string{}
	var rows []store.Signup
	if err := db.Select("event_id", "occurrence_at", "user_id", "status").Where("event_id IN ?", uniq(ids)).Find(&rows).Error; err != nil {
		return err
	}
	for _, r := range rows {
		k := key{r.EventID, r.OccurrenceAt.Unix()}
		if wantsSpot(r.Status) {
			wanting[k]++
		}
		if r.UserID == actor.ID {
			mine[k] = r.Status
		}
	}
	var closings []store.RunClosing
	if err := db.Where("event_id IN ?", uniq(ids)).Find(&closings).Error; err != nil {
		return err
	}
	closed := map[key]*bool{}
	for i, r := range closings {
		closed[key{r.EventID, r.OccurrenceAt.Unix()}] = &closings[i].Closed
	}
	cancelled, err := cancelledNights(db, uniq(ids))
	if err != nil {
		return err
	}
	for i := range evs {
		k := key{evs[i].ID, store.OneOff.Unix()}
		if evs[i].Occurrence != nil {
			k.at = evs[i].Occurrence.Unix()
		}
		t, _ := wow.RunTypeByID(evs[i].RunType)
		evs[i].Signups = &SignupSummary{Filled: min(wanting[k], t.Size), Size: t.Size, Mine: mine[k], Closed: closed[k], Cancelled: cancelled[nightKey{k.id, k.at}]}
	}
	return nil
}

// shiftOrder sorts rows so that moving each by shift never lands on one that
// has yet to move (their occurrence is part of a unique key).
func shiftOrder(column string, shift time.Duration) string {
	if shift > 0 {
		return column + " DESC"
	}
	return column
}

// moveSignups keeps sign-ups on their occurrence after a run was edited: they
// follow a moved series, and carry over when a run starts or stops repeating.
func (t *Tx) moveSignups(e *store.Event, wasRecurring bool, shift time.Duration) error {
	if err := moveNights(t, e, wasRecurring, shift, func(r *store.RunKill) *time.Time { return &r.OccurrenceAt }); err != nil {
		return err
	}
	if err := moveNights(t, e, wasRecurring, shift, func(r *store.RunClosing) *time.Time { return &r.OccurrenceAt }); err != nil {
		return err
	}
	if err := moveNights(t, e, wasRecurring, shift, func(r *store.RunStart) *time.Time { return &r.OccurrenceAt }); err != nil {
		return err
	}
	if err := moveNights(t, e, wasRecurring, shift, func(r *store.RunCancellation) *time.Time { return &r.OccurrenceAt }); err != nil {
		return err
	}
	if err := moveNights(t, e, wasRecurring, shift, func(r *store.RunComp) *time.Time { return &r.OccurrenceAt }); err != nil {
		return err
	}
	if err := t.moveDiscordPosts(e, wasRecurring, shift); err != nil {
		return err
	}
	rows := t.db.Model(&store.Signup{}).Where("event_id = ?", e.ID).Session(&gorm.Session{})
	recurring := e.RRule != ""
	switch {
	case wasRecurring && shift != 0:
		var all []store.Signup
		if err := rows.Order(shiftOrder("occurrence_at", shift)).Find(&all).Error; err != nil {
			return err
		}
		for _, r := range all {
			if err := t.db.Model(&store.Signup{}).Where("id = ?", r.ID).Update("occurrence_at", r.OccurrenceAt.Add(shift)).Error; err != nil {
				return err
			}
		}
	case !wasRecurring && recurring:
		return rows.Update("occurrence_at", e.StartAt).Error
	}
	if wasRecurring && !recurring {
		// Only the first run remains.
		if err := t.db.Where("event_id = ? AND occurrence_at <> ?", e.ID, e.StartAt).Delete(&store.Signup{}).Error; err != nil {
			return err
		}
		return rows.Update("occurrence_at", store.OneOff).Error
	}
	return nil
}

// copyWatches gives a run split off a series the same watchers.
func (t *Tx) copyWatches(fromID, toID string) error {
	var users []string
	if err := t.db.Model(&store.EventWatch{}).Where("event_id = ?", fromID).Pluck("user_id", &users).Error; err != nil {
		return err
	}
	for _, u := range users {
		if err := t.addWatch(u, toID); err != nil {
			return err
		}
	}
	return nil
}
