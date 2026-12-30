package domain

import (
	"net/url"
	"strings"
	"time"

	"github.com/felixtrav/wow-calendar/internal/store"
)

const maxSheetLink = 500

// sheetLink cleans up a link to a soft reserve sheet and reports whether it
// is one. Any site will do. On softres.it, whoever has the address with its
// admin token controls the sheet, and that is the address its creator sees,
// so only the page itself is kept: members get to read this link.
func sheetLink(s string) (string, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", true
	}
	if !strings.Contains(s, "://") {
		s = "https://" + s
	}
	u, err := url.Parse(s)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || !strings.Contains(u.Hostname(), ".") {
		return "", false
	}
	if h := strings.ToLower(u.Hostname()); h == "softres.it" || strings.HasSuffix(h, ".softres.it") {
		u = &url.URL{Scheme: "https", Host: h, Path: u.Path}
	}
	s = u.String()
	return s, len(s) <= maxSheetLink
}

// nightLink is the sheet of one night of a repeating run. A sheet is good for
// one raid, so nights never share a link: the series only holds the first
// night's, and every other night has none until it gets its own.
func nightLink(e *store.Event, night time.Time, ov *store.EventOverride) string {
	switch {
	case ov != nil && ov.SoftReserveURL != nil:
		return *ov.SoftReserveURL
	case night.Equal(e.StartAt):
		return e.SoftReserveURL
	default:
		return ""
	}
}

// setNightLink gives one night of a repeating run its sheet.
func (t *Tx) setNightLink(eventID string, night time.Time, link *string) error {
	var ov store.EventOverride
	err := t.db.Where("event_id = ? AND recurrence_id = ?", eventID, night).Take(&ov).Error
	if isNotFound(err) {
		ov = store.EventOverride{ID: store.NewID(), EventID: eventID, RecurrenceID: night, CreatedAt: t.now}
	} else if err != nil {
		return err
	}
	ov.SoftReserveURL, ov.UpdatedAt = link, t.now
	return t.db.Save(&ov).Error
}

// changesNight reports whether an override makes its night differ from the
// series. A sheet of its own doesn't: every night has one.
func changesNight(ov *store.EventOverride) bool {
	return ov.Cancelled || ov.Title != nil || ov.RunType != nil || ov.InstanceID != nil || ov.LootSystem != nil || ov.PlannedBosses != nil ||
		ov.Entrance != nil || ov.Description != nil || ov.Location != nil || ov.StartAt != nil || ov.EndAt != nil || ov.AllDay != nil || ov.Status != nil
}
