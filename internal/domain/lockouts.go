package domain

import (
	"context"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// Raid lockouts come from the bosses a raid leader ticks off after a run,
// which count for everyone who held a spot and came. The game saves a character
// to one instance ID per raid, so members can't add bosses from elsewhere.
// Nothing is ever enforced: the game decides who gets in, this only warns.

// RaidNight is a planned or finished raid of one lockout.
type RaidNight struct {
	EventID    string     `json:"eventId"`
	Occurrence *time.Time `json:"occurrence"`
	Title      string     `json:"title"`
	InstanceID string     `json:"instanceId"`
	StartUTC   time.Time  `json:"startUtc"`
	GuildRun   bool       `json:"guildRun" doc:"A night of a default weekly run"`
	Defeated   []string   `json:"defeated" doc:"Boss IDs"`
}

// CharacterLockout says which bosses of a raid a character has defeated
// since the last reset.
type CharacterLockout struct {
	// CharacterID is empty when the member no longer keeps the character.
	CharacterID string   `json:"characterId"`
	User        UserRef  `json:"user"`
	Name        string   `json:"name"`
	Class       string   `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	InstanceID  string   `json:"instanceId"`
	Defeated    []string `json:"defeated" doc:"Boss IDs"`
}

// Lockouts is one lockout week.
type Lockouts struct {
	Start      time.Time          `json:"start"`
	End        time.Time          `json:"end" doc:"When raids reset"`
	Runs       []RaidNight        `json:"runs"`
	Characters []CharacterLockout `json:"characters"`
}

type nightKey struct {
	event string
	at    int64
}

// Lockouts describes the lockout an instant falls in. Members only.
func (s *Service) Lockouts(ctx context.Context, actor authz.Actor, at time.Time) (*Lockouts, error) {
	if !authz.CanViewSignups(actor) {
		return nil, forbidden("not allowed")
	}
	if at.IsZero() {
		at = s.now()
	}
	region, err := s.GameRegion(ctx)
	if err != nil {
		return nil, err
	}
	start, end := wow.Lockout(region, at)
	out := &Lockouts{Start: start, End: end, Runs: []RaidNight{}, Characters: []CharacterLockout{}}

	var raids []string
	for _, rt := range wow.RunTypes() {
		if rt.Kind == wow.Raid {
			raids = append(raids, rt.ID)
		}
	}
	evs, err := s.listOccurrences(ctx, actor, ListQuery{From: start, To: end, Types: raids})
	if err != nil {
		return nil, err
	}
	db := s.DB.R.WithContext(ctx)
	ids := make([]string, len(evs))
	for i := range evs {
		ids[i] = evs[i].ID
	}
	ids = uniq(ids)
	kills := map[nightKey][]string{}
	if len(ids) > 0 {
		var rows []store.RunKill
		if err := db.Where("event_id IN ?", ids).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, r := range rows {
			k := nightKey{r.EventID, r.OccurrenceAt.Unix()}
			kills[k] = append(kills[k], r.BossID)
		}
	}

	cancelled, err := cancelledNights(db, ids)
	if err != nil {
		return nil, err
	}

	acc := &lockoutList{byKey: map[string]*CharacterLockout{}}
	for i := range evs {
		e := &evs[i]
		if e.StartUTC.Before(start) || !e.StartUTC.Before(end) {
			continue // began in another lockout
		}
		if cancelled[nightOf(e)] {
			continue
		}
		key := store.OneOff
		if e.Occurrence != nil {
			key = e.Occurrence.UTC()
		}
		n := RaidNight{EventID: e.ID, Occurrence: e.Occurrence, Title: e.Title, InstanceID: e.InstanceID, StartUTC: e.StartUTC, GuildRun: e.GuildRun,
			Defeated: bossesOf(e.InstanceID, kills[nightKey{e.ID, key.Unix()}])}
		out.Runs = append(out.Runs, n)
		if len(n.Defeated) == 0 {
			continue
		}
		rows, err := loadSignups(db, e.ID, key)
		if err != nil {
			return nil, err
		}
		rt, _ := wow.RunTypeByID(e.RunType)
		waiting, _ := standby(rows, rt.Size)
		for _, r := range rows {
			if wantsSpot(r.Status) && !waiting[r.UserID] && !r.NoShow {
				c := acc.get(r.UserID, r.CharacterName, r.Class, e.InstanceID)
				c.Defeated = append(c.Defeated, n.Defeated...)
			}
		}
	}

	if out.Characters, err = acc.finish(db); err != nil {
		return nil, err
	}
	return out, nil
}

// bossesOf keeps the IDs that belong to the instance, in the raid's order. A
// run's destination can change after bosses were ticked off.
func bossesOf(instanceID string, ids []string) []string {
	out := []string{}
	inst, _ := wow.InstanceByID(instanceID)
	for _, b := range inst.Bosses {
		if slices.Contains(ids, b.ID) {
			out = append(out, b.ID)
		}
	}
	return out
}

// lockoutList collects kills per character and raid. Sign-ups name
// characters by their name, so that is what identifies one.
type lockoutList struct {
	byKey map[string]*CharacterLockout
	list  []*CharacterLockout
}

func (l *lockoutList) get(userID, name, class, instanceID string) *CharacterLockout {
	k := userID + "|" + strings.ToLower(name) + "|" + instanceID
	c := l.byKey[k]
	if c == nil {
		c = &CharacterLockout{User: UserRef{ID: userID}, Name: name, Class: class, InstanceID: instanceID}
		l.byKey[k] = c
		l.list = append(l.list, c)
	}
	return c
}

// finish fills in who the characters belong to and orders everything.
func (l *lockoutList) finish(db *gorm.DB) ([]CharacterLockout, error) {
	users := make([]string, len(l.list))
	for i, c := range l.list {
		users[i] = c.User.ID
	}
	users = uniq(users)
	out := []CharacterLockout{}
	if len(users) == 0 {
		return out, nil
	}
	refs, err := userRefs(db, users)
	if err != nil {
		return nil, err
	}
	var chars []store.Character
	if err := db.Where("user_id IN ?", users).Find(&chars).Error; err != nil {
		return nil, err
	}
	ids := map[string]string{}
	for _, c := range chars {
		ids[c.UserID+"|"+strings.ToLower(c.Name)] = c.ID
	}
	for _, c := range l.list {
		c.CharacterID = ids[c.User.ID+"|"+strings.ToLower(c.Name)]
		c.User = refs[c.User.ID]
		c.Defeated = bossesOf(c.InstanceID, c.Defeated)
		out = append(out, *c)
	}
	slices.SortStableFunc(out, func(a, b CharacterLockout) int {
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	return out, nil
}

// lockoutsChanged tells open browsers to refetch lockouts.
func (t *Tx) lockoutsChanged(eventID string) error {
	return t.emit("lockout.changed", eventID, 0, map[string]string{"eventId": eventID}, "")
}

// checkBosses validates a list of boss IDs for one raid.
func checkBosses(instanceID string, bosses []string) ([]string, error) {
	inst, ok := wow.InstanceByID(instanceID)
	if !ok || len(inst.Bosses) == 0 {
		return nil, invalidField("instanceId", "only raids have bosses to track")
	}
	for _, b := range bosses {
		if !inst.HasBoss(b) {
			return nil, invalidField("bosses", "%s has no boss %q", inst.Name, b)
		}
	}
	return uniq(bosses), nil
}

func defeatedBosses(db *gorm.DB, eventID string, slot runSlot) ([]string, error) {
	var ids []string
	err := db.Model(&store.RunKill{}).Where("event_id = ? AND occurrence_at = ?", eventID, slot.key).Pluck("boss_id", &ids).Error
	return bossesOf(slot.instance, ids), err
}

// SetDefeated records which bosses a run defeated, replacing the earlier
// list. The raid leader or an admin can do so from the run's start on, also
// long after it ended.
func (s *Service) SetDefeated(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, bosses []string) (*RosterDTO, error) {
	var out *RosterDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		e, err := s.loadEvent(tx.db, eventID, false)
		if err != nil {
			return err
		}
		if !authz.CanMarkKills(actor, authzEvent(e)) {
			return forbidden("only the raid leader or an admin can record defeated bosses")
		}
		slot, err := resolveSlot(tx.db, e, occurrence)
		if err != nil {
			return err
		}
		bosses, err := checkBosses(slot.instance, bosses)
		if err != nil {
			return err
		}
		if tx.now.Before(slot.start) {
			return invalid("this run hasn't started yet")
		}
		if cancelled, err := cancellation(tx.db, e.ID, slot); err != nil {
			return err
		} else if cancelled != nil {
			return errCancelled()
		}
		before, err := defeatedBosses(tx.db, e.ID, slot)
		if err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, slot.key).Delete(&store.RunKill{}).Error; err != nil {
			return err
		}
		for _, b := range bosses {
			if err := tx.db.Create(&store.RunKill{EventID: e.ID, OccurrenceAt: slot.key, BossID: b, CreatedAt: tx.now}).Error; err != nil {
				return err
			}
		}
		if out, err = s.roster(tx.db, e, slot); err != nil {
			return err
		}
		if slices.Equal(before, out.Defeated) {
			return nil
		}
		if err := tx.record("event.bosses_updated", "event", e.ID, &e.ID, map[string]any{"defeated": before}, map[string]any{"defeated": out.Defeated}); err != nil {
			return err
		}
		return tx.lockoutsChanged(e.ID)
	})
	return out, err
}

// moveNights keeps what was recorded about a run's nights (T, whose
// occurrence at returns) on them after the run was edited, like moveSignups.
func moveNights[T any](t *Tx, e *store.Event, wasRecurring bool, shift time.Duration, at func(*T) *time.Time) error {
	recurring := e.RRule != ""
	if wasRecurring == recurring && (!recurring || shift == 0) {
		return nil
	}
	var rows []T
	if err := t.db.Where("event_id = ?", e.ID).Find(&rows).Error; err != nil || len(rows) == 0 {
		return err
	}
	if err := t.db.Where("event_id = ?", e.ID).Delete(new(T)).Error; err != nil {
		return err
	}
	for i := range rows {
		night := at(&rows[i])
		if wasRecurring {
			*night = night.Add(shift)
		} else {
			*night = e.StartAt
		}
		if !recurring {
			if !night.Equal(e.StartAt) {
				continue // only the first run remains
			}
			*night = store.OneOff
		}
		if err := t.db.Create(&rows[i]).Error; err != nil {
			return err
		}
	}
	return nil
}
