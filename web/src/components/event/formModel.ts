import { z } from 'zod'
import type { GameCatalog } from '@/api/queries'
import { RUN_TYPES, type CalEvent, type EventWrite, type RunTypeId } from '@/api/types'
import { fromWall, isValidTimeZone, parseWallIso, toWall, wallToIso } from '@/lib/time'

/** A new run before it exists. Times are wall times in `timeZone`. */
export type Draft = { runType: RunTypeId; instanceId: string; start: string; end: string; timeZone: string; lootSystem: string }

const DATE_RE = /^\d{4}-\d{2}-\d{2}$/
const TIME_RE = /^([01]\d|2[0-3]):[0-5]\d$/
const MAX_MS = 24 * 3_600_000

/** Zod schema mirroring the server's validation. Messages are i18n keys. */
export const eventFormSchema = z
  .object({
    runType: z.enum(RUN_TYPES),
    /** '' = not decided yet. */
    instanceId: z.string(),
    /** '' = named after the destination. */
    title: z.string().trim().max(200, 'validation.titleTooLong'),
    startDate: z.string().regex(DATE_RE, 'validation.dateInvalid'),
    startTime: z.string().regex(TIME_RE, 'validation.timeInvalid'),
    endDate: z.string().regex(DATE_RE, 'validation.dateInvalid'),
    endTime: z.string().regex(TIME_RE, 'validation.timeInvalid'),
    timeZone: z.string().refine(isValidTimeZone, 'validation.timeZoneInvalid'),
    rrule: z.string().max(500),
    /** '' = undecided. */
    lootSystem: z.string(),
    softReserveUrl: z
      .string()
      .trim()
      .max(500, 'validation.linkInvalid')
      .regex(/^$|^(https?:\/\/)?[^\s/:@]+\.[^\s/@]+(\/\S*)?$/i, 'validation.linkInvalid'),
    plannedBosses: z.array(z.string()),
    /** '' = undecided. */
    entrance: z.string(),
    location: z.string().max(1000, 'validation.locationTooLong'),
    description: z.string().max(20000, 'validation.descriptionTooLong'),
    tags: z.array(z.string()),
    status: z.enum(['confirmed', 'tentative']),
    discordHidden: z.boolean(),
    /** '' = the guild's usual channel. */
    discordChannelId: z.string(),
  })
  .superRefine((v, ctx) => {
    const span = spanMs(v)
    if (span === null) return
    if (span <= 0) ctx.addIssue({ code: 'custom', path: ['endDate'], message: 'validation.endBeforeStart' })
    else if (span > MAX_MS) ctx.addIssue({ code: 'custom', path: ['endDate'], message: 'validation.tooLong' })
  })

export type EventFormValues = z.infer<typeof eventFormSchema>
type Times = Pick<EventFormValues, 'startDate' | 'startTime' | 'endDate' | 'endTime'>

function spanMs(v: Times & { timeZone: string }) {
  if (![v.startDate, v.endDate].every((d) => DATE_RE.test(d)) || ![v.startTime, v.endTime].every((x) => TIME_RE.test(x))) return null
  if (!isValidTimeZone(v.timeZone)) return null
  return fromWall(parseWallIso(`${v.endDate}T${v.endTime}`), v.timeZone) - fromWall(parseWallIso(`${v.startDate}T${v.startTime}`), v.timeZone)
}

/** The instant a run starts; null while the form's date, time or zone is incomplete. */
export function startMs(v: Pick<EventFormValues, 'startDate' | 'startTime' | 'timeZone'>): number | null {
  if (!DATE_RE.test(v.startDate) || !TIME_RE.test(v.startTime) || !isValidTimeZone(v.timeZone)) return null
  return fromWall(parseWallIso(`${v.startDate}T${v.startTime}`), v.timeZone)
}

/**
 * The same moments on another zone's clock, so that switching zones never
 * moves a run. Incomplete times stay as typed.
 */
export function inTimeZone(v: Times & { timeZone: string }, timeZone: string): Times & { timeZone: string } {
  const convert = (startDate: string, startTime: string) => {
    const ms = startMs({ startDate, startTime, timeZone: v.timeZone })
    const iso = ms === null ? null : wallToIso(toWall(ms, timeZone))
    return iso ? ([iso.slice(0, 10), iso.slice(11, 16)] as const) : ([startDate, startTime] as const)
  }
  const [startDate, startTime] = convert(v.startDate, v.startTime)
  const [endDate, endTime] = convert(v.endDate, v.endTime)
  return { startDate, startTime, endDate, endTime, timeZone }
}

