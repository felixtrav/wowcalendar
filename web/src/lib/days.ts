import type { GuildDay, WorldEvent } from '@/api/types'
import { addDays, formatPlainDate } from './time'

/** In-game events come with the app; guild days are what officers put on the calendar. */
export type DayKind = 'world' | 'guild'

/** One stretch of whole days on the calendar. `end` is the last day. */
export type SpecialDay = { key: string; kind: DayKind; title: string; note: string; start: string; end: string; repeats?: 'year' | 'week' }

const daysBetween = (a: string, b: string) => Math.round((Date.parse(b) - Date.parse(a)) / 86_400_000)

/** The same date in another year. February 29 becomes the 28th in years without one. */
function inYear(date: string, year: number) {
  const moved = `${String(year).padStart(4, '0')}${date.slice(4)}`
  return addDays(moved, 0) === moved ? moved : `${moved.slice(0, 8)}28`
}

/** Everything that touches the days `from` to `to`, both included, by start date. */
export function specialDays(world: WorldEvent[], guild: GuildDay[], from: string, to: string): SpecialDay[] {
  const out: SpecialDay[] = []
  for (const e of world) {
    const day = { kind: 'world', title: e.name, note: e.note } as const
    if (!e.weekly) {
      out.push({ ...day, key: e.id, start: e.start, end: e.end })
      continue
    }
    const length = daysBetween(e.start, e.end)
    // The first week that isn't over before `from`.
    const skip = Math.max(0, Math.ceil(daysBetween(e.end, from) / 7))
    for (let start = addDays(e.start, skip * 7); start <= to; start = addDays(start, 7)) {
      out.push({ ...day, key: `${e.id}|${start}`, start, end: addDays(start, length), repeats: 'week' })
    }
  }
  for (const d of guild) {
    const day = { kind: 'guild', title: d.title, note: d.note } as const
    if (!d.yearly) {
      out.push({ ...day, key: d.id, start: d.start, end: d.end })
      continue
    }
    const length = daysBetween(d.start, d.end)
    // From the year before, because days can run into the new year.
    for (let y = Math.max(Number(d.start.slice(0, 4)), Number(from.slice(0, 4)) - 1); y <= Number(to.slice(0, 4)); y++) {
      const start = inYear(d.start, y)
      out.push({ ...day, key: `${d.id}|${y}`, start, end: addDays(start, length), repeats: 'year' })
    }
  }
  return out.filter((d) => d.start <= to && d.end >= from).sort((a, b) => a.start.localeCompare(b.start))
}

/** "Thu, Dec 24, 2026 – Fri, Jan 1, 2027", or one date. */
export function dayRange({ start, end }: { start: string; end: string }) {
  return start === end ? formatPlainDate(start) : `${formatPlainDate(start)} – ${formatPlainDate(end)}`
}
