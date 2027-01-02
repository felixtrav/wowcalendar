// Package store holds the GORM models, database opening and migrations.
//
// The models mirror the versioned SQL migrations in /migrations. Production
// never calls AutoMigrate; TestModelsMatchMigrations keeps the two in sync.
package store

import (
	"time"

	"github.com/google/uuid"
)

// NewID returns a new UUIDv7 string: time-ordered, safe to expose, and valid
// as an iCalendar UID.
func NewID() string { return uuid.Must(uuid.NewV7()).String() }

// Enumerations stored as short strings with check constraints.
const (
	RoleSourceDiscord = "discord"
	RoleSourceManual  = "manual"

	StatusConfirmed = "confirmed"
	StatusTentative = "tentative"

	ScanPending  = "pending"
	ScanClean    = "clean"
	ScanInfected = "infected"
	ScanSkipped  = "skipped"

	SignupGoing     = "going"
	SignupLate      = "late"
	SignupTentative = "tentative"
	SignupBench     = "bench"
	SignupAbsent    = "absent"

	CharacterManual    = "manual"
	CharacterBattleNet = "battlenet"

	CatalogOpen      = "open"
	CatalogApproved  = "approved"
	CatalogRejected  = "rejected"
	CatalogWithdrawn = "withdrawn"
)

