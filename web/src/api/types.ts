// Hand-written types mirroring docs/api.md. Once the backend publishes
// `openapi.json`, run `npm run gen:api` and reconcile against src/api/schema.d.ts.

type UUID = string
/** RFC 3339 instant in UTC, e.g. `2026-10-30T23:00:00Z`. */
type Instant = string

export type UserRef = { id: UUID; name: string; avatarUrl: string }

export type Role = 'viewer' | 'writer' | 'admin'

type Permissions = {
  edit: boolean
  delete: boolean
  comment: boolean
  attach: boolean
}

export type EventStatus = 'confirmed' | 'tentative'

// ---------------------------------------------------------------------------
// The game catalog (static on the server, see internal/wow)

export const RUN_TYPES = ['dungeon-5', 'dungeon-10', 'raid-10', 'raid-20', 'raid-40'] as const
export type RunTypeId = (typeof RUN_TYPES)[number]
export type RunKind = 'dungeon' | 'raid'

export type RunType = { id: RunTypeId; name: string; kind: RunKind; size: number; durationMinutes: number }

/** A dungeon or raid. */
export type Instance = {
  id: string
  name: string
  short: string
  kind: RunKind
  zone: string
  sizes: number[]
  minLevel: number
  maxLevel: number
  /** Added by WoW Forever rather than carried over from the original game. */
  new: boolean
  /** What it takes to get in; empty when nothing special. */
  attunement: string
  /** Item or key members can mark on their characters; empty when there is none. */
  accessItem: string
  /** Raid bosses in order; empty for dungeons. */
  bosses: Boss[]
  /** Ways in to choose from; empty when there is only one. */
  entrances: { id: string; name: string }[]
}

export type Boss = {
  id: string
  name: string
  /** A secret boss, not needed to clear the raid. */
  optional: boolean
  /** Item one person in the raid needs to reach it; empty when it's open to all. */
  key: string
}

export type LootSystem = { id: string; name: string; hint: string }

export const CLASSES = ['druid', 'hunter', 'mage', 'paladin', 'priest', 'rogue', 'shaman', 'warlock', 'warrior'] as const
export type CharacterClass = (typeof CLASSES)[number]
export const ROLES = ['tank', 'healer', 'dps'] as const
export type RaidRole = (typeof ROLES)[number]

/** What members can answer; raid leaders can also set `bench`. */
export const ANSWERS = ['going', 'late', 'tentative', 'absent'] as const
export type Answer = (typeof ANSWERS)[number]
export type SignupStatus = Answer | 'bench'

export type SignupSummary = {
  filled: number
  size: number
  mine?: SignupStatus
  /** Set once the raid leader closed or reopened the run. */ closed?: boolean
  cancelled?: boolean
}

export type Signup = {
  id: UUID
  user: UserRef
  characterName: string
  class: CharacterClass
  role: RaidRole
  /** Empty on sign-ups from before there were specs. */
  spec: string
  /** Whether that is the character's main or off spec; empty for neither. */
  specKind: '' | 'main' | 'off'
  status: SignupStatus
  note: string
  /** Wants a spot while the run is full; moves up in sign-up order. */
  standby: boolean
  /** Had a spot but didn't come. */
  noShow: boolean
  /** The member marked the character as having the destination's `accessItem`. */
  access: boolean
  queuedAt: Instant
}

export type Roster = {
  eventId: UUID
  occurrence: Instant | null
  size: number
  filled: number
  /** Whether sign-ups can still change: not closed, or reopened. */
  open: boolean
  /** The raid leader started the run: members can't change their own sign-up. */
  started: boolean
  /** Set while the run is cancelled; the reason may be empty. */
  cancellation?: { reason: string }
  signups: Signup[]
  /** Of this night; empty while undecided. */
  instanceId: string
  startUtc: Instant
  /** Bosses this run defeated. */
  defeated: string[]
  /** The planned raid groups, once its raid leader saved some. */
  comp?: {
    /** Sign-up IDs, five per group; empty for a free slot. */
    slots: string[]
    /** Who was in a group but no longer comes, until the comp is saved again. */
    dropped: { characterName: string; class: CharacterClass; group: number }[]
  }
}

export type SignupWrite = { characterName: string; class: CharacterClass; spec: string; status: Answer; note?: string }
export type SignupPatch = { spec?: string; status?: SignupStatus; noShow?: boolean }

