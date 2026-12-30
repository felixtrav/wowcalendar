package domain

import (
	"context"
	"time"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// PublicRun is everything a visitor who isn't signed in may know about a run.
// It is its own type, copied field by field, so that adding something to
// EventDTO can never publish it by accident. Notes, meeting point, raid
// leader, loot system, planned bosses, entrance, tags, comments and anything about sign-ups are for members.
type PublicRun struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	RunType    string     `json:"runType" enum:"dungeon-5,dungeon-10,raid-10,raid-20,raid-40"`
	InstanceID string     `json:"instanceId"`
	Start      string     `json:"start"`
	End        string     `json:"end"`
	StartUTC   time.Time  `json:"startUtc"`
	EndUTC     time.Time  `json:"endUtc"`
	TimeZone   string     `json:"timeZone"`
	RRule      string     `json:"rrule"`
	Status     string     `json:"status" enum:"confirmed,tentative"`
	Occurrence *time.Time `json:"occurrence,omitempty"`
	Cancelled  bool       `json:"cancelled,omitempty" doc:"The raid leader cancelled the run"`
}

func publicRun(d *EventDTO) PublicRun {
	return PublicRun{ID: d.ID, Title: d.Title, RunType: d.RunType, InstanceID: d.InstanceID, Start: d.Start, End: d.End,
		StartUTC: d.StartUTC, EndUTC: d.EndUTC, TimeZone: d.TimeZone, RRule: d.RRule, Status: d.Status, Occurrence: d.Occurrence}
}

// PublicRuns lists occurrences in a range for anyone. Free-text search is
// deliberately absent: it matches notes, so it would reveal what they say.
func (s *Service) PublicRuns(ctx context.Context, from, to time.Time, runTypes []string) ([]PublicRun, error) {
	evs, err := s.listOccurrences(ctx, authz.Actor{}, ListQuery{From: from, To: to, Types: runTypes})
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(evs))
	for i := range evs {
		ids[i] = evs[i].ID
	}
	cancelled, err := cancelledNights(s.DB.R.WithContext(ctx), uniq(ids))
	if err != nil {
		return nil, err
	}
	out := make([]PublicRun, len(evs))
	for i := range evs {
		out[i] = publicRun(&evs[i])
		out[i].Cancelled = cancelled[nightOf(&evs[i])]
	}
	return out, nil
}

// PublicRun returns one run (its series, when it repeats) for anyone.
func (s *Service) PublicRun(ctx context.Context, id string) (*PublicRun, error) {
	db := s.DB.R.WithContext(ctx)
	e, err := s.loadEvent(db, id, false)
	if err != nil {
		return nil, err
	}
	d, err := s.eventDTO(db, authz.Actor{}, e)
	if err != nil {
		return nil, err
	}
	cancelled, err := cancelledNights(db, []string{id})
	if err != nil {
		return nil, err
	}
	out := publicRun(d)
	out.Cancelled = cancelled[nightOf(d)]
	return &out, nil
}

// PublicInfo is what the web app needs before anyone signs in.
type PublicInfo struct {
	Instance    PublicSettings   `json:"instance"`
	InviteURL   string           `json:"inviteUrl" doc:"Invite to the guild's Discord; empty when not configured"`
	RunTypes    []wow.RunType    `json:"runTypes"`
	Instances   []wow.Instance   `json:"instances"`
	LootSystems []wow.LootSystem `json:"lootSystems"`
	WorldEvents []wow.WorldEvent `json:"worldEvents" doc:"In-game events by start date; both dates are inclusive realm dates"`
	RaidReset   RaidReset        `json:"raidReset"`
	Themes      []Theme          `json:"themes" doc:"Enabled themes"`
	// NeedsAdmin offers to create the first admin on the admin sign-in page.
	NeedsAdmin bool `json:"needsAdmin" doc:"Nobody is an admin yet; POST /auth/setup creates the first"`
}

// RaidReset lets clients work out lockouts: raids reset at anchor and every
// intervalDays before and after it.
type RaidReset struct {
	Region       string    `json:"region" enum:"us,eu,kr,tw"`
	Anchor       time.Time `json:"anchor"`
	IntervalDays int       `json:"intervalDays"`
}

// PublicInfo returns the instance settings, the game catalog and the themes.
func (s *Service) PublicInfo(ctx context.Context) (*PublicInfo, error) {
	st, err := s.Public(ctx)
	if err != nil {
		return nil, err
	}
	themes, err := s.enabledThemes(ctx)
	if err != nil {
		return nil, err
	}
	open, err := s.NeedsAdmin(ctx)
	if err != nil {
		return nil, err
	}
	return &PublicInfo{NeedsAdmin: open, Instance: st, InviteURL: s.Opts.InviteURL, RunTypes: wow.RunTypes(), Instances: wow.Instances(), LootSystems: wow.LootSystems(), WorldEvents: wow.WorldEvents(),
		RaidReset: RaidReset{Region: st.Region, Anchor: wow.ResetAnchor(st.Region), IntervalDays: int(wow.LockoutLength / (24 * time.Hour))}, Themes: themes}, nil
}
