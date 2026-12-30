package domain

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/felixtrav/wow-calendar/internal/authz"
	"github.com/felixtrav/wow-calendar/internal/store"
	"github.com/felixtrav/wow-calendar/internal/wow"
)

const settingsKey = "instance"

// Settings are the instance settings edited on the admin Settings page.
type Settings struct {
	CalendarName            string   `json:"calendarName" maxLength:"100"`
	DiscordGuildID          string   `json:"discordGuildId" maxLength:"20" doc:"The Discord server whose members may sign in; while empty nobody can sign in with Discord"`
	DefaultTimeZone         string   `json:"defaultTimeZone" maxLength:"64" doc:"The realm's server time"`
	Region                  string   `json:"region" enum:"us,eu,kr,tw" doc:"Decides when raids reset and where characters are imported from"`
	Ruleset                 string   `json:"ruleset" enum:",normal,pvp,rp,rp-pvp,hardcore" doc:"Empty when not set"`
	Faction                 string   `json:"faction" enum:",alliance,horde" doc:"Empty when not set"`
	DefaultLootSystem       string   `json:"defaultLootSystem" maxLength:"32" doc:"Loot system of new runs; empty for none"`
	AccentColor             string   `json:"accentColor" maxLength:"7"`
	EnabledThemes           []string `json:"enabledThemes" maxItems:"100"`
	AttachmentMaxSize       int64    `json:"attachmentMaxSize" minimum:"1"`
	AttachmentMaxPerEvent   int      `json:"attachmentMaxPerEvent" minimum:"0"`
	AttachmentMaxPerComment int      `json:"attachmentMaxPerComment" minimum:"0"`
	AttachmentQuota         int64    `json:"attachmentQuota" minimum:"0"`
	DiscordChannelID        string   `json:"discordChannelId" maxLength:"20" doc:"Where the bot posts runs unless a run names another channel; empty for nowhere"`
	DiscordDaysAhead        int      `json:"discordDaysAhead" minimum:"1" maximum:"30" doc:"How many days ahead the bot posts each night of a repeating run"`
	StorageUsed             int64    `json:"storageUsed" readOnly:"true"`
	LogoKey                 string   `json:"-"`
}

// storedSettings is what the settings row holds.
type storedSettings struct {
	Settings
	LogoKey string `json:"logoKey,omitempty"`
}

// guildID matches a Discord ID, of a server or a user.
var guildID = regexp.MustCompile(`^[0-9]{17,20}$`)

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (s *Service) defaultSettings() Settings {
	return Settings{
		CalendarName:            "Guild Raid Calendar",
		DiscordGuildID:          s.Opts.DiscordGuildID,
		DefaultTimeZone:         s.serverTimeZone(),
		Region:                  s.defaultRegion(),
		EnabledThemes:           []string{"default", "alliance", "horde"},
		AttachmentMaxSize:       s.Opts.AttachmentMaxSize,
		AttachmentMaxPerEvent:   s.Opts.AttachmentMaxPerEvent,
		AttachmentMaxPerComment: s.Opts.AttachmentMaxPerComment,
		AttachmentQuota:         s.Opts.AttachmentQuota,
		DiscordDaysAhead:        6,
	}
}

// defaultRegion applies until an officer saves the settings.
func (s *Service) defaultRegion() string {
	if wow.ValidRegion(s.Opts.Region) {
		return s.Opts.Region
	}
	return wow.DefaultRegion
}

// GameRegion is where the guild plays.
func (s *Service) GameRegion(ctx context.Context) (string, error) {
	return s.region(s.DB.R.WithContext(ctx))
}

// DiscordGuild is the Discord server whose members may sign in, "" when none
// has been set.
func (s *Service) DiscordGuild(ctx context.Context) (string, error) {
	st, err := s.loadSettings(s.DB.R.WithContext(ctx))
	return st.DiscordGuildID, err
}

func (s *Service) region(db *gorm.DB) (string, error) {
	st, err := s.loadSettings(db)
	return st.Region, err
}

func validOrEmpty(list []string, v string) bool { return v == "" || slices.Contains(list, v) }

// serverTimeZone is the realm's time zone until an admin picks one.
func (s *Service) serverTimeZone() string {
	if s.Opts.ServerTimeZone != "" {
		return s.Opts.ServerTimeZone
	}
	return "UTC"
}

