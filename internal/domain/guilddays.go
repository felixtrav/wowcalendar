package domain

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
)

const (
	maxGuildDays      = 200
	maxGuildDayLength = 60 // days
)

// GuildDayDTO is one or more whole days officers put on the calendar, such as
// a break or an anniversary. Everything about it is public.
type GuildDayDTO struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	Note  string `json:"note"`
	Start string `json:"start" format:"date"`
	End   string `json:"end" format:"date" doc:"Last day, inclusive"`
	// Yearly days come back on the same dates every year from Start on.
	Yearly bool `json:"yearly"`
}

// GuildDayInput creates or replaces a guild day.
type GuildDayInput struct {
	Title  string `json:"title" minLength:"1" maxLength:"80"`
	Note   string `json:"note,omitempty" maxLength:"500"`
	Start  string `json:"start" format:"date"`
	End    string `json:"end" format:"date" doc:"Last day, inclusive"`
	Yearly bool   `json:"yearly,omitempty"`
}

func (in GuildDayInput) apply(d *store.GuildDay) error {
	title, note := strings.TrimSpace(in.Title), strings.TrimSpace(in.Note)
	if title == "" || utf8.RuneCountInString(title) > 80 {
		return invalidField("title", "the name must be 1–80 characters")
	}
	if utf8.RuneCountInString(note) > 500 {
		return invalidField("note", "the note can have at most 500 characters")
	}
	start, err := time.Parse(time.DateOnly, in.Start)
	if err != nil || start.Year() < 2000 || start.Year() > 2100 {
		return invalidField("start", "start must be a date between 2000 and 2100")
	}
	end, err := time.Parse(time.DateOnly, in.End)
	if err != nil || end.Before(start) {
		return invalidField("end", "end must be a date on or after the start")
	}
	if end.Sub(start) >= maxGuildDayLength*24*time.Hour {
		return invalidField("end", "guild days can last at most 60 days")
	}
	d.Title, d.Note, d.StartDate, d.EndDate, d.Yearly = title, note, in.Start, in.End, in.Yearly
	return nil
}

func guildDayDTO(d store.GuildDay) GuildDayDTO {
	return GuildDayDTO{ID: d.ID, Title: d.Title, Note: d.Note, Start: d.StartDate, End: d.EndDate, Yearly: d.Yearly}
}

func listGuildDays(db *gorm.DB) ([]GuildDayDTO, error) {
	var days []store.GuildDay
	if err := db.Order("start_date, title, id").Find(&days).Error; err != nil {
		return nil, err
	}
	out := make([]GuildDayDTO, len(days))
	for i, d := range days {
		out[i] = guildDayDTO(d)
	}
	return out, nil
}

// GuildDays lists every guild day, for anyone. There are few, so clients get
// them all and work out the yearly ones themselves.
func (s *Service) GuildDays(ctx context.Context) ([]GuildDayDTO, error) {
	return listGuildDays(s.DB.R.WithContext(ctx))
}

func (tx *Tx) emitGuildDays() error {
	days, err := listGuildDays(tx.db)
	if err != nil {
		return err
	}
	return tx.emit("guildday.changed", "guild-days", 0, map[string]any{"guildDays": days}, "")
}

// CreateGuildDay puts days on the calendar.
func (s *Service) CreateGuildDay(ctx context.Context, actor authz.Actor, in GuildDayInput) (*GuildDayDTO, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	var out GuildDayDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		d := store.GuildDay{ID: store.NewID(), CreatedAt: tx.now, UpdatedAt: tx.now}
		if err := in.apply(&d); err != nil {
			return err
		}
		var n int64
		if err := tx.db.Model(&store.GuildDay{}).Count(&n).Error; err != nil {
			return err
		}
		if n >= maxGuildDays {
			return limit("too many guild days")
		}
		if err := tx.db.Create(&d).Error; err != nil {
			return err
		}
		out = guildDayDTO(d)
		if err := tx.record("guildday.created", "guild_day", d.ID, nil, nil, out); err != nil {
			return err
		}
		return tx.emitGuildDays()
	})
	return &out, err
}

// UpdateGuildDay replaces a guild day.
func (s *Service) UpdateGuildDay(ctx context.Context, actor authz.Actor, id string, in GuildDayInput) (*GuildDayDTO, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	var out GuildDayDTO
	err := s.write(ctx, actor, func(tx *Tx) error {
		d, err := take[store.GuildDay](tx.db, id, "guild day")
		if err != nil {
			return err
		}
		before := guildDayDTO(d)
		if err := in.apply(&d); err != nil {
			return err
		}
		d.UpdatedAt = tx.now
		if err := tx.db.Save(&d).Error; err != nil {
			return err
		}
		out = guildDayDTO(d)
		if err := tx.record("guildday.updated", "guild_day", d.ID, nil, before, out); err != nil {
			return err
		}
		return tx.emitGuildDays()
	})
	return &out, err
}

// DeleteGuildDay takes a guild day off the calendar.
func (s *Service) DeleteGuildDay(ctx context.Context, actor authz.Actor, id string) error {
	if !authz.CanAdminister(actor) {
		return forbidden("admins only")
	}
	return s.write(ctx, actor, func(tx *Tx) error {
		d, err := take[store.GuildDay](tx.db, id, "guild day")
		if err != nil {
			return err
		}
		if err := tx.db.Delete(&d).Error; err != nil {
			return err
		}
		if err := tx.record("guildday.deleted", "guild_day", d.ID, nil, guildDayDTO(d), nil); err != nil {
			return err
		}
		return tx.emitGuildDays()
	})
}