/** Without a specialization when there is none, or none was chosen. */
export type Profession = { id: string; specialization?: string }

/** One of your own characters. */
/** What every member can see of a character that isn't hidden. */
export type PublicCharacter = {
  id: UUID
  name: string
  class: CharacterClass
  /** Main spec; empty until one was chosen. */
  spec: string
  /** Empty when there is none. */
  offSpec: string
  /** Of the main spec; a guess while there is none. */
  role: RaidRole
  /** 0 when unknown. */
  level: number
  race: string
  faction: '' | 'alliance' | 'horde'
  main: boolean
  /** Instances whose `accessItem` it has. */
  access: string[]
  professions: Profession[]
}
export type Character = PublicCharacter & {
  source: 'manual' | 'battlenet'
  /** Kept off the Members page; rosters show it all the same. */
  hidden: boolean
  syncedAt: Instant | null
}
export type CharacterWrite = {
  name: string
  class: CharacterClass
  spec: string
  offSpec?: string
  access?: string[]
  professions?: Profession[]
}
/** Someone in the guild, as every other member sees them. */
export type Member = UserRef & { username: string; role: Role }
export type MemberDetail = Member & { joinedAt: Instant; characters: PublicCharacter[] }
export type Characters = { characters: Character[]; /** Whether Battle.net is set up. */ canImport: boolean }

export type RaidNight = {
  eventId: UUID
  occurrence: Instant | null
  title: string
  instanceId: string
  startUtc: Instant
  /** A night of a default weekly run. */
  guildRun: boolean
  defeated: string[]
}

export type CharacterLockout = {
  /** Empty when the member no longer keeps the character. */
  characterId: string
  user: UserRef
  name: string
  class: CharacterClass
  instanceId: string
  defeated: string[]
}

/** The raids of one lockout week and who is saved to them. */
export type Lockouts = { start: Instant; end: Instant; runs: RaidNight[]; characters: CharacterLockout[] }

/** What everyone may know about a run, signed in or not. */
export type PublicRun = {
  id: UUID
  title: string
  runType: RunTypeId
  /** Empty when the destination isn't decided. */
  instanceId: string
  start: string
  end: string
  startUtc: Instant
  endUtc: Instant
  timeZone: string
  rrule: string
  status: EventStatus
  occurrence?: Instant | null
  cancelled?: boolean
}

/** A run on the calendar: public for visitors, complete for members. */
export type RunItem = PublicRun | CalEvent

export function isMemberRun(run: RunItem): run is CalEvent {
  return 'permissions' in run
}

/** Called off by its raid leader, but still on the calendar. */
export function isCancelled(run: RunItem): boolean {
  return !!(isMemberRun(run) ? run.signups?.cancelled : run.cancelled)
}

export type CalEvent = {
  id: UUID
  title: string
  description: string
  location: string
  start: string
  end: string
  startUtc: Instant
  endUtc: Instant
  timeZone: string
  allDay: boolean
  rrule: string
  exdates: Instant[]
  status: EventStatus
  /** Empty while undecided. */
  lootSystem: string
  /** Link to the soft reserve sheet; empty for none. Every night of a series has its own; on the series it is the first night's. */
  softReserveUrl: string
  /** Raid bosses the run is going for, in the raid's order; empty while undecided. */
  plannedBosses: string[]
  /** One of the destination's `entrances`; empty while undecided. */
  entrance: string
  /** One of the officers' default weekly runs. */
  guildRun: boolean
  /** The bot leaves it out. */
  discordHidden: boolean
  /** Where the bot posts it; empty for the guild's usual channel. */
  discordChannelId: string
  tags: UUID[]
  runType: RunTypeId
  instanceId: string
  owner: UserRef
  version: number
  permissions: Permissions
  counts: { comments: number; attachments: number }
  /** The roster in numbers. Only on list results. */
  signups?: SignupSummary
  createdAt: Instant
  updatedAt: Instant
  occurrence?: Instant | null
  overridden?: boolean
  deletedAt?: Instant
}

type Override = {
  id: UUID
  lootSystem?: string
  softReserveUrl?: string
  plannedBosses?: string[]
  entrance?: string
  runType?: string
  instanceId?: string
  recurrenceId: Instant
  cancelled: boolean
  title?: string
  description?: string
  location?: string
  start?: string
  end?: string
  startUtc?: Instant
  endUtc?: Instant
  allDay?: boolean
  status?: string
}

