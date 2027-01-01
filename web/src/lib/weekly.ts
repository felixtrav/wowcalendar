import type { PublicInfo } from '@/api/types'
import { lockoutAt } from './lockout'
import { parseDate, WEEKDAYS, weekdayOf, type Weekday } from './recurrence'
import { addDays, dateInZone, fromWall, parseWallIso, toWall, wallToIso } from './time'

const at = (date: string, time: string, tz: string) => fromWall(parseWallIso(`${date}T${time}`), tz)

/** The weekday and HH:MM of an instant in a zone. */
export function weeklySlot(ms: number, tz: string): { day: Weekday; time: string } {
  const iso = wallToIso(toWall(ms, tz))
  return { day: weekdayOf(parseDate(iso)), time: iso.slice(11, 16) }
}

/** The first `day` at `time` after `now`. */
export function firstNight(day: Weekday, time: string, tz: string, now: number): number {
  const today = dateInZone(now, tz)
  const ahead = (WEEKDAYS.indexOf(day) - WEEKDAYS.indexOf(weekdayOf(parseDate(today))) + 7) % 7
  const ms = at(addDays(today, ahead), time, tz)
  return ms > now ? ms : at(addDays(today, ahead + 7), time, tz)
}

/**
 * Where a weekly run's next night lands when it moves to another day or time:
 * in the same raid week, so nobody is asked to raid twice in one lockout, or
 * a week later when that moment has passed. With `free`, a run that would have
 * begun next raid week begins in this one if the new day is still ahead.
 */
export function movedNight(night: number, day: Weekday, time: string, tz: string, reset: PublicInfo['raidReset'], now: number, free = false): number {
  const week = lockoutAt(reset, night)
  if (free && week.start === lockoutAt(reset, now).end) {
    const first = firstNight(day, time, tz, now)
    if (first < week.start) return first
  }
  const date = dateInZone(night, tz)
  const days = Array.from({ length: 15 }, (_, i) => addDays(date, i - 7)).filter((d) => weekdayOf(parseDate(d)) === day)
  const found = days.map((d) => at(d, time, tz)).find((ms) => ms >= week.start && ms < week.end)
  const ms = found ?? firstNight(day, time, tz, now)
  return ms > now ? ms : at(addDays(dateInZone(ms, tz), 7), time, tz)
}