func (s *Service) loadSettings(db *gorm.DB) (Settings, error) {
	out := s.defaultSettings()
	var row store.Setting
	err := byKey(db, settingsKey).Take(&row).Error
	if isNotFound(err) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	var st storedSettings
	st.Settings = out
	if err := json.Unmarshal([]byte(row.ValueJSON), &st); err != nil {
		return out, err
	}
	st.Settings.LogoKey = st.LogoKey
	if !wow.ValidLootSystem(st.DefaultLootSystem) {
		st.DefaultLootSystem = ""
	}
	if !wow.ValidRegion(st.Region) {
		st.Region = out.Region
	}
	if !validOrEmpty(wow.Rulesets, st.Ruleset) {
		st.Ruleset = ""
	}
	if !validOrEmpty(wow.Factions, st.Faction) {
		st.Faction = ""
	}
	return st.Settings, nil
}

func (s *Service) saveSettings(tx *Tx, st Settings) error {
	data, err := json.Marshal(storedSettings{Settings: st, LogoKey: st.LogoKey})
	if err != nil {
		return err
	}
	row := store.Setting{Key: settingsKey, ValueJSON: string(data), CreatedAt: tx.now, UpdatedAt: tx.now}
	var existing store.Setting
	if err := byKey(tx.db, settingsKey).Take(&existing).Error; err == nil {
		row.CreatedAt = existing.CreatedAt
		return tx.db.Save(&row).Error
	} else if !isNotFound(err) {
		return err
	}
	return tx.db.Create(&row).Error
}

// byKey filters settings rows by key. "key" is reserved in MySQL, so the
// column goes through GORM's quoting rather than a raw SQL fragment.
func byKey(db *gorm.DB, key string) *gorm.DB {
	return db.Where(clause.Eq{Column: clause.Column{Name: "key"}, Value: key})
}

// PublicSettings is what everyone, signed in or not, sees about the instance.
type PublicSettings struct {
	CalendarName      string       `json:"calendarName"`
	DefaultTimeZone   string       `json:"defaultTimeZone"`
	DefaultLootSystem string       `json:"defaultLootSystem"`
	Region            string       `json:"region" enum:"us,eu,kr,tw"`
	Ruleset           string       `json:"ruleset" enum:",normal,pvp,rp,rp-pvp,hardcore" doc:"Empty when not set"`
	Faction           string       `json:"faction" enum:",alliance,horde" doc:"Empty when not set"`
	AccentColor       string       `json:"accentColor"`
	DiscordBot        bool         `json:"discordBot" doc:"Whether there is a bot that posts runs to Discord"`
	HasLogo           bool         `json:"hasLogo"`
	LogoURL           string       `json:"logoUrl"`
	Limits            UploadLimits `json:"limits"`
}

// UploadLimits are the effective attachment limits.
type UploadLimits struct {
	MaxSize       int64 `json:"maxSize"`
	MaxPerEvent   int   `json:"maxPerEvent"`
	MaxPerComment int   `json:"maxPerComment"`
}

// Public returns the instance settings visible to everyone.
func (s *Service) Public(ctx context.Context) (PublicSettings, error) {
	st, err := s.loadSettings(s.DB.R.WithContext(ctx))
	if err != nil {
		return PublicSettings{}, err
	}
	p := PublicSettings{
		CalendarName: st.CalendarName, DefaultTimeZone: st.DefaultTimeZone, DefaultLootSystem: st.DefaultLootSystem, AccentColor: st.AccentColor,
		Region: st.Region, Ruleset: st.Ruleset, Faction: st.Faction,
		DiscordBot: s.DiscordChannel != nil,
		HasLogo:    st.LogoKey != "",
		Limits:     UploadLimits{MaxSize: st.AttachmentMaxSize, MaxPerEvent: st.AttachmentMaxPerEvent, MaxPerComment: st.AttachmentMaxPerComment},
	}
	if p.HasLogo {
		p.LogoURL = "/branding/logo?v=" + st.LogoKey[len(st.LogoKey)-12:]
	}
	return p, nil
}

// GetSettings returns the full settings (admins).
func (s *Service) GetSettings(ctx context.Context, actor authz.Actor) (*Settings, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	db := s.DB.R.WithContext(ctx)
	st, err := s.loadSettings(db)
	if err != nil {
		return nil, err
	}
	if st.StorageUsed, err = storageUsed(db); err != nil {
		return nil, err
	}
	return &st, nil
}

