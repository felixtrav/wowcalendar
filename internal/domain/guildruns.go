package domain

import (
	"context"
	"time"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// guildRunHorizon is how far ahead the next night of a guild run is looked for.
const guildRunHorizon = maxRangeDays * 24 * time.Hour

// GuildRun is one of the guild's default weekly runs: a repeating run that an
// officer marked as such. Apart from the mark it is an ordinary series. A
// raid has one at a time; every other run there is ad hoc.
type GuildRun struct {
	// Run is the series.
	Run EventDTO `json:"run"`
	// Next is its next night to start, including changes made to just that
	// night. Changes to the series begin there, so past nights stay as they were.
	Next EventDTO `json:"next"`
}

// oneGuildRun keeps e from being a second default weekly run to its raid at
// the same time. Asking for one is refused; a run that ends up there another
// way, such as restored from the trash, goes on as an ordinary run. Series in
// except don't count.
func oneGuildRun(db *gorm.DB, e *store.Event, asked *bool, except ...string) error {
	if !e.GuildRun || e.InstanceID == "" {
		return nil
	}
	q := db.Model(&store.Event{}).
		Where("deleted_at IS NULL AND guild_run = ? AND instance_id = ? AND id NOT IN ?", true, e.InstanceID, append(except, e.ID)).
		Where("(series_end_at IS NULL OR series_end_at > ?)", e.StartAt)
	if e.SeriesEndAt != nil {
		q = q.Where("start_at < ?", *e.SeriesEndAt)
	}
	var others int64
	if err := q.Count(&others).Error; err != nil || others == 0 {
		return err
	}
	if asked != nil && *asked {
		inst, _ := wow.InstanceByID(e.InstanceID)
		return invalidField("guildRun", "%s already has a weekly guild run", inst.Name)
	}
	e.GuildRun = false
	return nil
}

// GuildRuns lists the default weekly runs with nights ahead.
func (s *Service) GuildRuns(ctx context.Context, actor authz.Actor) ([]GuildRun, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	db := s.DB.R.WithContext(ctx)
	now := s.now().UTC()
	var masters []store.Event
	if err := db.Where("deleted_at IS NULL AND guild_run = ? AND (series_end_at IS NULL OR series_end_at > ?)", true, now).
		Order("start_at, id").Find(&masters).Error; err != nil {
		return nil, err
	}
	ids := make([]string, len(masters))
	for i := range masters {
		ids[i] = masters[i].ID
	}
	overrides := map[string][]store.EventOverride{}
	if len(ids) > 0 {
		var rows []store.EventOverride
		if err := db.Where("event_id IN ?", ids).Find(&rows).Error; err != nil {
			return nil, err
		}
		for _, o := range rows {
			overrides[o.EventID] = append(overrides[o.EventID], o)
		}
	}
	dtos, err := s.eventDTOs(db, actor, masters)
	if err != nil {
		return nil, err
	}
	out := []GuildRun{}
	for i := range masters {
		occs, err := expand(&masters[i], overrides[masters[i].ID], now, now.Add(guildRunHorizon))
		if err != nil {
			return nil, err
		}
		var next *Occurrence
		for j := range occs {
			if occs[j].Start.After(now) && (next == nil || occs[j].Start.Before(next.Start)) {
				next = &occs[j]
			}
		}
		if next != nil {
			out = append(out, GuildRun{Run: dtos[i], Next: occurrenceDTO(dtos[i], &masters[i], *next)})
		}
	}
	return out, nil
}
