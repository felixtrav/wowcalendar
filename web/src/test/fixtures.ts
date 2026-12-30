import type { CalEvent, Comment, EventDetail, PublicInfo, Signup } from '@/api/types'

/** A slice of the game catalog the server sends. */
export const GAME: Pick<PublicInfo, 'runTypes' | 'instances' | 'lootSystems' | 'worldEvents' | 'raidReset'> = {
  worldEvents: [{ id: 'winter-veil-2026', name: 'Feast of Winter Veil', note: 'Presents!', start: '2026-12-15', end: '2027-01-01', weekly: false }],
  runTypes: [
    { id: 'dungeon-5', name: '5-player Dungeon', kind: 'dungeon', size: 5, durationMinutes: 90 },
    { id: 'dungeon-10', name: '10-player Dungeon', kind: 'dungeon', size: 10, durationMinutes: 120 },
    { id: 'raid-20', name: '20-player Raid', kind: 'raid', size: 20, durationMinutes: 180 },
    { id: 'raid-40', name: '40-player Raid', kind: 'raid', size: 40, durationMinutes: 180 },
  ],
  lootSystems: [
    { id: 'ms-os', name: 'MS > OS', hint: 'Main spec first.' },
    { id: 'dkp', name: 'DKP', hint: 'Points.' },
  ],
  raidReset: { region: 'us', anchor: '2026-12-15T15:00:00Z', intervalDays: 7 },
  instances: [
    {
      id: 'hyjal-summit',
      name: 'Hyjal Summit',
      short: 'HS',
      kind: 'raid',
      zone: 'Mount Hyjal',
      sizes: [20],
      minLevel: 60,
      maxLevel: 60,
      new: true,
      attunement: '',
      accessItem: '',
      entrances: [],
      bosses: [{ id: 'nythus', name: 'Nythus', optional: false, key: '' }],
    },
    {
      id: 'onyxias-lair',
      name: "Onyxia's Lair",
      short: 'Ony',
      kind: 'raid',
      zone: 'Dustwallow Marsh',
      sizes: [40],
      minLevel: 60,
      maxLevel: 60,
      new: false,
      attunement: 'Drakefire Amulet',
      accessItem: 'Drakefire Amulet',
      entrances: [],
      bosses: [{ id: 'onyxia', name: 'Onyxia', optional: false, key: '' }],
    },
    {
      id: 'scholomance',
      name: 'Scholomance',
      short: 'Scholo',
      kind: 'dungeon',
      zone: 'Western Plaguelands',
      sizes: [5],
      minLevel: 58,
      maxLevel: 60,
      new: false,
      attunement: '',
      accessItem: '',
      entrances: [],
      bosses: [],
    },
    {
      id: 'upper-blackrock-spire',
      name: 'Upper Blackrock Spire',
      short: 'UBRS',
      kind: 'dungeon',
      zone: 'Blackrock Mountain',
      sizes: [10],
      minLevel: 59,
      maxLevel: 60,
      new: false,
      attunement: '',
      accessItem: '',
      entrances: [],
      bosses: [],
    },
  ],
}

export function makeSignup(overrides: Partial<Signup> = {}): Signup {
  return {
    id: 's1',
    user: { id: 'u-carol', name: 'Carol', avatarUrl: '' },
    characterName: 'Moonfire',
    class: 'druid',
    role: 'healer',
    spec: 'holy',
    specKind: 'main',
    status: 'going',
    note: '',
    standby: false,
    noShow: false,
    access: false,
    queuedAt: '2026-12-20T10:00:00Z',
    ...overrides,
  }
}

export function makeEvent(overrides: Partial<CalEvent> = {}): CalEvent {
  return {
    id: 'ev1',
    title: 'Board game night',
    description: '',
    location: '',
    start: '2026-10-30T19:00:00',
    end: '2026-10-30T23:00:00',
    startUtc: '2026-10-30T23:00:00Z',
    endUtc: '2026-10-31T03:00:00Z',
    timeZone: 'America/New_York',
    allDay: false,
    rrule: '',
    exdates: [],
    status: 'confirmed',
    tags: [],
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    lootSystem: '',
    softReserveUrl: '',
    plannedBosses: [],
    entrance: '',
    guildRun: false,
    discordHidden: false,
    discordChannelId: '',
    owner: { id: 'u-dana', name: 'Dana', avatarUrl: '' },
    version: 1,
    permissions: { edit: true, delete: true, comment: true, attach: true },
    counts: { comments: 0, attachments: 0 },
    createdAt: '2026-10-01T00:00:00Z',
    updatedAt: '2026-10-01T00:00:00Z',
    occurrence: null,
    overridden: false,
    ...overrides,
  }
}

export function makeDetail(overrides: Partial<EventDetail> = {}): EventDetail {
  return { ...makeEvent(overrides), overrides: [], attachments: [], watching: false, ...overrides }
}

export function makeComment(overrides: Partial<Comment> = {}): Comment {
  return {
    id: 'c1',
    eventId: 'ev1',
    parentId: null,
    author: { id: 'u-bob', name: 'Bob', avatarUrl: '' },
    body: 'Hello',
    mentions: [],
    createdAt: '2026-10-20T10:00:00Z',
    editedAt: null,
    deleted: false,
    attachments: [],
    permissions: { edit: true, delete: true, attach: true },
    ...overrides,
  }
}
