package domain

import (
	"context"
	"time"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

// guildRunHorizon is how far ahead the next night of a guild run is looked for.
const guildRunHorizon = maxRangeDays * 24 * time.Hour

// GuildRun is one of the guild's default weekly runs: a repeating run that an
// officer marked as such. Apart from the mark it is an ordinary series.
type GuildRun struct {
	// Run is the series.
	Run EventDTO `json:"run"`
	// Next is its next night to start, including changes made to just that
	// night. Changes to the series begin there, so past nights stay as they were.
	Next EventDTO `json:"next"`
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
