package domain

import (
	"context"
	"slices"
	"time"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/auth"
	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

const badDiscordChannel = "choose a channel the bot can post in"

func (s *Service) validDiscordChannel(id string) bool {
	return id == "" || (s.DiscordChannel != nil && s.DiscordChannel(id))
}

// DiscordNight is one night of a run as the bot sees it.
type DiscordNight struct {
	EventID string
	// Key is store.DiscordPost.OccurrenceAt.
	Key time.Time
	// Run is this night; when it is Gone, what was known of it.
	Run    EventDTO
	Roster *RosterDTO // nil when Gone
	// Gone is set once the run or this night of it was deleted.
	Gone bool
	// Channel is where the post belongs; empty for nowhere in particular.
	Channel string
	Hidden  bool
	// Mentions are the Discord IDs of the raid leader and everyone on the
	// roster, by user ID. Admin logins have none.
	Mentions map[string]string
	// Post is nil while there is none.
	Post *store.DiscordPost
}

// Occurrence is the night's name in the API, nil for a run that doesn't repeat.
func (n *DiscordNight) Occurrence() *time.Time { return runSlot{key: n.Key}.occurrence() }

// DiscordNights lists the nights the bot has to look at: ones ahead that are
// due to be posted, ones whose post is live, and posts of the changed and the
// deleted runs.
func (s *Service) DiscordNights(ctx context.Context, changed []string) ([]DiscordNight, error) {
	db := s.DB.R.WithContext(ctx)
	st, err := s.loadSettings(db)
	if err != nil {
		return nil, err
	}
	now := s.now()
	until := now.Add(time.Duration(st.DiscordDaysAhead) * 24 * time.Hour)

	var posts []store.DiscordPost
	q := db.Where("live = ? OR (message_id <> '' AND event_id IN (?))", true, db.Model(&store.Event{}).Select("id").Where("deleted_at IS NOT NULL"))
	if len(changed) > 0 {
		q = q.Or("event_id IN ?", uniq(changed))
	}
	if err := q.Find(&posts).Error; err != nil {
		return nil, err
	}
	ids := make([]string, len(posts))
	for i, p := range posts {
		ids[i] = p.EventID
	}
	var events []store.Event
	q = db.Where("deleted_at IS NULL AND discord_hidden = ? AND ((rrule = '' AND start_at > ?) OR (rrule <> '' AND (series_end_at IS NULL OR series_end_at > ?)))", false, now, now)
	if len(ids) > 0 {
		q = q.Or("id IN ?", uniq(ids))
	}
	if err := q.Order("start_at, id").Find(&events).Error; err != nil {
		return nil, err
	}
	overrides, err := overridesOf(db, events)
	if err != nil {
		return nil, err
	}
	// Now all posts of these runs, so that no night is posted twice.
	ids = make([]string, len(events))
	for i := range events {
		ids[i] = events[i].ID
	}
	posts = nil
	if len(ids) > 0 {
		if err := db.Where("event_id IN ?", ids).Find(&posts).Error; err != nil {
			return nil, err
		}
	}
	type key struct {
		id string
		at int64
	}
	byNight := map[key]*store.DiscordPost{}
	for i := range posts {
		byNight[key{posts[i].EventID, posts[i].OccurrenceAt.Unix()}] = &posts[i]
	}
	dtos, err := s.eventDTOs(db, authz.Actor{}, events)
	if err != nil {
		return nil, err
	}

	var out []DiscordNight
	for i := range events {
		e := &events[i]
		seen := map[int64]bool{}
		add := func(night time.Time, post *store.DiscordPost) error {
			if seen[night.Unix()] {
				return nil
			}
			seen[night.Unix()] = true
			n, err := s.discordNight(db, e, dtos[i], overrides[e.ID], night)
			if err != nil {
				return err
			}
			n.Post = post
			if n.Channel == "" {
				n.Channel = st.DiscordChannelID
			}
			out = append(out, *n)
			return nil
		}
		if e.DeletedAt == nil && !e.DiscordHidden {
			occs := []Occurrence{{Start: e.StartAt, End: e.EndAt}} // single runs are posted right away
			if e.RRule != "" {
				if occs, err = expand(e, overrides[e.ID], now, until); err != nil {
					s.Log.WarnContext(ctx, "not posting a run with an invalid recurrence", "event", e.ID, "err", err)
				}
			}
			for _, o := range occs {
				if !o.Start.After(now) || o.Start.After(until) && e.RRule != "" {
					continue
				}
				night := store.OneOff
				if o.RecurrenceID != nil {
					night = *o.RecurrenceID
				}
				if err := add(night, byNight[key{e.ID, night.Unix()}]); err != nil {
					return nil, err
				}
			}
		}
		for j := range posts {
			if p := &posts[j]; p.EventID == e.ID && (p.Live || e.DeletedAt != nil || slices.Contains(changed, e.ID)) {
				if err := add(p.OccurrenceAt.UTC(), p); err != nil {
					return nil, err
				}
			}
		}
	}
	slices.SortStableFunc(out, func(a, b DiscordNight) int { return a.Run.StartUTC.Compare(b.Run.StartUTC) })
	return out, nil
}

// DiscordNight finds the night a message on Discord is about, nil when the
// calendar has none for it.
func (s *Service) DiscordNight(ctx context.Context, messageID string) (*DiscordNight, error) {
	if messageID == "" {
		return nil, nil
	}
	db := s.DB.R.WithContext(ctx)
	var post store.DiscordPost
	err := db.Where("message_id = ?", messageID).Take(&post).Error
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	e, err := s.loadEvent(db, post.EventID, true)
	if err != nil {
		return nil, err
	}
	overrides, err := overridesOf(db, []store.Event{*e})
	if err != nil {
		return nil, err
	}
	dto, err := s.eventDTO(db, authz.Actor{}, e)
	if err != nil {
		return nil, err
	}
	n, err := s.discordNight(db, e, *dto, overrides[e.ID], post.OccurrenceAt.UTC())
	if err != nil {
		return nil, err
	}
	n.Post = &post
	return n, nil
}

func (s *Service) discordNight(db *gorm.DB, e *store.Event, dto EventDTO, overrides []store.EventOverride, night time.Time) (*DiscordNight, error) {
	n := &DiscordNight{EventID: e.ID, Key: night, Run: dto, Channel: e.DiscordChannelID, Hidden: e.DiscordHidden, Gone: e.DeletedAt != nil}
	oneOff := night.Equal(store.OneOff)
	if oneOff != (e.RRule == "") {
		n.Gone = true // it started or stopped repeating, and this night went with that
	}
	if !oneOff {
		o := Occurrence{Start: night, End: night.Add(e.EndAt.Sub(e.StartAt)), RecurrenceID: &night}
		for i := range overrides {
			if overrides[i].RecurrenceID.Equal(night) {
				o.Override = &overrides[i]
				applyOverrideTimes(&o, o.Override)
				n.Gone = n.Gone || overrides[i].Cancelled
			}
		}
		n.Run = occurrenceDTO(dto, e, o)
		if slices.ContainsFunc(exdates(e), night.Equal) || !isEventOccurrence(e, night) {
			n.Gone = true
		}
	}
	if n.Gone {
		return n, nil
	}
	slot, err := resolveSlot(db, e, n.Occurrence())
	if err != nil {
		return nil, err
	}
	if n.Roster, err = s.roster(db, e, slot); err != nil {
		return nil, err
	}
	people := []string{e.OwnerID}
	for _, r := range n.Roster.Signups {
		people = append(people, r.User.ID)
	}
	n.Mentions, err = discordIDs(db, people)
	return n, err
}

// discordIDs maps user IDs to the Discord accounts they sign in with.
func discordIDs(db *gorm.DB, users []string) (map[string]string, error) {
	var rows []store.User
	if err := db.Select("id", "discord_id").Where("id IN ?", uniq(users)).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, u := range rows {
		if guildID.MatchString(u.DiscordID) { // admin logins and erased users have other values
			out[u.ID] = u.DiscordID
		}
	}
	return out, nil
}

// overridesOf loads the changed nights of repeating runs by event ID.
func overridesOf(db *gorm.DB, events []store.Event) (map[string][]store.EventOverride, error) {
	out := map[string][]store.EventOverride{}
	var ids []string
	for i := range events {
		if events[i].RRule != "" {
			ids = append(ids, events[i].ID)
		}
	}
	if len(ids) == 0 {
		return out, nil
	}
	var rows []store.EventOverride
	if err := db.Where("event_id IN ?", ids).Find(&rows).Error; err != nil {
		return nil, err
	}
	for _, o := range rows {
		out[o.EventID] = append(out[o.EventID], o)
	}
	return out, nil
}

// SaveDiscordPost records a new or changed post.
func (s *Service) SaveDiscordPost(ctx context.Context, p store.DiscordPost) error {
	return s.write(ctx, authz.Actor{}, func(tx *Tx) error {
		if p.CreatedAt.IsZero() {
			p.CreatedAt = tx.now
		}
		p.UpdatedAt = tx.now
		return tx.db.Save(&p).Error
	})
}

// UpdateDiscordPost changes the post of a message. It goes by the message, as
// the night it belongs to may have moved since the bot looked.
func (s *Service) UpdateDiscordPost(ctx context.Context, messageID string, changes map[string]any) error {
	return s.write(ctx, authz.Actor{}, func(tx *Tx) error {
		changes["updated_at"] = tx.now
		return tx.db.Model(&store.DiscordPost{}).Where("message_id = ?", messageID).Updates(changes).Error
	})
}

// DeleteDiscordPost forgets a post, so that the night can be posted again.
func (s *Service) DeleteDiscordPost(ctx context.Context, p store.DiscordPost) error {
	return s.write(ctx, authz.Actor{}, func(tx *Tx) error {
		return tx.db.Where("event_id = ? AND occurrence_at = ?", p.EventID, p.OccurrenceAt).Delete(&store.DiscordPost{}).Error
	})
}

// moveDiscordPosts keeps posts on their night, as moveNights does. Posts of
// nights that are dropped stay, so that the bot can remove them.
func (t *Tx) moveDiscordPosts(e *store.Event, wasRecurring bool, shift time.Duration) error {
	recurring := e.RRule != ""
	move := func(from, to time.Time) error {
		if from.Equal(to) {
			return nil
		}
		rows := t.db.Where("event_id = ?", e.ID).Session(&gorm.Session{})
		if err := rows.Where("occurrence_at = ?", to).Delete(&store.DiscordPost{}).Error; err != nil {
			return err
		}
		return rows.Model(&store.DiscordPost{}).Where("occurrence_at = ?", from).Update("occurrence_at", to).Error
	}
	switch {
	case wasRecurring && !recurring:
		return move(e.StartAt.Add(-shift), store.OneOff)
	case !wasRecurring && recurring:
		return move(store.OneOff, e.StartAt)
	case recurring && shift != 0:
		var nights []time.Time
		if err := t.db.Model(&store.DiscordPost{}).Where("event_id = ? AND occurrence_at <> ?", e.ID, store.OneOff).
			Order(shiftOrder("occurrence_at", shift)).Pluck("occurrence_at", &nights).Error; err != nil {
			return err
		}
		for _, n := range nights {
			if err := move(n, n.Add(shift)); err != nil {
				return err
			}
		}
	}
	return nil
}

// DiscordMember is the calendar's user for a Discord account, nil when they
// never signed in.
func (s *Service) DiscordMember(ctx context.Context, discordID string) (*authz.Actor, error) {
	var u store.User
	err := s.DB.R.WithContext(ctx).Where("discord_id = ?", discordID).Take(&u).Error
	if isNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	a := auth.ActorOf(&u)
	return &a, nil
}

// DiscordAccent is the color of the guild's brand, "" for none.
func (s *Service) DiscordAccent(ctx context.Context) (string, error) {
	st, err := s.loadSettings(s.DB.R.WithContext(ctx))
	return st.AccentColor, err
}

// DefaultDiscordChannel is where runs are posted unless they say otherwise,
// "" for nowhere.
func (s *Service) DefaultDiscordChannel(ctx context.Context) (string, error) {
	st, err := s.loadSettings(s.DB.R.WithContext(ctx))
	return st.DiscordChannelID, err
}