type User struct {
	ID string `gorm:"primaryKey;size:36"`
	// DiscordID is the user's Discord snowflake, the only key Discord sign-in
	// matches on. Admin logins have LocalID(username) here instead.
	DiscordID string `gorm:"size:64;not null;uniqueIndex:ux_users_discord"`
	Username  string `gorm:"size:64;not null;default:''"`
	// DisplayName is the guild nickname, else the Discord display name.
	DisplayName string `gorm:"size:200;not null;default:''"`
	AvatarURL   string `gorm:"column:avatar_url;size:2048;not null;default:''"`
	Role        string `gorm:"size:16;not null"`
	// RoleSource and GroupsJSON are unused. They date from when Discord roles
	// decided the role here; SQLite can't drop a column that has a CHECK, and
	// older backups contain both.
	RoleSource string `gorm:"size:16;not null"`
	GroupsJSON string `gorm:"column:groups_json;type:text;not null"`
	// PasswordHash is set only on admin logins, which don't use Discord.
	PasswordHash string `gorm:"size:255;not null;default:''"`
	Active       bool   `gorm:"not null"`
	LastLoginAt  *time.Time
	// ErasedAt is set once an admin has erased the user's personal data.
	ErasedAt  *time.Time
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// Local reports whether the user signs in with a password instead of Discord.
func (u *User) Local() bool { return u.PasswordHash != "" }

// LocalID is the DiscordID of the admin login with this (lower-case)
// username. Snowflakes are numeric, so the two can't collide.
func LocalID(username string) string { return "local:" + username }

type UserPreference struct {
	UserID      string    `gorm:"primaryKey;size:36"`
	ThemeID     string    `gorm:"size:64;not null"`
	ColorMode   string    `gorm:"size:16;not null"`
	TimeZone    string    `gorm:"size:64;not null;default:''"`
	WeekStart   int       `gorm:"not null"`
	Clock24h    bool      `gorm:"column:clock_24h;not null"`
	DefaultView string    `gorm:"size:16;not null"`
	GameIcons   bool      `gorm:"not null"`
	CreatedAt   time.Time `gorm:"not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

type Session struct {
	// ID is the SHA-256 hash (hex) of the cookie value; the raw ID is never stored.
	ID            string    `gorm:"primaryKey;size:64"`
	UserID        string    `gorm:"size:36;not null;index:ix_sessions_user"`
	ExpiresAt     time.Time `gorm:"not null"`
	IdleExpiresAt time.Time `gorm:"not null"`
	LastSeenAt    time.Time `gorm:"not null"`
	IP            string    `gorm:"size:64;not null;default:''"`
	UserAgent     string    `gorm:"size:512;not null;default:''"`
	// AccessTokenSealed is the user's Discord access token, encrypted with a key derived from
	// SESSION_SECRET. It is used only to re-check that they are still in the guild. Admin
	// logins have none.
	AccessTokenSealed string    `gorm:"type:text;not null"`
	MemberCheckedAt   time.Time `gorm:"not null"`
	CreatedAt         time.Time `gorm:"not null"`
	UpdatedAt         time.Time `gorm:"not null"`
}

type Event struct {
	ID      string `gorm:"primaryKey;size:36"`
	OwnerID string `gorm:"size:36;not null;index:ix_events_owner"`
	Title   string `gorm:"size:200;not null"`
	// RunType and InstanceID refer to the static catalog in package wow; an
	// empty InstanceID means the destination is still open.
	RunType    string `gorm:"size:16;not null"`
	InstanceID string `gorm:"size:64;not null;default:''"`
	// LootSystem refers to the catalog in package wow; empty means undecided.
	LootSystem string `gorm:"size:32;not null;default:''"`
	// SoftReserveURL is where the run's soft reserve sheet is, if it has one.
	// A repeating run's is for its first night; see nightLink.
	SoftReserveURL string `gorm:"size:500;not null;default:''"`
	// PlannedBosses are the IDs of the raid bosses the run is going for, by commas.
	PlannedBosses string `gorm:"size:500;not null;default:''"`
	// Entrance is which way in to take, where an instance has several.
	Entrance string `gorm:"size:64;not null;default:''"`
	// GuildRun marks a series the officers set up as a default weekly run.
	GuildRun bool `gorm:"not null;default:false"`
	// DiscordHidden keeps the bot from posting the run; DiscordChannelID is
	// where it does so, empty for the guild's usual channel.
	DiscordHidden    bool   `gorm:"not null;default:false"`
	DiscordChannelID string `gorm:"size:32;not null;default:''"`

	Description string    `gorm:"type:text;not null"`
	Location    string    `gorm:"size:1000;not null;default:''"`
	StartAt     time.Time `gorm:"not null;index:ix_events_range,priority:1"`
	EndAt       time.Time `gorm:"not null;index:ix_events_range,priority:2"`
	AllDay      bool      `gorm:"not null"`
	TimeZone    string    `gorm:"size:64;not null"`
	RRule       string    `gorm:"column:rrule;size:1000;not null;default:''"`
	// SeriesEndAt is the end of the last occurrence for recurring events
	// (nil = unbounded); it lets range queries skip finished series.
	SeriesEndAt *time.Time
	ExdatesJSON string     `gorm:"column:exdates_json;type:text;not null"`
	Status      string     `gorm:"size:16;not null"`
	Version     int64      `gorm:"not null"`
	DeletedAt   *time.Time `gorm:"index:ix_events_deleted"`
	DeletedByID *string    `gorm:"size:36"`
	CreatedAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time  `gorm:"not null"`
}

// EventOverride replaces or cancels one occurrence of a recurring event
// (RFC 5545 RECURRENCE-ID semantics). Nil fields inherit from the master.
type EventOverride struct {
	ID             string    `gorm:"primaryKey;size:36"`
	EventID        string    `gorm:"size:36;not null;uniqueIndex:ux_overrides_occurrence,priority:1"`
	RecurrenceID   time.Time `gorm:"not null;uniqueIndex:ux_overrides_occurrence,priority:2"`
	Title          *string   `gorm:"size:200"`
	RunType        *string   `gorm:"size:16"`
	InstanceID     *string   `gorm:"size:64"`
	LootSystem     *string   `gorm:"size:32"`
	SoftReserveURL *string   `gorm:"size:500"`
	PlannedBosses  *string   `gorm:"size:500"`
	Entrance       *string   `gorm:"size:64"`
	Description    *string   `gorm:"type:text"`
	Location       *string   `gorm:"size:1000"`
	StartAt        *time.Time
	EndAt          *time.Time
	AllDay         *bool
	Status         *string   `gorm:"size:16"`
	Cancelled      bool      `gorm:"not null"`
	CreatedAt      time.Time `gorm:"not null"`
	UpdatedAt      time.Time `gorm:"not null"`
}

type Tag struct {
	ID        string    `gorm:"primaryKey;size:36"`
	Name      string    `gorm:"size:64;not null;uniqueIndex:ux_tags_name"`
	ColorSlot string    `gorm:"size:16;not null"`
	SortOrder int       `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

type EventTag struct {
	EventID  string `gorm:"primaryKey;size:36"`
	TagID    string `gorm:"primaryKey;size:36;index:ix_event_tags_tag"`
	Position int    `gorm:"not null"`
}

type Comment struct {
	ID        string  `gorm:"primaryKey;size:36"`
	EventID   string  `gorm:"size:36;not null;index:ix_comments_event"`
	AuthorID  string  `gorm:"size:36;not null"`
	ParentID  *string `gorm:"size:36"`
	Body      string  `gorm:"type:text;not null"`
	EditedAt  *time.Time
	DeletedAt *time.Time
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

type Attachment struct {
	ID          string  `gorm:"primaryKey;size:36"`
	EventID     string  `gorm:"size:36;not null;index:ix_attachments_event"`
	CommentID   *string `gorm:"size:36;index:ix_attachments_comment"`
	UploaderID  string  `gorm:"size:36;not null"`
	Filename    string  `gorm:"size:255;not null"`
	ContentType string  `gorm:"size:128;not null"`
	SizeBytes   int64   `gorm:"not null"`
	SHA256      string  `gorm:"column:sha256;size:64;not null;index:ix_attachments_sha"`
	StorageKey  string  `gorm:"size:200;not null"`
	Width       *int
	Height      *int
	ThumbKey    *string    `gorm:"size:200"`
	ScanStatus  string     `gorm:"size:16;not null"`
	DeletedAt   *time.Time `gorm:"index:ix_attachments_deleted"`
	CreatedAt   time.Time  `gorm:"not null"`
	UpdatedAt   time.Time  `gorm:"not null"`
}

// CatalogRequest is a non-admin's request for a new tag.
type CatalogRequest struct {
	ID        string `gorm:"primaryKey;size:36"`
	Name      string `gorm:"size:64;not null"`
	ColorSlot string `gorm:"size:16;not null"`
	// OtherText is the requester's optional free-form note.
	OtherText  string  `gorm:"type:text;not null"`
	AuthorID   string  `gorm:"size:36;not null;index:ix_catalog_requests_author"`
	Status     string  `gorm:"size:16;not null;index:ix_catalog_requests_status"`
	ReviewerID *string `gorm:"size:36"`
	ReviewNote string  `gorm:"type:text;not null"`
	// CreatedItemID is the tag an approval produced.
	CreatedItemID *string `gorm:"size:36"`
	ResolvedAt    *time.Time
	CreatedAt     time.Time `gorm:"not null"`
	UpdatedAt     time.Time `gorm:"not null"`
}

// Signup is one member's answer for one occurrence of a run.
type Signup struct {
	ID      string `gorm:"primaryKey;size:36"`
	EventID string `gorm:"size:36;not null;uniqueIndex:ux_signups_user,priority:1"`
	// OccurrenceAt is the occurrence's RECURRENCE-ID, or OneOff for runs that don't repeat.
	OccurrenceAt  time.Time `gorm:"not null;uniqueIndex:ux_signups_user,priority:2"`
	UserID        string    `gorm:"size:36;not null;uniqueIndex:ux_signups_user,priority:3;index:ix_signups_user"`
	CharacterName string    `gorm:"size:32;not null"`
	Class         string    `gorm:"size:16;not null"`
	// Role is the one Spec plays; Spec is empty on sign-ups from before there were specs.
	Role   string `gorm:"size:16;not null"`
	Spec   string `gorm:"size:32;not null;default:''"`
	Status string `gorm:"size:16;not null"`
	Note   string `gorm:"size:200;not null;default:''"`
	// NoShow is set by the raid leader when someone with a spot didn't come.
	// They keep the spot on record but aren't saved to what the run defeated.
	NoShow bool `gorm:"not null"`
	// QueuedAt is when the member joined the line: it orders the roster and
	// decides who is on standby once the run is full.
	QueuedAt  time.Time `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// OneOff is Signup.OccurrenceAt for runs that don't repeat. A fixed value
// (rather than the start) keeps sign-ups attached when the run is moved.
var OneOff = time.Unix(0, 0).UTC()

// Character is one of a member's characters.
type Character struct {
	ID     string `gorm:"primaryKey;size:36"`
	UserID string `gorm:"size:36;not null;uniqueIndex:ux_characters_name,priority:1"`
	// Name is the full name; in Forever that is a first name and a surname.
	Name  string `gorm:"size:32;not null;uniqueIndex:ux_characters_name,priority:2"`
	Class string `gorm:"size:16;not null"`
	// Role is what the member usually signs up as.
	// Role is the one Spec plays, or a guess while Spec is empty. OffSpec is optional.
	Role    string `gorm:"size:16;not null"`
	Spec    string `gorm:"size:32;not null;default:''"`
	OffSpec string `gorm:"size:32;not null;default:''"`
	Level   int    `gorm:"not null"`
	Race    string `gorm:"size:32;not null;default:''"`
	Faction string `gorm:"size:16;not null;default:''"`
	Source  string `gorm:"size:16;not null"`
	// ExternalID is region and Blizzard's character ID, so renames are followed.
	ExternalID string `gorm:"size:64;not null;default:''"`
	Main       bool   `gorm:"not null"`
	// Access lists the IDs of instances whose access item it has, by commas.
	Access string `gorm:"column:access_to;size:255;not null;default:''"`
	// Professions are IDs by commas, each with its specialization if it has one: "blacksmithing:armorsmith,mining".
	Professions string `gorm:"size:255;not null;default:''"`
	// Hidden keeps it off the Members page. Rosters show it all the same.
	Hidden    bool `gorm:"not null;default:false"`
	SyncedAt  *time.Time
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// BattleNetAccount is an account characters were imported from. It belongs to
// one member, who can have several.
type BattleNetAccount struct {
	ID        string    `gorm:"primaryKey;size:32"` // Blizzard's account ID
	UserID    string    `gorm:"size:36;not null;index:ix_battle_net_accounts_user"`
	CreatedAt time.Time `gorm:"not null"`
}

// RunKill is a raid boss one night of a run defeated. OccurrenceAt works as
// in Signup.
type RunKill struct {
	EventID      string    `gorm:"primaryKey;size:36"`
	OccurrenceAt time.Time `gorm:"primaryKey"`
	BossID       string    `gorm:"primaryKey;size:64"`
	CreatedAt    time.Time `gorm:"not null"`
}

// RunClosing is the raid leader's word on whether one night of a run is over.
// Without a row the clock decides. OccurrenceAt works as in Signup.
type RunClosing struct {
	EventID      string    `gorm:"primaryKey;size:36"`
	OccurrenceAt time.Time `gorm:"primaryKey"`
	Closed       bool      `gorm:"not null"`
	UpdatedAt    time.Time `gorm:"not null"`
}

// RunStart marks one night of a run as started by its raid leader, which locks
// the roster for members. OccurrenceAt works as in Signup.
type RunStart struct {
	EventID      string    `gorm:"primaryKey;size:36"`
	OccurrenceAt time.Time `gorm:"primaryKey"`
	CreatedAt    time.Time `gorm:"not null"`
}

// RunCancellation marks one night of a run as cancelled. Unlike a deleted
// night it stays on the calendar. OccurrenceAt works as in Signup.
type RunCancellation struct {
	EventID      string    `gorm:"primaryKey;size:36"`
	OccurrenceAt time.Time `gorm:"primaryKey"`
	Reason       string    `gorm:"size:200;not null"`
	CreatedAt    time.Time `gorm:"not null"`
}

// RunComp is how the raid leader means to fill one night's raid groups.
// OccurrenceAt works as in Signup.
type RunComp struct {
	EventID      string    `gorm:"primaryKey;size:36"`
	OccurrenceAt time.Time `gorm:"primaryKey"`
	// MembersJSON lists the filled slots.
	MembersJSON string    `gorm:"column:members_json;type:text;not null"`
	UpdatedAt   time.Time `gorm:"not null"`
}

type Notification struct {
	ID          string  `gorm:"primaryKey;size:36"`
	UserID      string  `gorm:"size:36;not null;index:ix_notifications_user,priority:1"`
	Kind        string  `gorm:"size:32;not null"`
	SubjectType string  `gorm:"size:32;not null"`
	SubjectID   string  `gorm:"size:36;not null"`
	EventID     *string `gorm:"size:36"`
	ActorID     *string `gorm:"size:36"`
	ReadAt      *time.Time
	// ItemCount is how many events this item stands for; watch items fold
	// repeated activity on one event into a single unread row.
	ItemCount int       `gorm:"not null;default:1"`
	CreatedAt time.Time `gorm:"not null;index:ix_notifications_user,priority:2"`
	UpdatedAt time.Time `gorm:"not null"`
}

// EventWatch records that a user follows an event and wants inbox items when
// it changes.
type EventWatch struct {
	UserID    string    `gorm:"primaryKey;size:36"`
	EventID   string    `gorm:"primaryKey;size:36;index:ix_event_watches_event"`
	CreatedAt time.Time `gorm:"not null"`
}

// Activity is the append-only audit log.
type Activity struct {
	ID          string    `gorm:"primaryKey;size:36"`
	ActorID     *string   `gorm:"size:36;index:ix_activity_actor"`
	Action      string    `gorm:"size:64;not null"`
	SubjectType string    `gorm:"size:32;not null"`
	SubjectID   string    `gorm:"size:36;not null"`
	EventID     *string   `gorm:"size:36;index:ix_activity_event"`
	BeforeJSON  string    `gorm:"column:before_json;type:text;not null"`
	AfterJSON   string    `gorm:"column:after_json;type:text;not null"`
	CreatedAt   time.Time `gorm:"not null;index:ix_activity_created"`
}

func (Activity) TableName() string { return "activity" }

// ChangeLog is the SSE replay buffer, pruned after 24 hours.
type ChangeLog struct {
	Seq       int64  `gorm:"primaryKey;autoIncrement"`
	Type      string `gorm:"size:32;not null"`
	SubjectID string `gorm:"size:36;not null"`
	// AudienceUserID restricts delivery to one user (inbox items, pending
	// attachments); nil means everyone.
	AudienceUserID *string   `gorm:"size:36"`
	PayloadJSON    string    `gorm:"column:payload_json;type:text;not null"`
	CreatedAt      time.Time `gorm:"not null;index:ix_change_log_created"`
}

func (ChangeLog) TableName() string { return "change_log" }

type Setting struct {
	Key       string    `gorm:"primaryKey;size:64"`
	ValueJSON string    `gorm:"column:value_json;type:text;not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// GuildDay is one or more whole days officers marked on the calendar. Dates
// are plain YYYY-MM-DD strings, because a day off has no time zone.
type GuildDay struct {
	ID        string    `gorm:"primaryKey;size:36"`
	Title     string    `gorm:"size:80;not null"`
	Note      string    `gorm:"size:500;not null"`
	StartDate string    `gorm:"size:10;not null"`
	EndDate   string    `gorm:"size:10;not null"`
	Yearly    bool      `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// DiscordPost is the bot's message about one night of a run. There is at most
// one, which is edited as the night changes.
type DiscordPost struct {
	EventID string `gorm:"primaryKey;size:36"`
	// OccurrenceAt is as in Signup.
	OccurrenceAt time.Time `gorm:"primaryKey"`
	ChannelID    string    `gorm:"size:32;not null"`
	// MessageID is empty once someone deleted the message on Discord, so that
	// the bot doesn't post it again.
	MessageID   string `gorm:"size:32;not null;index:ix_discord_posts_message"`
	ContentHash string `gorm:"size:64;not null"`
	// Live posts are checked regularly; others only when their run changes.
	Live      bool      `gorm:"not null"`
	CreatedAt time.Time `gorm:"not null"`
	UpdatedAt time.Time `gorm:"not null"`
}

// AllModels lists every model, in dependency order, for schema checks and
// export/import.
func AllModels() []any {
	return []any{
		&User{}, &UserPreference{}, &Session{}, &Event{}, &EventOverride{},
		&Tag{}, &EventTag{}, &Comment{}, &Attachment{}, &Signup{}, &RunKill{}, &RunClosing{}, &RunStart{}, &RunCancellation{}, &RunComp{}, &DiscordPost{},
		&Character{}, &BattleNetAccount{}, &CatalogRequest{}, &GuildDay{},
		&Notification{}, &EventWatch{}, &Activity{}, &ChangeLog{}, &Setting{},
	}
}