const wallMs = (date: string, time: string) => (DATE_RE.test(date) && TIME_RE.test(time) ? Date.parse(`${date}T${time}:00Z`) : NaN)

/** Minutes between the start and end on the clock; null while either is incomplete. */
export function wallMinutes(v: Times): number | null {
  const m = (wallMs(v.endDate, v.endTime) - wallMs(v.startDate, v.startTime)) / 60_000
  return Number.isNaN(m) ? null : m
}

/** The end that comes `minutes` after a start; null while the start is incomplete. */
export function endAfter(startDate: string, startTime: string, minutes: number): Pick<Times, 'endDate' | 'endTime'> | null {
  const ms = wallMs(startDate, startTime)
  if (Number.isNaN(ms)) return null
  const iso = new Date(ms + minutes * 60_000).toISOString()
  return { endDate: iso.slice(0, 10), endTime: iso.slice(11, 16) }
}

function timesToForm(start: string, end: string): Times {
  const s = wallToIso(parseWallIso(start))
  const e = wallToIso(parseWallIso(end))
  return { startDate: s.slice(0, 10), startTime: s.slice(11, 16), endDate: e.slice(0, 10), endTime: e.slice(11, 16) }
}

export function formFromEvent(ev: CalEvent, catalog: Pick<GameCatalog, 'autoTitle'>): EventFormValues {
  return {
    runType: ev.runType,
    instanceId: ev.instanceId,
    // A run nobody named shows an empty title, so it keeps following its destination.
    title: ev.title === catalog.autoTitle(ev.runType, ev.instanceId) ? '' : ev.title,
    ...timesToForm(ev.start, ev.end),
    timeZone: ev.timeZone,
    rrule: ev.rrule,
    lootSystem: ev.lootSystem,
    softReserveUrl: ev.softReserveUrl,
    plannedBosses: [...ev.plannedBosses],
    entrance: ev.entrance,
    location: ev.location,
    description: ev.description,
    tags: [...ev.tags],
    status: ev.status,
    discordHidden: ev.discordHidden,
    discordChannelId: ev.discordChannelId,
  }
}

export function formFromDraft(d: Draft): EventFormValues {
  return {
    runType: d.runType,
    instanceId: d.instanceId,
    title: '',
    ...timesToForm(d.start, d.end),
    timeZone: d.timeZone,
    rrule: '',
    lootSystem: d.lootSystem,
    softReserveUrl: '',
    plannedBosses: [],
    entrance: '',
    location: '',
    description: '',
    tags: [],
    status: 'confirmed',
    discordHidden: false,
    discordChannelId: '',
  }
}

export function formToPayload(v: EventFormValues): EventWrite {
  return {
    runType: v.runType,
    instanceId: v.instanceId,
    title: v.title.trim(),
    start: `${v.startDate}T${v.startTime}:00`,
    end: `${v.endDate}T${v.endTime}:00`,
    timeZone: v.timeZone,
    rrule: v.rrule,
    lootSystem: v.lootSystem,
    softReserveUrl: v.softReserveUrl.trim(),
    plannedBosses: v.plannedBosses,
    entrance: v.entrance,
    location: v.location,
    description: v.description,
    tags: v.tags,
    status: v.status,
    discordHidden: v.discordHidden,
    discordChannelId: v.discordChannelId,
  }
}

/** Fields a single occurrence can't change on its own (server rule; see docs/decisions.md). */
const SERIES_ONLY_FIELDS = ['timeZone', 'rrule', 'tags', 'discordHidden', 'discordChannelId'] as const

export function needsSeriesScope(diff: Partial<EventWrite>) {
  return SERIES_ONLY_FIELDS.some((k) => k in diff)
}

/** A sheet always belongs to one night, so there is no need to ask which nights to change. */
export function onlySheetChanged(diff: Partial<EventWrite>) {
  return Object.keys(diff).join() === 'softReserveUrl'
}

/** Only the fields that changed. */
export function changedFields(before: EventWrite, after: EventWrite): Partial<EventWrite> {
  const out: Partial<EventWrite> = {}
  for (const k of Object.keys(after) as (keyof EventWrite)[]) {
    if (JSON.stringify(before[k] ?? '') !== JSON.stringify(after[k] ?? '')) (out as Record<string, unknown>)[k] = after[k]
  }
  return out
}
