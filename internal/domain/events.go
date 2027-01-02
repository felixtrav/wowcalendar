package domain

import (
	"context"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

// Validation limits (server-side, mirrored by the UI).
const (
	maxTitle       = 200
	maxDescription = 20000
	maxLocation    = 1000
	maxTagsPerEvt  = 20
	maxEventLength = 24 * time.Hour
	maxRangeDays   = 400
	maxListMasters = 5000
	undoWindow     = 60 * time.Second
	trashRetention = 30 * 24 * time.Hour
)

const wallLayout = "2006-01-02T15:04:05"
const dateLayout = "2006-01-02"

// EventCounts are badges shown with an event.
type EventCounts struct {
	Comments    int64 `json:"comments"`
	Attachments int64 `json:"attachments"`
}

// EventDTO is the event payload described in the spec.
type EventDTO struct {
	ID             string            `json:"id"`
	Title          string            `json:"title"`
	Description    string            `json:"description"`
	Location       string            `json:"location"`
	RunType        string            `json:"runType" enum:"dungeon-5,dungeon-10,raid-10,raid-20,raid-40"`
	InstanceID     string            `json:"instanceId" doc:"Dungeon or raid id from the catalog; empty while undecided"`
	LootSystem     string            `json:"lootSystem" doc:"Loot system id from the catalog; empty while undecided"`
	SoftReserveURL string            `json:"softReserveUrl" doc:"Link to the soft reserve sheet; empty for none. Every night of a repeating run has its own; on the series it is the first night's"`
	PlannedBosses  []string          `json:"plannedBosses" doc:"IDs of the raid bosses the run is going for, in the raid's order; empty while undecided"`
	Entrance       string            `json:"entrance" doc:"Which of the instance's entrances to take; empty while undecided"`
	GuildRun       bool              `json:"guildRun" doc:"A default weekly run set up by the officers"`
	Start          string            `json:"start"`
	End            string            `json:"end"`
	StartUTC       time.Time         `json:"startUtc"`
	EndUTC         time.Time         `json:"endUtc"`
	TimeZone       string            `json:"timeZone"`
	AllDay         bool              `json:"allDay"`
	RRule          string            `json:"rrule"`
	Exdates        []time.Time       `json:"exdates"`
	Status         string            `json:"status" enum:"confirmed,tentative"`
	Tags           []string          `json:"tags"`
	Owner          UserRef           `json:"owner"`
	Version        int64             `json:"version"`
	Permissions    authz.Permissions `json:"permissions"`
	Counts         EventCounts       `json:"counts"`
	CreatedAt      time.Time         `json:"createdAt"`
	UpdatedAt      time.Time         `json:"updatedAt"`
	DeletedAt      *time.Time        `json:"deletedAt,omitempty"`
	Occurrence     *time.Time        `json:"occurrence,omitempty"`
	Overridden     bool              `json:"overridden,omitempty"`
	// Signups summarizes the occurrence's roster. Live updates omit it, since it depends on the reader.
	Signups *SignupSummary `json:"signups,omitempty"`

	// DiscordHidden and DiscordChannelID are about the bot's posts.
	DiscordHidden    bool   `json:"discordHidden" doc:"The bot doesn't post the run on Discord"`
	DiscordChannelID string `json:"discordChannelId" doc:"The Discord channel to post it in; empty for the guild's usual one"`
}

// OverrideDTO describes one modified occurrence.
type OverrideDTO struct {
	ID             string     `json:"id"`
	RecurrenceID   time.Time  `json:"recurrenceId"`
	Cancelled      bool       `json:"cancelled"`
	Title          *string    `json:"title,omitempty"`
	Description    *string    `json:"description,omitempty"`
	Location       *string    `json:"location,omitempty"`
	Start          *string    `json:"start,omitempty"`
	End            *string    `json:"end,omitempty"`
	StartUTC       *time.Time `json:"startUtc,omitempty"`
	EndUTC         *time.Time `json:"endUtc,omitempty"`
	AllDay         *bool      `json:"allDay,omitempty"`
	Status         *string    `json:"status,omitempty"`
	RunType        *string    `json:"runType,omitempty"`
	InstanceID     *string    `json:"instanceId,omitempty"`
	LootSystem     *string    `json:"lootSystem,omitempty"`
	SoftReserveURL *string    `json:"softReserveUrl,omitempty"`
	PlannedBosses  *[]string  `json:"plannedBosses,omitempty"`
	Entrance       *string    `json:"entrance,omitempty"`
}

// EventDetail is a master event with its overrides and attachments.
type EventDetail struct {
	EventDTO
	Overrides   []OverrideDTO   `json:"overrides"`
	Attachments []AttachmentDTO `json:"attachments"`
	// Watching is whether the caller gets inbox items for this event.
	Watching bool `json:"watching"`
}

// EventInput is the body of create and update requests. Nil
// fields are left unchanged.
type EventInput struct {
	Title          *string   `json:"title,omitempty" maxLength:"200" doc:"Left empty, the run is named after its dungeon or raid"`
	RunType        *string   `json:"runType,omitempty" enum:"dungeon-5,dungeon-10,raid-10,raid-20,raid-40" doc:"Required when creating"`
	InstanceID     *string   `json:"instanceId,omitempty" maxLength:"64" doc:"Dungeon or raid that fits the run type; empty while undecided"`
	LootSystem     *string   `json:"lootSystem,omitempty" maxLength:"32" doc:"Loot system id; empty while undecided. New runs get the guild default when omitted"`
	SoftReserveURL *string   `json:"softReserveUrl,omitempty" maxLength:"500" doc:"Web link to the soft reserve sheet; empty for none. softres.it links are saved without their admin token. On a repeating run it applies to one night whatever the scope: the given occurrence, or else the first"`
	PlannedBosses  *[]string `json:"plannedBosses,omitempty" maxItems:"50" doc:"IDs of the raid bosses to go for; empty while undecided"`
	Entrance       *string   `json:"entrance,omitempty" maxLength:"64" doc:"ID of one of the instance's entrances; empty while undecided"`
	GuildRun       *bool     `json:"guildRun,omitempty" doc:"Admins only: make this repeating run one of the guild's default weekly runs"`
	Start          *string   `json:"start,omitempty" maxLength:"40"`
	End            *string   `json:"end,omitempty" maxLength:"40"`
	TimeZone       *string   `json:"timeZone,omitempty" maxLength:"64"`
	AllDay         *bool     `json:"allDay,omitempty"`
	RRule          *string   `json:"rrule,omitempty" maxLength:"500"`
	Location       *string   `json:"location,omitempty" maxLength:"1000"`
	Description    *string   `json:"description,omitempty" maxLength:"20000"`
	Tags           *[]string `json:"tags,omitempty" maxItems:"20"`
	Status         *string   `json:"status,omitempty" enum:"confirmed,tentative"`
	OwnerID        *string   `json:"ownerId,omitempty" maxLength:"36" doc:"Admins only: transfer ownership"`

	// These two apply to every night of a repeating run.
	DiscordHidden    *bool   `json:"discordHidden,omitempty" doc:"Keep the bot from posting the run on Discord"`
	DiscordChannelID *string `json:"discordChannelId,omitempty" maxLength:"20" doc:"One of the channels of /api/discord/channels; empty for the guild's usual one"`
}

func (in EventInput) empty() bool {
	return in.Title == nil && in.Start == nil && in.End == nil && in.TimeZone == nil && in.AllDay == nil &&
		in.RRule == nil && in.Location == nil && in.Description == nil && in.RunType == nil && in.InstanceID == nil && in.Tags == nil && in.Status == nil && in.OwnerID == nil && in.LootSystem == nil && in.SoftReserveURL == nil && in.PlannedBosses == nil && in.Entrance == nil && in.GuildRun == nil && in.DiscordHidden == nil && in.DiscordChannelID == nil
}

func authzEvent(e *store.Event) authz.Event {
	return authz.Event{OwnerID: e.OwnerID, Deleted: e.DeletedAt != nil}
}

// formatEventTime renders an instant as wall time in loc, or a date.
func formatEventTime(t time.Time, loc *time.Location, allDay bool) string {
	if allDay {
		return t.UTC().Format(dateLayout)
	}
	return t.In(loc).Format(wallLayout)
}

// parseEventTime accepts a date (all-day), an RFC 3339 instant, or a wall
// time in loc.
func parseEventTime(s string, loc *time.Location, allDay bool) (time.Time, error) {
	s = strings.TrimSpace(s)
	if allDay {
		d, err := time.ParseInLocation(dateLayout, s, time.UTC)
		if err != nil {
			return time.Time{}, errMsg("use a date like 2026-10-30 for all-day events")
		}
		return d, nil
	}
	if t, err := time.Parse(time.RFC3339, s); err == nil {
		return t.UTC().Truncate(time.Second), nil
	}
	for _, layout := range []string{wallLayout, "2006-01-02T15:04"} {
		if t, err := time.ParseInLocation(layout, s, loc); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, errMsg("use a date-time like 2026-10-30T19:00:00")
}

type errMsg string

func (e errMsg) Error() string { return string(e) }

// eventPatch is an EventInput resolved against the current event.
type eventPatch struct {
	title, runType, instanceID, lootSystem         *string
	softReserveURL, plannedBosses, entrance        *string
	description, location, status, timeZone, rrule *string
	start, end                                     *time.Time
	allDay, guildRun, discordHidden                *bool
	discordChannelID                               *string
	tags                                           *[]string
	ownerID                                        *string
}

// autoTitle is what a run is called when nobody named it.
func autoTitle(runType, instanceID string) string {
	if i, ok := wow.InstanceByID(instanceID); ok {
		return i.Name
	}
	t, _ := wow.RunTypeByID(runType)
	return t.Name
}

// resolveInput validates in against base (the event being changed, or a
// zero event when creating) and returns the resolved patch.
func (s *Service) resolveInput(db *gorm.DB, base *store.Event, in EventInput, creating bool) (*eventPatch, error) {
	var fe fieldErrors
	p := &eventPatch{}

	runType, instanceID := base.RunType, base.InstanceID
	if in.RunType != nil {
		runType, p.runType = *in.RunType, in.RunType
	}
	if in.InstanceID != nil {
		instanceID, p.instanceID = *in.InstanceID, in.InstanceID
	}
	if creating || in.RunType != nil || in.InstanceID != nil {
		rt, ok := wow.RunTypeByID(runType)
		if !ok {
			fe.add("runType", "choose a run type")
		} else if instanceID != "" {
			if inst, found := wow.InstanceByID(instanceID); !found {
				fe.add("instanceId", "unknown dungeon or raid")
			} else if !inst.Fits(rt) {
				fe.add("instanceId", "%s can't be run as %s", inst.Name, rt.Name)
			}
		}
	}

	inst, _ := wow.InstanceByID(instanceID)
	if in.PlannedBosses != nil {
		for _, b := range *in.PlannedBosses {
			if !inst.HasBoss(b) {
				fe.add("plannedBosses", "no boss %q at this destination", b)
				break
			}
		}
		p.plannedBosses = ptr(strings.Join(bossesOf(instanceID, *in.PlannedBosses), ","))
	}
	if in.Entrance != nil {
		if *in.Entrance != "" && !inst.HasEntrance(*in.Entrance) {
			fe.add("entrance", "choose one of the entrances of this destination")
		}
		p.entrance = in.Entrance
	}
	if instanceID != base.InstanceID {
		// What was planned for the old destination means nothing at the new one.
		if p.plannedBosses == nil {
			p.plannedBosses = ptr("")
		}
		if p.entrance == nil {
			p.entrance = ptr("")
		}
	}

	if in.LootSystem != nil {
		if !wow.ValidLootSystem(*in.LootSystem) {
			fe.add("lootSystem", "unknown loot system")
		}
		p.lootSystem = in.LootSystem
	}
	if in.SoftReserveURL != nil {
		link, ok := sheetLink(*in.SoftReserveURL)
		if !ok {
			fe.add("softReserveUrl", "enter a web link, like https://softres.it/raid/abc123")
		}
		p.softReserveURL = &link
	}
	if in.Description != nil {
		if utf8.RuneCountInString(*in.Description) > maxDescription {
			fe.add("description", "description is limited to %d characters", maxDescription)
		}
		p.description = in.Description
	}
	switch {
	case in.Title != nil && strings.TrimSpace(*in.Title) != "":
		t := strings.TrimSpace(*in.Title)
		if utf8.RuneCountInString(t) > maxTitle {
			fe.add("title", "title is limited to %d characters", maxTitle)
		}
		p.title = &t
	case creating || in.Title != nil, base.Title == autoTitle(base.RunType, base.InstanceID):
		// Unnamed runs follow their destination.
		if t := autoTitle(runType, instanceID); t != "" && t != base.Title {
			p.title = &t
		}
	}
	if in.Location != nil {
		l := strings.TrimSpace(*in.Location)
		if utf8.RuneCountInString(l) > maxLocation {
			fe.add("location", "location is limited to %d characters", maxLocation)
		}
		p.location = &l
	}
	if in.Status != nil {
		if *in.Status != store.StatusConfirmed && *in.Status != store.StatusTentative {
			fe.add("status", "status must be confirmed or tentative")
		}
		p.status = in.Status
	}

	allDay := base.AllDay
	if in.AllDay != nil {
		allDay = *in.AllDay
		p.allDay = in.AllDay
		if allDay {
			fe.add("allDay", "runs need a start time")
		}
	}
	tz := base.TimeZone
	if in.TimeZone != nil {
		tz = strings.TrimSpace(*in.TimeZone)
		p.timeZone = &tz
	}
	loc, err := loadLocation(tz)
	if err != nil {
		if creating && in.TimeZone == nil {
			fe.add("timeZone", "timeZone is required")
		} else {
			fe.add("timeZone", "unknown time zone")
		}
		loc = time.UTC
	}
	if creating && (in.Start == nil || in.End == nil) {
		fe.add("start", "start and end are required")
	}
	start, end := base.StartAt, base.EndAt
	if !creating && in.TimeZone != nil && in.Start == nil && in.End == nil && !allDay {
		// Changing only the zone keeps the wall-clock times.
		oldLoc := eventLoc(base)
		start = reinterpret(base.StartAt, oldLoc, loc)
		end = reinterpret(base.EndAt, oldLoc, loc)
	}
	if in.Start != nil {
		t, err := parseEventTime(*in.Start, loc, allDay)
		if err != nil {
			fe.add("start", "%v", err)
		}
		start = t
	}
	if in.End != nil {
		t, err := parseEventTime(*in.End, loc, allDay)
		if err != nil {
			fe.add("end", "%v", err)
		}
		end = t
	}
	if len(fe) == 0 {
		switch {
		case !end.After(start):
			fe.add("end", "end must be after start")
		case end.Sub(start) > maxEventLength:
			fe.add("end", "runs can last at most 24 hours")
		case start.Year() < 1900 || start.Year() > 2200:
			fe.add("start", "start must be between 1900 and 2200")
		}
	}
	if in.Start != nil || in.End != nil || p.timeZone != nil || p.allDay != nil {
		p.start, p.end = &start, &end
	}

	rr := base.RRule
	if in.RRule != nil {
		rr = *in.RRule
	}
	if len(fe) == 0 && (in.RRule != nil || (rr != "" && p.start != nil)) {
		norm, err := normalizeRRule(rr, start, map[bool]*time.Location{true: time.UTC, false: loc}[allDay])
		if err != nil {
			fe.add("rrule", "%v", err)
		}
		p.rrule = &norm
		rr = norm
	}
	if in.GuildRun != nil {
		if *in.GuildRun && rr == "" {
			fe.add("guildRun", "a default guild run must repeat")
		}
		p.guildRun = in.GuildRun
	}
	p.discordHidden, p.discordChannelID = in.DiscordHidden, in.DiscordChannelID
	if c := in.DiscordChannelID; c != nil && *c != base.DiscordChannelID && !s.validDiscordChannel(*c) {
		fe.add("discordChannelId", "%s", badDiscordChannel)
	}

	if in.Tags != nil {
		tags := uniq(*in.Tags)
		if len(tags) > maxTagsPerEvt {
			fe.add("tags", "at most %d tags", maxTagsPerEvt)
		} else if len(tags) > 0 {
			var n int64
			if err := db.Model(&store.Tag{}).Where("id IN ?", tags).Count(&n).Error; err != nil {
				return nil, err
			}
			if int(n) != len(tags) {
				fe.add("tags", "unknown tag")
			}
		}
		p.tags = &tags
	}
	if in.OwnerID != nil {
		var u store.User
		err := db.Where("id = ? AND active = ?", *in.OwnerID, true).Take(&u).Error
		switch {
		case isNotFound(err):
			fe.add("ownerId", "owner not found or inactive")
		case err != nil:
			return nil, err
		case u.Role == string(authz.Viewer):
			fe.add("ownerId", "owner must be a writer or admin")
		}
		p.ownerID = in.OwnerID
	}
	if err := fe.err(); err != nil {
		return nil, err
	}
	return p, nil
}

func reinterpret(t time.Time, from, to *time.Location) time.Time {
	w := t.In(from)
	return time.Date(w.Year(), w.Month(), w.Day(), w.Hour(), w.Minute(), w.Second(), 0, to).UTC()
}

// apply writes a resolved patch onto e and reports whether anything changed.
func (p *eventPatch) apply(e *store.Event) {
	set := func(dst *string, v *string) {
		if v != nil {
			*dst = *v
		}
	}
	set(&e.Title, p.title)
	set(&e.Description, p.description)
	set(&e.Location, p.location)
	set(&e.Status, p.status)
	set(&e.TimeZone, p.timeZone)
	set(&e.RRule, p.rrule)
	set(&e.OwnerID, p.ownerID)
	set(&e.RunType, p.runType)
	set(&e.InstanceID, p.instanceID)
	set(&e.LootSystem, p.lootSystem)
	set(&e.SoftReserveURL, p.softReserveURL)
	set(&e.PlannedBosses, p.plannedBosses)
	set(&e.Entrance, p.entrance)
	set(&e.DiscordChannelID, p.discordChannelID)
	if p.discordHidden != nil {
		e.DiscordHidden = *p.discordHidden
	}
	if p.guildRun != nil {
		e.GuildRun = *p.guildRun
	}
	// A run that no longer repeats isn't a weekly default any more.
	e.GuildRun = e.GuildRun && e.RRule != ""
	if p.allDay != nil {
		e.AllDay = *p.allDay
	}
	if p.start != nil {
		e.StartAt = *p.start
	}
	if p.end != nil {
		e.EndAt = *p.end
	}
}

// eventSnapshot is what the activity log stores for an event.
type eventSnapshot struct {
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	Location       string    `json:"location"`
	Start          time.Time `json:"startUtc"`
	End            time.Time `json:"endUtc"`
	TimeZone       string    `json:"timeZone"`
	AllDay         bool      `json:"allDay"`
	RRule          string    `json:"rrule"`
	Status         string    `json:"status"`
	Tags           []string  `json:"tags"`
	RunType        string    `json:"runType"`
	InstanceID     string    `json:"instanceId"`
	LootSystem     string    `json:"lootSystem"`
	SoftReserveURL string    `json:"softReserveUrl"`
	PlannedBosses  []string  `json:"plannedBosses"`
	Entrance       string    `json:"entrance"`
	GuildRun       bool      `json:"guildRun"`
	DiscordHidden  bool      `json:"discordHidden"`
	DiscordChannel string    `json:"discordChannelId"`
	OwnerID        string    `json:"ownerId"`
	Version        int64     `json:"version"`
}

func snapshot(e *store.Event, tags []string) eventSnapshot {
	return eventSnapshot{Title: e.Title, Description: e.Description, Location: e.Location, Start: e.StartAt, End: e.EndAt,
		TimeZone: e.TimeZone, AllDay: e.AllDay, RRule: e.RRule, Status: e.Status, Tags: tags, RunType: e.RunType, InstanceID: e.InstanceID, LootSystem: e.LootSystem, SoftReserveURL: e.SoftReserveURL,
		PlannedBosses: bossesOf(e.InstanceID, strings.Split(e.PlannedBosses, ",")), Entrance: e.Entrance, GuildRun: e.GuildRun, OwnerID: e.OwnerID, Version: e.Version,
		DiscordHidden: e.DiscordHidden, DiscordChannel: e.DiscordChannelID}
}

func (s *Service) loadEvent(db *gorm.DB, id string, includeDeleted bool) (*store.Event, error) {
	var e store.Event
	q := db.Where("id = ?", id)
	if !includeDeleted {
		q = q.Where("deleted_at IS NULL")
	}
	if err := q.Take(&e).Error; err != nil {
		if isNotFound(err) {
			return nil, notFound("event")
		}
		return nil, err
	}
	return &e, nil
}

func eventTags(db *gorm.DB, ids []string) (map[string][]string, error) {
	out := map[string][]string{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []store.EventTag
	if err := db.Where("event_id IN ?", ids).Order("event_id, position").Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.EventID] = append(out[r.EventID], r.TagID)
	}
	return out, nil
}

func setEventTags(db *gorm.DB, eventID string, tags []string) error {
	if err := db.Where("event_id = ?", eventID).Delete(&store.EventTag{}).Error; err != nil {
		return err
	}
	for i, t := range tags {
		if err := db.Create(&store.EventTag{EventID: eventID, TagID: t, Position: i}).Error; err != nil {
			return err
		}
	}
	return nil
}

type countRow struct {
	EventID string
	N       int64
}

func countBy(db *gorm.DB, model any, where string, ids []string, args ...any) (map[string]int64, error) {
	out := map[string]int64{}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []countRow
	q := db.Model(model).Select("event_id, COUNT(*) AS n").Where("event_id IN ?", ids)
	if where != "" {
		q = q.Where(where, args...)
	}
	if err := q.Group("event_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, r := range rows {
		out[r.EventID] = r.N
	}
	return out, nil
}

// eventDTOs builds DTOs for masters with batched lookups.
func (s *Service) eventDTOs(db *gorm.DB, actor authz.Actor, evs []store.Event) ([]EventDTO, error) {
	ids := make([]string, len(evs))
	owners := make([]string, len(evs))
	for i := range evs {
		ids[i], owners[i] = evs[i].ID, evs[i].OwnerID
	}
	refs, err := userRefs(db, owners)
	if err != nil {
		return nil, err
	}
	tags, err := eventTags(db, ids)
	if err != nil {
		return nil, err
	}
	comments, err := countBy(db, &store.Comment{}, "deleted_at IS NULL", ids)
	if err != nil {
		return nil, err
	}
	atts, err := countBy(db, &store.Attachment{}, "deleted_at IS NULL AND comment_id IS NULL AND scan_status IN ?", ids, []string{store.ScanClean, store.ScanSkipped})
	if err != nil {
		return nil, err
	}
	out := make([]EventDTO, len(evs))
	for i := range evs {
		e := &evs[i]
		loc := eventLoc(e)
		t := tags[e.ID]
		if t == nil {
			t = []string{}
		}
		out[i] = EventDTO{
			ID: e.ID, Title: e.Title, Description: e.Description, Location: e.Location,
			RunType: e.RunType, InstanceID: e.InstanceID, LootSystem: e.LootSystem, SoftReserveURL: e.SoftReserveURL, GuildRun: e.GuildRun,
			PlannedBosses: bossesOf(e.InstanceID, strings.Split(e.PlannedBosses, ",")), Entrance: e.Entrance,
			DiscordHidden: e.DiscordHidden, DiscordChannelID: e.DiscordChannelID,
			Start: formatEventTime(e.StartAt, loc, e.AllDay), End: formatEventTime(e.EndAt, loc, e.AllDay),
			StartUTC: e.StartAt.UTC(), EndUTC: e.EndAt.UTC(), TimeZone: e.TimeZone, AllDay: e.AllDay,
			RRule: e.RRule, Exdates: exdates(e), Status: e.Status, Tags: t, Owner: refs[e.OwnerID],
			Version: e.Version, Permissions: authz.EventPermissions(actor, authzEvent(e)),
			Counts:    EventCounts{Comments: comments[e.ID], Attachments: atts[e.ID]},
			CreatedAt: e.CreatedAt, UpdatedAt: e.UpdatedAt, DeletedAt: e.DeletedAt,
		}
		if out[i].Owner.ID == "" {
			out[i].Owner = UserRef{ID: e.OwnerID}
		}
	}
	return out, nil
}

func (s *Service) eventDTO(db *gorm.DB, actor authz.Actor, e *store.Event) (*EventDTO, error) {
	dtos, err := s.eventDTOs(db, actor, []store.Event{*e})
	if err != nil {
		return nil, err
	}
	return &dtos[0], nil
}

// ListQuery filters the range list.
type ListQuery struct {
	From, To time.Time
	Tags     []string
	Types    []string
	Owners   []string
	Q        string
}

// likeEscape escapes LIKE wildcards with '!' (portable across dialects).
func likeEscape(s string) string {
	r := strings.NewReplacer("!", "!!", "%", "!%", "_", "!_")
	return "%" + r.Replace(strings.ToLower(s)) + "%"
}

// ListEvents returns every occurrence overlapping [From, To), with
// recurrences expanded server-side.
func (s *Service) ListEvents(ctx context.Context, actor authz.Actor, q ListQuery) ([]EventDTO, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	out, err := s.listOccurrences(ctx, actor, q)
	if err != nil {
		return nil, err
	}
	return out, s.addSignupSummaries(s.DB.R.WithContext(ctx), actor, out)
}

// listOccurrences is ListEvents without the permission check. Callers must
// have authorized the reader or strip the result (see PublicRuns).
func (s *Service) listOccurrences(ctx context.Context, actor authz.Actor, q ListQuery) ([]EventDTO, error) {
	if !q.To.After(q.From) {
		return nil, invalidField("to", "to must be after from")
	}
	if q.To.Sub(q.From) > maxRangeDays*24*time.Hour {
		return nil, invalidField("to", "range is limited to %d days", maxRangeDays)
	}
	from, to := q.From.UTC(), q.To.UTC()
	db := s.DB.R.WithContext(ctx)
	tx := db.Model(&store.Event{}).
		Where("deleted_at IS NULL AND start_at < ?", to).
		Where("(rrule = '' AND (end_at > ? OR start_at >= ?)) OR (rrule <> '' AND (series_end_at IS NULL OR series_end_at > ?))", from, from, from)
	if len(q.Owners) > 0 {
		tx = tx.Where("owner_id IN ?", q.Owners)
	}
	if len(q.Tags) > 0 {
		tx = tx.Where("id IN (?)", db.Model(&store.EventTag{}).Select("event_id").Where("tag_id IN ?", q.Tags))
	}
	if len(q.Types) > 0 {
		// A series matches through its own type or an occurrence's; occurrences are filtered after expansion.
		tx = tx.Where("(run_type IN ? OR id IN (?))", q.Types,
			db.Model(&store.EventOverride{}).Select("event_id").Where("run_type IN ?", q.Types))
	}
	if term := strings.TrimSpace(q.Q); term != "" {
		if utf8.RuneCountInString(term) > 200 {
			return nil, invalidField("q", "search is limited to 200 characters")
		}
		pat := likeEscape(term)
		lower := strings.ToLower(term)
		places := wow.InstancesMatching(func(name string) bool { return strings.Contains(strings.ToLower(name), lower) })
		cond := db.Where("LOWER(title) LIKE ? ESCAPE '!' OR LOWER(description) LIKE ? ESCAPE '!' OR LOWER(location) LIKE ? ESCAPE '!'", pat, pat, pat)
		if len(places) > 0 {
			cond = cond.Or("instance_id IN ?", places)
		}
		tx = tx.Where(cond)
	}
	var masters []store.Event
	if err := tx.Order("start_at, id").Limit(maxListMasters).Find(&masters).Error; err != nil {
		return nil, err
	}
	var recurringIDs []string
	for _, m := range masters {
		if m.RRule != "" {
			recurringIDs = append(recurringIDs, m.ID)
		}
	}
	overrides := map[string][]store.EventOverride{}
	if len(recurringIDs) > 0 {
		var rows []store.EventOverride
		if err := db.Where("event_id IN ?", recurringIDs).Find(&rows).Error; err != nil {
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
	wanted := map[string]bool{}
	for _, id := range q.Types {
		wanted[id] = true
	}
	out := make([]EventDTO, 0, len(masters))
	for i := range masters {
		m := &masters[i]
		occs, err := expand(m, overrides[m.ID], from, to)
		if err != nil {
			s.Log.WarnContext(ctx, "skipping event with invalid recurrence", "event", m.ID, "err", err)
			continue
		}
		for _, o := range occs {
			d := occurrenceDTO(dtos[i], m, o)
			if len(wanted) > 0 && !wanted[d.RunType] {
				continue
			}
			out = append(out, d)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].StartUTC.Before(out[j].StartUTC) })
	return out, nil
}

// occurrenceDTO builds one occurrence's DTO from its master.
func occurrenceDTO(master EventDTO, e *store.Event, o Occurrence) EventDTO {
	d := master
	loc := eventLoc(e)
	allDay := e.AllDay
	if o.RecurrenceID != nil {
		d.SoftReserveURL = nightLink(e, *o.RecurrenceID, o.Override)
	}
	if ov := o.Override; ov != nil {
		d.Overridden = changesNight(ov)
		if ov.Title != nil {
			d.Title = *ov.Title
		}
		if ov.Description != nil {
			d.Description = *ov.Description
		}
		if ov.Location != nil {
			d.Location = *ov.Location
		}
		if ov.Status != nil {
			d.Status = *ov.Status
		}
		if ov.RunType != nil {
			d.RunType = *ov.RunType
		}
		if ov.InstanceID != nil {
			d.InstanceID = *ov.InstanceID
		}
		if ov.PlannedBosses != nil {
			d.PlannedBosses = strings.Split(*ov.PlannedBosses, ",")
		}
		d.PlannedBosses = bossesOf(d.InstanceID, d.PlannedBosses)
		if ov.Entrance != nil {
			d.Entrance = *ov.Entrance
		}
		if ov.LootSystem != nil {
			d.LootSystem = *ov.LootSystem
		}
		if ov.AllDay != nil {
			allDay = *ov.AllDay
			d.AllDay = allDay
		}
	}
	d.Start, d.End = formatEventTime(o.Start, loc, allDay), formatEventTime(o.End, loc, allDay)
	d.StartUTC, d.EndUTC = o.Start, o.End
	d.Occurrence = o.RecurrenceID
	return d
}

// GetEvent returns one master with overrides and visible attachments.
// Deleted events are visible to admins only (trash).
func (s *Service) GetEvent(ctx context.Context, actor authz.Actor, id string) (*EventDetail, error) {
	if !authz.CanView(actor) {
		return nil, forbidden("not allowed")
	}
	db := s.DB.R.WithContext(ctx)
	e, err := s.loadEvent(db, id, authz.CanAdminister(actor))
	if err != nil {
		return nil, err
	}
	return s.eventDetail(db, actor, e)
}

func (s *Service) eventDetail(db *gorm.DB, actor authz.Actor, e *store.Event) (*EventDetail, error) {
	dto, err := s.eventDTO(db, actor, e)
	if err != nil {
		return nil, err
	}
	var ovs []store.EventOverride
	if err := db.Where("event_id = ?", e.ID).Order("recurrence_id").Find(&ovs).Error; err != nil {
		return nil, err
	}
	loc := eventLoc(e)
	ovDTOs := make([]OverrideDTO, len(ovs))
	for i, o := range ovs {
		allDay := e.AllDay
		if o.AllDay != nil {
			allDay = *o.AllDay
		}
		d := OverrideDTO{ID: o.ID, RecurrenceID: o.RecurrenceID.UTC(), Cancelled: o.Cancelled, Title: o.Title, Description: o.Description,
			Location: o.Location, AllDay: o.AllDay, Status: o.Status, StartUTC: o.StartAt, EndUTC: o.EndAt, RunType: o.RunType, InstanceID: o.InstanceID, LootSystem: o.LootSystem, SoftReserveURL: o.SoftReserveURL, Entrance: o.Entrance}
		if o.PlannedBosses != nil {
			instanceID := e.InstanceID
			if o.InstanceID != nil {
				instanceID = *o.InstanceID
			}
			d.PlannedBosses = ptr(bossesOf(instanceID, strings.Split(*o.PlannedBosses, ",")))
		}
		if o.StartAt != nil {
			d.Start = ptr(formatEventTime(*o.StartAt, loc, allDay))
		}
		if o.EndAt != nil {
			d.End = ptr(formatEventTime(*o.EndAt, loc, allDay))
		}
		ovDTOs[i] = d
	}
	atts, err := s.listAttachments(db, actor, e, "comment_id IS NULL")
	if err != nil {
		return nil, err
	}
	watching, err := s.isWatching(db, actor.ID, e.ID)
	if err != nil {
		return nil, err
	}
	return &EventDetail{EventDTO: *dto, Overrides: ovDTOs, Attachments: atts, Watching: watching}, nil
}

// CreateEvent creates an event owned by the caller.
func (s *Service) CreateEvent(ctx context.Context, actor authz.Actor, in EventInput) (*EventDTO, error) {
	if !authz.CanCreateEvent(actor) {
		return nil, forbidden("only writers and admins can create events")
	}
	if in.OwnerID != nil && !authz.CanTransferOwnership(actor) {
		return nil, forbidden("only admins can set the owner")
	}
	if in.GuildRun != nil && !authz.CanAdminister(actor) {
		return nil, forbidden("only admins can set up default guild runs")
	}
	var out *EventDTO
	err := s.write(ctx, actor, func(tx *Tx) (err error) {
		out, err = s.createEventTx(tx, actor, in)
		return err
	})
	return out, err
}

// createEventTx creates one event inside tx.
func (s *Service) createEventTx(tx *Tx, actor authz.Actor, in EventInput) (*EventDTO, error) {
	if in.LootSystem == nil {
		st, err := s.loadSettings(tx.db)
		if err != nil {
			return nil, err
		}
		in.LootSystem = &st.DefaultLootSystem
	}
	base := &store.Event{Status: store.StatusConfirmed}
	p, err := s.resolveInput(tx.db, base, in, true)
	if err != nil {
		return nil, err
	}
	e := store.Event{ID: store.NewID(), OwnerID: actor.ID, Status: store.StatusConfirmed, Version: 1, ExdatesJSON: "[]", CreatedAt: tx.now, UpdatedAt: tx.now}
	p.apply(&e)
	if e.SeriesEndAt, err = seriesEnd(&e); err != nil {
		return nil, invalidField("rrule", "%v", err)
	}
	if err := oneGuildRun(tx.db, &e, in.GuildRun); err != nil {
		return nil, err
	}
	if err := tx.db.Create(&e).Error; err != nil {
		return nil, err
	}
	var tags []string
	if p.tags != nil {
		tags = *p.tags
		if err := setEventTags(tx.db, e.ID, tags); err != nil {
			return nil, err
		}
	}
	if err := tx.addWatch(e.OwnerID, e.ID); err != nil {
		return nil, err
	}
	if err := tx.record("event.created", "event", e.ID, &e.ID, nil, snapshot(&e, tags)); err != nil {
		return nil, err
	}
	out, err := s.eventDTO(tx.db, actor, &e)
	if err != nil {
		return nil, err
	}
	return out, tx.emit("event.created", e.ID, e.Version, out, "")
}

// Scope selects which occurrences of a recurring event a change affects.
type Scope string

const (
	ScopeAll       Scope = "all"
	ScopeThis      Scope = "this"
	ScopeFollowing Scope = "following"
)

func parseScope(s string) (Scope, error) {
	switch Scope(s) {
	case "", ScopeAll:
		return ScopeAll, nil
	case ScopeThis, ScopeFollowing:
		return Scope(s), nil
	}
	return "", invalidField("scope", "scope must be this, following or all")
}

// checkEditable loads an event for editing and enforces authz and If-Match.
func (s *Service) checkEditable(tx *Tx, id string, ifMatch *int64) (*store.Event, error) {
	e, err := s.loadEvent(tx.db, id, false)
	if err != nil {
		return nil, err
	}
	if !authz.CanEditEvent(tx.actor, authzEvent(e)) {
		return nil, forbidden("only the raid leader or an admin can change this run")
	}
	if ifMatch != nil && e.Version != *ifMatch {
		cur, err := s.eventDTO(tx.db, tx.actor, e)
		if err != nil {
			return nil, err
		}
		return nil, conflict("the event was changed by someone else", cur)
	}
	return e, nil
}

// UpdateEvent applies a change. ifMatch is required. For recurring events,
// scope selects this occurrence, this and following, or all; occurrence is
// the original start (RECURRENCE-ID) of the occurrence being edited.
func (s *Service) UpdateEvent(ctx context.Context, actor authz.Actor, id string, ifMatch *int64, scope string, occurrence *time.Time, in EventInput) (*EventDTO, error) {
	sc, err := parseScope(scope)
	if err != nil {
		return nil, err
	}
	if in.OwnerID != nil && !authz.CanTransferOwnership(actor) {
		return nil, forbidden("only admins can change the owner")
	}
	if in.GuildRun != nil && !authz.CanAdminister(actor) {
		return nil, forbidden("only admins can set up default guild runs")
	}
	if in.empty() {
		return nil, invalid("nothing to change")
	}
	var out *EventDTO
	err = s.write(ctx, actor, func(tx *Tx) error {
		e, err := s.checkEditable(tx, id, ifMatch)
		if err != nil {
			return err
		}
		if ifMatch == nil {
			return &Error{Kind: KindPrecondition, Msg: "If-Match with the event version is required"}
		}
		out, err = s.applyUpdate(tx, e, sc, occurrence, in, "event.updated")
		return err
	})
	return out, err
}

// applyUpdate performs an authorized update inside tx.
func (s *Service) applyUpdate(tx *Tx, e *store.Event, sc Scope, occurrence *time.Time, in EventInput, action string) (*EventDTO, error) {
	if e.RRule == "" {
		sc, occurrence = ScopeAll, nil
	}
	if sc != ScopeAll && occurrence == nil {
		return nil, invalidField("occurrence", "occurrence is required for scope %s", sc)
	}
	if occurrence != nil {
		t := occurrence.UTC().Truncate(time.Second)
		occurrence = &t
		if !isEventOccurrence(e, t) {
			return nil, invalidField("occurrence", "not an occurrence of this event")
		}
	}
	if sc == ScopeFollowing && occurrence.Equal(e.StartAt) {
		sc = ScopeAll
	}
	var out *EventDTO
	var err error
	switch sc {
	case ScopeThis:
		out, err = s.updateOccurrence(tx, e, *occurrence, in)
	case ScopeFollowing:
		out, err = s.splitAndUpdate(tx, e, *occurrence, in)
	default:
		out, err = s.updateSeries(tx, e, occurrence, in, action)
	}
	if err != nil {
		return nil, err
	}
	if in.OwnerID != nil {
		if err := tx.addWatch(*in.OwnerID, out.ID); err != nil {
			return nil, err
		}
	}
	return out, s.notifyWatchers(tx, e.ID, kindWatchUpdated)
}

func (s *Service) updateSeries(tx *Tx, e *store.Event, occurrence *time.Time, in EventInput, action string) (*EventDTO, error) {
	tagMap, err := eventTags(tx.db, []string{e.ID})
	if err != nil {
		return nil, err
	}
	before := snapshot(e, tagMap[e.ID])

	var shift time.Duration
	if occurrence != nil && (in.Start != nil || in.End != nil) {
		// The client moved one occurrence and chose "all events": shift the
		// series by the same amount.
		occStart, occEnd := *occurrence, occurrence.Add(e.EndAt.Sub(e.StartAt))
		var ov store.EventOverride
		if err := tx.db.Where("event_id = ? AND recurrence_id = ?", e.ID, *occurrence).Take(&ov).Error; err == nil {
			if ov.StartAt != nil {
				occStart = *ov.StartAt
			}
			if ov.EndAt != nil {
				occEnd = *ov.EndAt
			}
		}
		probe := *e
		probe.StartAt, probe.EndAt = occStart, occEnd
		p, err := s.resolveInput(tx.db, &probe, EventInput{Start: in.Start, End: in.End, TimeZone: in.TimeZone, RRule: ptr("")}, false)
		if err != nil {
			return nil, err
		}
		shift = p.start.Sub(occStart)
		newStart := e.StartAt.Add(shift)
		newEnd := newStart.Add(p.end.Sub(*p.start))
		in.Start, in.End = ptr(newStart.Format(time.RFC3339)), ptr(newEnd.Format(time.RFC3339))
		if allDay := e.AllDay; (in.AllDay != nil && *in.AllDay) || (in.AllDay == nil && allDay) {
			in.Start, in.End = ptr(newStart.Format(dateLayout)), ptr(newEnd.Format(dateLayout))
		}
	} else if in.Start != nil && e.RRule != "" {
		if t, err := parseEventTime(*in.Start, eventLoc(e), e.AllDay && (in.AllDay == nil || *in.AllDay)); err == nil {
			shift = t.Sub(e.StartAt)
		}
	}
	if shift != 0 && e.RRule != "" && in.RRule == nil {
		// Moving the series to another day must move its day rules too,
		// or a weekly BYDAY=FR series dragged to Saturday stays on Fridays.
		loc := eventLoc(e)
		if days := dayDiff(e.StartAt.In(loc), e.StartAt.Add(shift).In(loc)); days != 0 {
			if rr, err := shiftRuleDays(e.RRule, days); err == nil {
				in.RRule = &rr
			}
		}
	}
	p, err := s.resolveInput(tx.db, e, in, false)
	if err != nil {
		return nil, err
	}
	wasRecurring := e.RRule != ""
	var nightsLink *string
	if wasRecurring && occurrence != nil && (in.RRule == nil || *in.RRule != "") {
		nightsLink, p.softReserveURL = p.softReserveURL, nil
	}
	p.apply(e)
	if shift != 0 && e.RRule != "" {
		// Keep exceptions attached to their (moved) occurrences.
		ex := exdates(e)
		for i := range ex {
			ex[i] = ex[i].Add(shift)
		}
		setExdates(e, ex)
		var ovs []store.EventOverride
		if err := tx.db.Where("event_id = ?", e.ID).Order(shiftOrder("recurrence_id", shift)).Find(&ovs).Error; err != nil {
			return nil, err
		}
		for _, o := range ovs {
			if err := tx.db.Model(&store.EventOverride{}).Where("id = ?", o.ID).Update("recurrence_id", o.RecurrenceID.Add(shift)).Error; err != nil {
				return nil, err
			}
		}
	}
	if nightsLink != nil {
		if err := tx.setNightLink(e.ID, occurrence.Add(shift), nightsLink); err != nil {
			return nil, err
		}
	}
	if err := tx.moveSignups(e, wasRecurring, shift); err != nil {
		return nil, err
	}
	if e.SeriesEndAt, err = seriesEnd(e); err != nil {
		return nil, invalidField("rrule", "%v", err)
	}
	if e.RRule == "" {
		// No longer recurring: exceptions are meaningless.
		setExdates(e, nil)
		if err := tx.db.Where("event_id = ?", e.ID).Delete(&store.EventOverride{}).Error; err != nil {
			return nil, err
		}
	}
	if err := oneGuildRun(tx.db, e, in.GuildRun); err != nil {
		return nil, err
	}
	e.Version++
	e.UpdatedAt = tx.now
	if err := tx.db.Save(e).Error; err != nil {
		return nil, err
	}
	tags := before.Tags
	if p.tags != nil {
		tags = *p.tags
		if err := setEventTags(tx.db, e.ID, tags); err != nil {
			return nil, err
		}
	}
	if err := tx.record(action, "event", e.ID, &e.ID, before, snapshot(e, tags)); err != nil {
		return nil, err
	}
	dto, err := s.eventDTO(tx.db, tx.actor, e)
	if err != nil {
		return nil, err
	}
	return dto, tx.emit("event.updated", e.ID, e.Version, dto, "")
}

func (s *Service) updateOccurrence(tx *Tx, e *store.Event, rid time.Time, in EventInput) (*EventDTO, error) {
	if in.TimeZone != nil || in.RRule != nil || in.Tags != nil || in.OwnerID != nil || in.AllDay != nil || in.GuildRun != nil || in.DiscordHidden != nil || in.DiscordChannelID != nil {
		return nil, invalid("a single occurrence can change only title, run type, instance, entrance, planned bosses, loot system, soft reserve sheet, description, location, status, start and end")
	}
	var ov store.EventOverride
	err := tx.db.Where("event_id = ? AND recurrence_id = ?", e.ID, rid).Take(&ov).Error
	isNew := isNotFound(err)
	if err != nil && !isNew {
		return nil, err
	}
	before := ov
	probe := *e
	probe.RRule = ""
	probe.StartAt, probe.EndAt = rid, rid.Add(e.EndAt.Sub(e.StartAt))
	if ov.StartAt != nil {
		probe.StartAt = *ov.StartAt
	}
	if ov.EndAt != nil {
		probe.EndAt = *ov.EndAt
	}
	// Validate against what this occurrence is now, not against the master.
	if ov.Title != nil {
		probe.Title = *ov.Title
	}
	if ov.RunType != nil {
		probe.RunType = *ov.RunType
	}
	if ov.InstanceID != nil {
		probe.InstanceID = *ov.InstanceID
	}
	p, err := s.resolveInput(tx.db, &probe, in, false)
	if err != nil {
		return nil, err
	}
	if isNew {
		ov = store.EventOverride{ID: store.NewID(), EventID: e.ID, RecurrenceID: rid, CreatedAt: tx.now}
	}
	if p.description != nil {
		ov.Description = p.description
	}
	if p.location != nil {
		ov.Location = p.location
	}
	if p.status != nil {
		ov.Status = p.status
	}
	if p.start != nil {
		ov.StartAt, ov.EndAt = p.start, p.end
	}
	if p.runType != nil {
		ov.RunType = p.runType
	}
	if p.instanceID != nil {
		ov.InstanceID = p.instanceID
	}
	if p.lootSystem != nil {
		ov.LootSystem = p.lootSystem
	}
	if p.softReserveURL != nil {
		ov.SoftReserveURL = p.softReserveURL
	}
	if p.plannedBosses != nil {
		ov.PlannedBosses = p.plannedBosses
	}
	if p.entrance != nil {
		ov.Entrance = p.entrance
	}
	if p.title != nil {
		ov.Title = p.title
	}
	ov.UpdatedAt = tx.now
	if err := tx.db.Save(&ov).Error; err != nil {
		return nil, err
	}
	e.Version++
	e.UpdatedAt = tx.now
	if err := tx.db.Model(&store.Event{}).Where("id = ?", e.ID).Updates(map[string]any{"version": e.Version, "updated_at": e.UpdatedAt}).Error; err != nil {
		return nil, err
	}
	var beforeAny any
	if !isNew {
		beforeAny = before
	}
	if err := tx.record("event.occurrence_updated", "event", e.ID, &e.ID, beforeAny, ov); err != nil {
		return nil, err
	}
	dto, err := s.eventDTO(tx.db, tx.actor, e)
	if err != nil {
		return nil, err
	}
	return dto, tx.emit("event.updated", e.ID, e.Version, dto, "")
}

// splitAndUpdate ends the series before rid and starts a new series at rid
// with the change applied (RFC 5545 "this and following").
func (s *Service) splitAndUpdate(tx *Tx, e *store.Event, rid time.Time, in EventInput) (*EventDTO, error) {
	head, tail, err := splitRule(e, rid)
	if err != nil {
		return nil, invalidField("occurrence", "%v", err)
	}
	tagMap, err := eventTags(tx.db, []string{e.ID})
	if err != nil {
		return nil, err
	}
	tags := tagMap[e.ID]
	beforeMaster := snapshot(e, tags)

	n := *e
	n.ID = store.NewID()
	n.StartAt, n.EndAt = rid, rid.Add(e.EndAt.Sub(e.StartAt))
	n.RRule = tail
	n.SoftReserveURL = "" // that was the first night's of the old series
	n.Version = 1
	n.CreatedAt, n.UpdatedAt = tx.now, tx.now
	var keep, move []time.Time
	for _, t := range exdates(e) {
		if t.Before(rid) {
			keep = append(keep, t)
		} else {
			move = append(move, t)
		}
	}
	setExdates(&n, move)
	if in.Start != nil && in.RRule == nil {
		// Moving the first occurrence of the new series moves the series.
		if t, err := parseEventTime(*in.Start, eventLoc(e), e.AllDay && (in.AllDay == nil || *in.AllDay)); err == nil {
			shift := t.Sub(rid)
			for i := range move {
				move[i] = move[i].Add(shift)
			}
			setExdates(&n, move)
			loc := eventLoc(e)
			if days := dayDiff(rid.In(loc), t.In(loc)); days != 0 {
				if rr, err := shiftRuleDays(tail, days); err == nil {
					in.RRule = &rr
				}
			}
		}
	}
	p, err := s.resolveInput(tx.db, &n, in, false)
	if err != nil {
		return nil, err
	}
	p.apply(&n)
	if n.SeriesEndAt, err = seriesEnd(&n); err != nil {
		return nil, invalidField("rrule", "%v", err)
	}
	if err := oneGuildRun(tx.db, &n, in.GuildRun, e.ID); err != nil {
		return nil, err
	}
	if err := tx.db.Create(&n).Error; err != nil {
		return nil, err
	}
	newTags := tags
	if p.tags != nil {
		newTags = *p.tags
	}
	if err := setEventTags(tx.db, n.ID, newTags); err != nil {
		return nil, err
	}
	// Overrides from the split point on belong to the new series.
	shift := n.StartAt.Sub(rid)
	var ovs []store.EventOverride
	if err := tx.db.Where("event_id = ? AND recurrence_id >= ?", e.ID, rid).Find(&ovs).Error; err != nil {
		return nil, err
	}
	for _, o := range ovs {
		if err := tx.db.Model(&store.EventOverride{}).Where("id = ?", o.ID).
			Updates(map[string]any{"event_id": n.ID, "recurrence_id": o.RecurrenceID.Add(shift)}).Error; err != nil {
			return nil, err
		}
	}

	if p.softReserveURL != nil {
		if err := tx.setNightLink(n.ID, n.StartAt, p.softReserveURL); err != nil {
			return nil, err
		}
	}

	if err := tx.db.Model(&store.Signup{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.RunKill{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.RunClosing{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.RunStart{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.RunCancellation{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.RunComp{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.db.Model(&store.DiscordPost{}).Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Update("event_id", n.ID).Error; err != nil {
		return nil, err
	}
	if err := tx.moveSignups(&n, true, shift); err != nil {
		return nil, err
	}
	if err := tx.copyWatches(e.ID, n.ID); err != nil {
		return nil, err
	}

	e.RRule = head
	setExdates(e, keep)
	if e.SeriesEndAt, err = seriesEnd(e); err != nil {
		return nil, err
	}
	e.Version++
	e.UpdatedAt = tx.now
	if err := tx.db.Save(e).Error; err != nil {
		return nil, err
	}
	if err := tx.record("event.updated", "event", e.ID, &e.ID, beforeMaster, snapshot(e, tags)); err != nil {
		return nil, err
	}
	if err := tx.record("event.created", "event", n.ID, &n.ID, nil, map[string]any{"splitFrom": e.ID, "event": snapshot(&n, newTags)}); err != nil {
		return nil, err
	}
	masterDTO, err := s.eventDTO(tx.db, tx.actor, e)
	if err != nil {
		return nil, err
	}
	if err := tx.emit("event.updated", e.ID, e.Version, masterDTO, ""); err != nil {
		return nil, err
	}
	dto, err := s.eventDTO(tx.db, tx.actor, &n)
	if err != nil {
		return nil, err
	}
	return dto, tx.emit("event.created", n.ID, n.Version, dto, "")
}

// DeleteEvent soft-deletes an event, or removes occurrences of a recurring
// one. ifMatch is optional for deletes.
func (s *Service) DeleteEvent(ctx context.Context, actor authz.Actor, id string, ifMatch *int64, scope string, occurrence *time.Time) error {
	sc, err := parseScope(scope)
	if err != nil {
		return err
	}
	return s.write(ctx, actor, func(tx *Tx) error {
		e, err := s.checkEditable(tx, id, ifMatch)
		if err != nil {
			return err
		}
		return s.applyDelete(tx, e, sc, occurrence, "event.deleted")
	})
}

func (s *Service) applyDelete(tx *Tx, e *store.Event, sc Scope, occurrence *time.Time, action string) error {
	if e.RRule == "" {
		sc = ScopeAll
	}
	if sc != ScopeAll {
		if occurrence == nil {
			return invalidField("occurrence", "occurrence is required for scope %s", sc)
		}
		rid := occurrence.UTC().Truncate(time.Second)
		if !isEventOccurrence(e, rid) {
			return invalidField("occurrence", "not an occurrence of this event")
		}
		if sc == ScopeFollowing && rid.Equal(e.StartAt) {
			sc = ScopeAll
		} else {
			return s.deleteOccurrences(tx, e, sc, rid)
		}
	}
	tagMap, err := eventTags(tx.db, []string{e.ID})
	if err != nil {
		return err
	}
	before := snapshot(e, tagMap[e.ID])
	now := tx.now
	e.DeletedAt = &now
	actorID := tx.actor.ID
	e.DeletedByID = &actorID
	e.Version++
	e.UpdatedAt = now
	if err := tx.db.Save(e).Error; err != nil {
		return err
	}
	if err := tx.record(action, "event", e.ID, &e.ID, before, nil); err != nil {
		return err
	}
	if err := s.notifyWatchers(tx, e.ID, kindWatchDeleted); err != nil {
		return err
	}
	return tx.emit("event.deleted", e.ID, e.Version, map[string]string{"id": e.ID}, "")
}

func (s *Service) deleteOccurrences(tx *Tx, e *store.Event, sc Scope, rid time.Time) error {
	before := map[string]any{"rrule": e.RRule, "exdates": exdates(e)}
	if sc == ScopeThis {
		setExdates(e, append(exdates(e), rid))
		if err := tx.db.Where("event_id = ? AND recurrence_id = ?", e.ID, rid).Delete(&store.EventOverride{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.Signup{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.RunKill{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.RunClosing{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.RunStart{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.RunCancellation{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at = ?", e.ID, rid).Delete(&store.RunComp{}).Error; err != nil {
			return err
		}
	} else {
		head, _, err := splitRule(e, rid)
		if err != nil {
			return invalidField("occurrence", "%v", err)
		}
		e.RRule = head
		var keep []time.Time
		for _, t := range exdates(e) {
			if t.Before(rid) {
				keep = append(keep, t)
			}
		}
		setExdates(e, keep)
		if err := tx.db.Where("event_id = ? AND recurrence_id >= ?", e.ID, rid).Delete(&store.EventOverride{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.Signup{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.RunKill{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.RunClosing{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.RunStart{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.RunCancellation{}).Error; err != nil {
			return err
		}
		if err := tx.db.Where("event_id = ? AND occurrence_at >= ?", e.ID, rid).Delete(&store.RunComp{}).Error; err != nil {
			return err
		}
		if e.SeriesEndAt, err = seriesEnd(e); err != nil {
			return err
		}
	}
	e.Version++
	e.UpdatedAt = tx.now
	if err := tx.db.Save(e).Error; err != nil {
		return err
	}
	after := map[string]any{"rrule": e.RRule, "exdates": exdates(e), "scope": sc, "occurrence": rid}
	if err := tx.record("event.occurrence_deleted", "event", e.ID, &e.ID, before, after); err != nil {
		return err
	}
	dto, err := s.eventDTO(tx.db, tx.actor, e)
	if err != nil {
		return err
	}
	if err := s.notifyWatchers(tx, e.ID, kindWatchUpdated); err != nil {
		return err
	}
	return tx.emit("event.updated", e.ID, e.Version, dto, "")
}

// RestoreEvent brings an event back from the trash: admins within the
// retention period, the owner within the undo window.
func (s *Service) RestoreEvent(ctx context.Context, actor authz.Actor, id string) (*EventDTO, error) {
	var out *EventDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		e, err := s.loadEvent(tx.db, id, true)
		if err != nil {
			return err
		}
		if e.DeletedAt == nil {
			return invalid("event is not deleted")
		}
		within := tx.now.Sub(*e.DeletedAt) <= undoWindow && e.DeletedByID != nil && *e.DeletedByID == actor.ID
		if !authz.CanRestoreEvent(actor, authzEvent(e), within) {
			return forbidden("you cannot restore this event")
		}
		e.DeletedAt, e.DeletedByID = nil, nil
		if err := oneGuildRun(tx.db, e, nil); err != nil {
			return err
		}
		e.Version++
		e.UpdatedAt = tx.now
		if err := tx.db.Save(e).Error; err != nil {
			return err
		}
		if err := tx.record("event.restored", "event", e.ID, &e.ID, nil, nil); err != nil {
			return err
		}
		if out, err = s.eventDTO(tx.db, actor, e); err != nil {
			return err
		}
		if err := s.notifyWatchers(tx, e.ID, kindWatchUpdated); err != nil {
			return err
		}
		return tx.emit("event.created", e.ID, e.Version, out, "")
	})
	return out, err
}

// Trash lists soft-deleted events still within the retention window.
func (s *Service) Trash(ctx context.Context, actor authz.Actor) ([]EventDTO, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	db := s.DB.R.WithContext(ctx)
	var evs []store.Event
	if err := db.Where("deleted_at IS NOT NULL AND deleted_at > ?", s.now().Add(-trashRetention)).Order("deleted_at DESC").Limit(1000).Find(&evs).Error; err != nil {
		return nil, err
	}
	return s.eventDTOs(db, actor, evs)
}

// EventExists reports whether a live event exists (used by presence).
func (s *Service) EventExists(ctx context.Context, id string) bool {
	if id == "" || len(id) > 36 {
		return false
	}
	_, err := s.loadEvent(s.DB.R.WithContext(ctx), id, false)
	return err == nil
}