// UpdateSettings validates and saves instance settings.
func (s *Service) UpdateSettings(ctx context.Context, actor authz.Actor, in Settings) (*Settings, error) {
	if !authz.CanAdminister(actor) {
		return nil, forbidden("admins only")
	}
	var fe fieldErrors
	in.DiscordGuildID = strings.TrimSpace(in.DiscordGuildID)
	if in.DiscordGuildID != "" && !guildID.MatchString(in.DiscordGuildID) {
		fe.add("discordGuildId", "must be the server's numeric ID (17–20 digits)")
	}
	in.CalendarName = strings.TrimSpace(in.CalendarName)
	if in.CalendarName == "" || utf8.RuneCountInString(in.CalendarName) > 100 {
		fe.add("calendarName", "calendar name must be 1–100 characters")
	}
	if _, err := loadLocation(in.DefaultTimeZone); err != nil {
		fe.add("defaultTimeZone", "unknown time zone")
	}
	if !wow.ValidLootSystem(in.DefaultLootSystem) {
		fe.add("defaultLootSystem", "unknown loot system")
	}
	if !wow.ValidRegion(in.Region) {
		fe.add("region", "unknown region")
	}
	if !validOrEmpty(wow.Rulesets, in.Ruleset) {
		fe.add("ruleset", "unknown ruleset")
	}
	if !validOrEmpty(wow.Factions, in.Faction) {
		fe.add("faction", "unknown faction")
	}
	if in.AccentColor != "" && !hexColor.MatchString(in.AccentColor) {
		fe.add("accentColor", "accent color must be #rrggbb")
	}
	if in.AttachmentMaxSize <= 0 || in.AttachmentMaxSize > s.Opts.AttachmentMaxSize {
		// The env value is the ceiling: proxies and the HTTP layer are sized for it.
		fe.add("attachmentMaxSize", "must be between 1 byte and the server limit (%d bytes)", s.Opts.AttachmentMaxSize)
	}
	if in.AttachmentMaxPerEvent < 0 || in.AttachmentMaxPerEvent > 1000 {
		fe.add("attachmentMaxPerEvent", "must be 0–1000")
	}
	if in.AttachmentMaxPerComment < 0 || in.AttachmentMaxPerComment > 100 {
		fe.add("attachmentMaxPerComment", "must be 0–100")
	}
	if in.AttachmentQuota < 0 {
		fe.add("attachmentQuota", "must not be negative")
	}
	if in.DiscordDaysAhead < 1 || in.DiscordDaysAhead > 30 {
		fe.add("discordDaysAhead", "must be 1–30")
	}
	if err := fe.err(); err != nil {
		return nil, err
	}
	var out Settings
	err := s.write(ctx, actor, func(tx *Tx) error {
		cur, err := s.loadSettings(tx.db)
		if err != nil {
			return err
		}
		if in.DiscordGuildID == "" && cur.DiscordGuildID != "" {
			return invalidField("discordGuildId", "enter the ID of the server whose members may sign in")
		}
		if in.DiscordChannelID != cur.DiscordChannelID && !s.validDiscordChannel(in.DiscordChannelID) {
			return invalidField("discordChannelId", "%s", badDiscordChannel)
		}
		known, err := s.themeIDs(tx.db)
		if err != nil {
			return err
		}
		enabled := []string{"default"}
		for _, id := range uniq(in.EnabledThemes) {
			if id != "default" && known[id] {
				enabled = append(enabled, id)
			}
		}
		in.EnabledThemes = enabled
		in.LogoKey = cur.LogoKey
		in.StorageUsed = 0
		if err := s.saveSettings(tx, in); err != nil {
			return err
		}
		if err := tx.record("settings.updated", "settings", settingsKey, nil, cur, in); err != nil {
			return err
		}
		out = in
		out.StorageUsed, err = storageUsed(tx.db)
		if err != nil {
			return err
		}
		return tx.emit("settings.changed", settingsKey, 0, struct{}{}, "")
	})
	return &out, err
}

func storageUsed(db *gorm.DB) (int64, error) {
	var total struct{ N *int64 }
	err := db.Model(&store.Attachment{}).Select("SUM(size_bytes) AS n").Where("scan_status <> ?", store.ScanInfected).Scan(&total).Error
	if err != nil || total.N == nil {
		return 0, err
	}
	return *total.N, nil
}

// StorageUsed reports the bytes of attachments stored (for metrics).
func (s *Service) StorageUsed(ctx context.Context) (int64, error) {
	return storageUsed(s.DB.R.WithContext(ctx))
}