type ScanStatus = 'pending' | 'clean' | 'infected' | 'skipped'

export type Attachment = {
  id: UUID
  eventId: UUID
  commentId: UUID | null
  filename: string
  contentType: string
  size: number
  width: number | null
  height: number | null
  isImage: boolean
  url: string
  thumbUrl: string | null
  scanStatus: ScanStatus
  uploader: UserRef
  createdAt: Instant
  permissions: { delete: boolean }
}

export type EventDetail = CalEvent & {
  overrides: Override[]
  attachments: Attachment[]
  watching: boolean
}

export type Comment = {
  id: UUID
  eventId: UUID
  parentId: UUID | null
  author: UserRef
  body: string
  mentions: UUID[]
  createdAt: Instant
  editedAt: Instant | null
  deleted: boolean
  attachments: Attachment[]
  permissions: { edit: boolean; delete: boolean; attach: boolean }
}

export const TAG_SLOTS = ['tag-1', 'tag-2', 'tag-3', 'tag-4', 'tag-5', 'tag-6', 'tag-7', 'tag-8'] as const
export type TagSlot = (typeof TAG_SLOTS)[number]

export type Tag = {
  id: UUID
  name: string
  colorSlot: TagSlot
  sortOrder: number
}

export type CatalogRequestStatus = 'open' | 'approved' | 'rejected' | 'withdrawn'

/** A member's request for a new tag. */
export type CatalogRequest = {
  id: UUID
  name: string
  colorSlot: TagSlot
  /** The requester's optional note to the officers. */
  other: string
  author: UserRef
  status: CatalogRequestStatus
  reviewer: UserRef | null
  reviewNote: string
  /** The tag an approval created. */
  createdItemId: UUID | null
  createdAt: Instant
  resolvedAt: Instant | null
  permissions: { review: boolean; withdraw: boolean }
}

export type CatalogRequestWrite = { name: string; colorSlot: TagSlot; other?: string }

type NotificationKind =
  | 'comment.reply'
  | 'comment.mention'
  | 'signup.promoted'
  | 'signup.changed'
  | 'signup.removed'
  | 'watch.updated'
  | 'watch.comments'
  | 'watch.signups'
  | 'watch.deleted'
  | 'watch.cancelled'

export type Notification = {
  id: UUID
  kind: NotificationKind
  subjectType: 'comment' | 'event'
  subjectId: UUID
  eventId: UUID | null
  eventTitle: string
  actor: UserRef | null
  /** How many updates a watch item stands for; 1 for everything else. */
  count: number
  readAt: Instant | null
  createdAt: Instant
}

export type ActivityItem = {
  id: UUID
  actor: UserRef | null
  action: string
  subjectType: string
  subjectId: UUID
  eventId: UUID | null
  before: Record<string, unknown> | null
  after: Record<string, unknown> | null
  createdAt: Instant
}

export type CalendarView = 'month' | 'week' | 'day' | 'agenda'
export const CALENDAR_VIEWS: readonly CalendarView[] = ['month', 'week', 'day', 'agenda']

export type ColorMode = 'light' | 'dark' | 'system'

export type Preferences = {
  themeId: string
  colorMode: ColorMode
  timeZone: string
  weekStart: 0 | 1 | 2 | 3 | 4 | 5 | 6
  clock24h: boolean
  defaultView: CalendarView
  /** The game's pictures of classes and specs instead of simple icons. */
  gameIcons: boolean
}

export type ThemeTokens = Record<string, string>

export type Theme = {
  id: string
  name: string
  author: string
  builtin: boolean
  modes: { light: ThemeTokens; dark: ThemeTokens }
}

export const REGIONS = ['us', 'eu', 'kr', 'tw'] as const
export type Region = (typeof REGIONS)[number]
export const RULESETS = ['normal', 'pvp', 'rp', 'rp-pvp', 'hardcore'] as const
export type Ruleset = (typeof RULESETS)[number]
export const FACTIONS = ['alliance', 'horde'] as const
export type Faction = (typeof FACTIONS)[number]

export type InstanceInfo = {
  calendarName: string
  /** Server time. */
  defaultTimeZone: string
  /** What new runs start with; empty for none. */
  defaultLootSystem: string
  /** Where the guild plays. Ruleset and faction are empty until an officer sets them. */
  region: Region
  ruleset: Ruleset | ''
  faction: Faction | ''
  accentColor: string
  /** There is a bot that posts runs to Discord. */
  discordBot: boolean
  hasLogo: boolean
  logoUrl: string
  limits: { maxSize: number; maxPerEvent: number; maxPerComment: number }
}

