package domain

import (
	"context"
	"encoding/json"
	"slices"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// GroupSize is how many players a raid group holds.
const GroupSize = 5

// CompDTO is how the raid leader means to fill the raid's groups.
type CompDTO struct {
	Slots   []string      `json:"slots" doc:"Sign-up IDs, five per group; empty for a free slot"`
	Dropped []CompDropped `json:"dropped" doc:"Who was in a group but no longer comes, until the comp is saved again"`
}

// CompDropped is someone whose slot became free.
type CompDropped struct {
	CharacterName string `json:"characterName"`
	Class         string `json:"class" enum:"druid,hunter,mage,paladin,priest,rogue,shaman,warlock,warrior"`
	Group         int    `json:"group" doc:"Counted from 1"`
}

// compMember is someone in a stored comp. It goes by member, so whoever changes
// character keeps the slot. The name is for when the sign-up is gone.
type compMember struct {
	Slot          int    `json:"slot"`
	UserID        string `json:"userId"`
	CharacterName string `json:"characterName"`
	Class         string `json:"class"`
}

// mayCome reports whether someone can be planned for.
func mayCome(r *store.Signup) bool { return r.Status != store.SignupAbsent }

// comp is the saved comp of a night, or nil. Sign-ups change without it, so
// it is matched with them (rows) when it is read.
func comp(db *gorm.DB, eventID string, slot runSlot, rows []store.Signup) (*CompDTO, error) {
	if !slot.raid {
		return nil, nil
	}
	var found []store.RunComp
	if err := db.Where("event_id = ? AND occurrence_at = ?", eventID, slot.key).Limit(1).Find(&found).Error; err != nil || len(found) == 0 {
		return nil, err
	}
	var members []compMember
	if err := json.Unmarshal([]byte(found[0].MembersJSON), &members); err != nil {
		return nil, err
	}
	out := &CompDTO{Slots: make([]string, slot.size), Dropped: []CompDropped{}}
	for _, m := range members {
		i := slices.IndexFunc(rows, func(r store.Signup) bool { return r.UserID == m.UserID && mayCome(&r) })
		switch {
		case i < 0:
			out.Dropped = append(out.Dropped, CompDropped{CharacterName: m.CharacterName, Class: m.Class, Group: m.Slot/GroupSize + 1})
		case m.Slot < slot.size: // the run may have become smaller since
			out.Slots[m.Slot] = rows[i].ID
		}
	}
	return out, nil
}

// SetComp saves who goes in which raid group. slots holds sign-up IDs, as in
// CompDTO; without any, the run has no comp.
func (s *Service) SetComp(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, slots []string) (*RosterDTO, error) {
	manage := func(e *store.Event) bool { return authz.CanManageSignups(actor, authzEvent(e)) }
	return s.changeRoster(ctx, actor, eventID, occurrence, manage, untilClosed, func(tx *Tx, e *store.Event, slot runSlot) error {
		if !slot.raid {
			return invalid("only raids have groups to plan")
		}
		if len(slots) > slot.size {
			return invalidField("slots", "this raid has %d spots", slot.size)
		}
		rows, err := loadSignups(tx.db, e.ID, slot.key)
		if err != nil {
			return err
		}
		members := []compMember{}
		seen := map[string]bool{}
		for i, id := range slots {
			if id == "" {
				continue
			}
			if seen[id] {
				return invalidField("slots", "nobody can be in two places")
			}
			seen[id] = true
			at := slices.IndexFunc(rows, func(r store.Signup) bool { return r.ID == id && mayCome(&r) })
			if at < 0 {
				return invalidField("slots", "someone in these groups isn't coming anymore")
			}
			members = append(members, compMember{Slot: i, UserID: rows[at].UserID, CharacterName: rows[at].CharacterName, Class: rows[at].Class})
		}
		if len(members) == 0 {
			gone := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, slot.key).Delete(&store.RunComp{})
			if gone.Error != nil || gone.RowsAffected == 0 {
				return gone.Error
			}
			return tx.record("event.compRemoved", "event", e.ID, &e.ID, nil, nil)
		}
		data, err := json.Marshal(members)
		if err != nil {
			return err
		}
		row := store.RunComp{EventID: e.ID, OccurrenceAt: slot.key, MembersJSON: string(data), UpdatedAt: tx.now}
		if err := tx.db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
			return err
		}
		return tx.record("event.compSaved", "event", e.ID, &e.ID, nil, nil)
	})
}
