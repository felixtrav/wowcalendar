package domain

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// closesAfter is how long after its scheduled end a run closes by itself when
// its raid leader forgets to. Raids run late, so the end alone closes nothing.
const closesAfter = 24 * time.Hour

// runOver decides whether a night is over. closed is what the raid leader
// said, or nil. A run that hasn't started is never over, so one that was
// closed and then moved ahead opens again.
func runOver(slot runSlot, closed *bool, now time.Time) bool {
	switch {
	case now.Before(slot.start):
		return false
	case closed != nil:
		return *closed
	default:
		return !now.Before(slot.end.Add(closesAfter))
	}
}

func isOver(db *gorm.DB, eventID string, slot runSlot, now time.Time) (bool, error) {
	var rows []store.RunClosing
	if err := db.Where("event_id = ? AND occurrence_at = ?", eventID, slot.key).Limit(1).Find(&rows).Error; err != nil {
		return false, err
	}
	var closed *bool
	if len(rows) > 0 {
		closed = &rows[0].Closed
	}
	return runOver(slot, closed, now), nil
}

// SetClosed closes a run that has started, or opens it again. Nothing else is
// changed, so either can always be undone.
func (s *Service) SetClosed(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, closed bool) (*RosterDTO, error) {
	manage := func(e *store.Event) bool { return authz.CanManageSignups(actor, authzEvent(e)) }
	return s.changeRoster(ctx, actor, eventID, occurrence, manage, untilCancelled, func(tx *Tx, e *store.Event, slot runSlot) error {
		if tx.now.Before(slot.start) {
			return invalid("this run hasn't started yet")
		}
		was, err := isOver(tx.db, e.ID, slot, tx.now)
		if err != nil {
			return err
		}
		row := store.RunClosing{EventID: e.ID, OccurrenceAt: slot.key, Closed: closed, UpdatedAt: tx.now}
		if err := tx.db.Clauses(clause.OnConflict{UpdateAll: true}).Create(&row).Error; err != nil {
			return err
		}
		if was == closed {
			return nil
		}
		action := "event.reopened"
		if closed {
			action = "event.closed"
		}
		return tx.record(action, "event", e.ID, &e.ID, nil, nil)
	})
}

func isStarted(db *gorm.DB, eventID string, slot runSlot) (bool, error) {
	var n int64
	err := db.Model(&store.RunStart{}).Where("event_id = ? AND occurrence_at = ?", eventID, slot.key).Count(&n).Error
	return n > 0, err
}

// SetStarted starts a run, which locks its roster for members, or unlocks it
// again. Raids start early and late, so the scheduled time doesn't matter.
// Whoever manages the run can still change sign-ups.
func (s *Service) SetStarted(ctx context.Context, actor authz.Actor, eventID string, occurrence *time.Time, started bool) (*RosterDTO, error) {
	manage := func(e *store.Event) bool { return authz.CanManageSignups(actor, authzEvent(e)) }
	return s.changeRoster(ctx, actor, eventID, occurrence, manage, untilClosed, func(tx *Tx, e *store.Event, slot runSlot) error {
		was, err := isStarted(tx.db, e.ID, slot)
		if err != nil || was == started {
			return err
		}
		row := store.RunStart{EventID: e.ID, OccurrenceAt: slot.key, CreatedAt: tx.now}
		if started {
			if err := tx.db.Create(&row).Error; err != nil {
				return err
			}
			return tx.record("event.started", "event", e.ID, &e.ID, nil, nil)
		}
		if err := tx.db.Delete(&row).Error; err != nil {
			return err
		}
		return tx.record("event.unlocked", "event", e.ID, &e.ID, nil, nil)
	})
}