/** An in-game event. Both dates are included; weekly ones repeat from there on. */
export type WorldEvent = { id: string; name: string; note: string; start: string; end: string; weekly: boolean }

/** Whole days officers put on the calendar. Both dates are included; everything is public. */
export type GuildDay = { id: UUID; title: string; note: string; start: string; end: string; yearly: boolean }
export type GuildDayWrite = Omit<GuildDay, 'id'>

/** What the app knows before anyone signs in. */
export type PublicInfo = {
  instance: InstanceInfo
  /** Invite to the guild's Discord; empty when not configured. */
  inviteUrl: string
  runTypes: RunType[]
  instances: Instance[]
  lootSystems: LootSystem[]
  worldEvents: WorldEvent[]
  /** Raids reset at `anchor` and every `intervalDays` before and after it. */
  raidReset: { region: string; anchor: Instant; intervalDays: number }
  /** Nobody is an admin yet, so the admin sign-in page offers to create the first. */
  needsAdmin: boolean
  themes: Theme[]
}

export type Me = {
  /** `local` accounts sign in with a password instead of Discord. */
  user: UserRef & { username: string; role: Role; local: boolean }
  preferences: Preferences
  csrfToken: string
  permissions: {
    createEvent: boolean
    attachToComments: boolean
    admin: boolean
    /** Join runs and keep characters. */
    signUp: boolean
  }
  instance: InstanceInfo
}

export type AdminUser = UserRef & {
  username: string
  discordId: string
  role: Role
  active: boolean
  lastLoginAt: Instant | null
  sessionCount: number
  /** Personal data erased by an admin; the row only remains for history. */
  erased: boolean
  /** An admin login, without Discord. */
  local: boolean
}

export type EraseResult = {
  eventsTransferred: number
  commentsRemoved: number
  attachmentsRemoved: number
  signupsRemoved: number
}

export type TrashedAttachment = Attachment & {
  eventTitle: string
  deletedAt: Instant
}

export type Session = {
  id: string
  createdAt: Instant
  lastSeenAt: Instant
  expiresAt: Instant
  ip: string
  userAgent: string
  current: boolean
}

export type Settings = {
  calendarName: string
  /** The Discord server whose members may sign in; empty until set. */
  discordGuildId: string
  defaultTimeZone: string
  defaultLootSystem: string
  /** Where the guild plays. Ruleset and faction are empty until an officer sets them. */
  region: Region
  ruleset: Ruleset | ''
  faction: Faction | ''
  accentColor: string
  enabledThemes: string[]
  attachmentMaxSize: number
  attachmentMaxPerEvent: number
  attachmentMaxPerComment: number
  attachmentQuota: number
  /** Where the bot posts runs; empty for nowhere. */
  discordChannelId: string
  /** How early it posts each night of a repeating run. */
  discordDaysAhead: number
  storageUsed: number
}

/** Where the bot can post. Officers also learn what keeps it from working. */
export type DiscordBot = {
  channels: { id: string; name: string; category: string }[]
  defaultChannel: string
  problem: '' | 'token' | 'server' | 'endpoint' | 'unreachable'
  interactionsUrl: string
}

/** Body for POST /api/events and (as a partial) PATCH /api/events/{id}. */
export type EventWrite = {
  /** Empty names the run after its destination. */
  title: string
  start: string
  end: string
  timeZone: string
  rrule?: string
  location?: string
  description?: string
  tags?: UUID[]
  status?: EventStatus
  runType: RunTypeId
  /** Empty while the destination is undecided. */
  instanceId?: string
  /** Officers only: hand the run to another raid leader or officer. */
  ownerId?: UUID
  /** Empty while undecided; left out, new runs get the guild's default. */
  lootSystem?: string
  /** On a series this is for one night whatever the scope: the one being edited, or the first. */
  softReserveUrl?: string
  plannedBosses?: string[]
  entrance?: string
  /** Officers only: a default weekly run. */
  guildRun?: boolean
  discordHidden?: boolean
  discordChannelId?: string
}

/** A default weekly run: its series, and the next night to start. */
export type GuildRun = { run: CalEvent; next: CalEvent }

export type EditScope = 'this' | 'following' | 'all'

export type PresenceViewer = UserRef & { state: 'viewing' | 'editing' }
