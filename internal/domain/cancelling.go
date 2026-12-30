package domain

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

const maxCancelReason = 200

func errCancelled() error { return invalid("this run was cancelled; its raid leader can restore it") }

// cancellation is nil unless the night is cancelled.
func cancellation(db *gorm.DB, eventID string, slot runSlot) (*Cancellation, error) {
	var rows []store.RunCancellation
	if err := db.Where("event_id = ? AND occurrence_at = ?", eventID, slot.key).Limit(1).Find(&rows).Error; err != nil || len(rows) == 0 {
		return nil, err
	}
	return &Cancellation{Reason: rows[0].Reason}, nil
}

// cancelledNights finds the cancelled ones among the nights of these events.
func cancelledNights(db *gorm.DB, events []string) (map[nightKey]bool, error) {
	out := map[nightKey]bool{}
	if len(events) == 0 {
		return out, nil
	}
	var rows []store.RunCancellation
	if err := db.Select("event_id", "occurrence_at").Where("event_id IN ?", events).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[nightKey{r.EventID, r.OccurrenceAt.Unix()}] = true
	}
	return out, nil
}

// nightOf is the key of a listed run.
func nightOf(d *EventDTO) nightKey {
	if d.Occurrence != nil {
		return nightKey{d.ID, d.Occurrence.Unix()}
	}
	return nightKey{d.ID, store.OneOff.Unix()}
}

// SetCancelled calls a run off, or puts it back on. It stays on the calendar
// for everyone to see, unlike a deleted one, and counts for no lockout. What
// was recorded about it is kept, so restoring brings everything back.
func (s *Service) SetCancelled(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, cancelled bool, reason string) (*RosterDTO, error) {
	reason = strings.Join(strings.Fields(reason), " ")
	if utf8.RuneCountInString(reason) > maxCancelReason {
		return nil, invalidField("reason", "the reason is limited to %d characters", maxCancelReason)
	}
	manage := func(e *store.Event) bool { return authz.CanManageSignups(actor, authzEvent(e)) }
	return s.changeRoster(ctx, actor, eventID, occurrence, manage, always, func(tx *Tx, e *store.Event, slot runSlot) error {
		was, err := cancellation(tx.db, e.ID, slot)
		if err != nil {
			return err
		}
		row := store.RunCancellation{EventID: e.ID, OccurrenceAt: slot.key, Reason: reason, CreatedAt: tx.now}
		if cancelled {
			if was != nil && was.Reason == reason {
				return nil
			}
			if err := tx.db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
				return err
			}
			if was != nil {
				return nil // only the reason changed
			}
			if err := tx.record("event.cancelled", "event", e.ID, &e.ID, nil, map[string]any{"reason": reason}); err != nil {
				return err
			}
			return s.notifyWatchers(tx, e.ID, kindWatchCancelled)
		}
		if was == nil {
			return nil
		}
		if err := tx.db.Delete(&row).Error; err != nil {
			return err
		}
		if err := tx.record("event.uncancelled", "event", e.ID, &e.ID, nil, nil); err != nil {
			return err
		}
		return s.notifyWatchers(tx, e.ID, kindWatchUpdated)
	})
}
