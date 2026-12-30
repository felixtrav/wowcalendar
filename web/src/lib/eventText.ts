import type { TFunction } from 'i18next'
import { isCancelled, isMemberRun, type RunItem } from '@/api/types'
import { dateInZone, formatDateMedium, formatTimeShort, formatWeekday, timeZoneLabel, type FormatOptions } from './time'

type Timing = Pick<RunItem, 'start' | 'end' | 'startUtc' | 'endUtc'>

/** What to call a time zone: the server's is "Server Time", never its full name. */
export function zoneName(timeZone: string, serverTimeZone: string, t: TFunction): string {
  return timeZone === serverTimeZone ? t('calendar.serverTime') : timeZoneLabel(timeZone)
}

/** Human description of when an event happens, e.g. "Friday 7 to 11 PM". */
export function eventWhen(ev: Timing, o: FormatOptions, t: TFunction): string {
  try {
    return eventWhenUnsafe(ev, o, t)
  } catch {
    // Malformed dates from the server must never take the calendar down.
    return `${ev.start} – ${ev.end}`
  }
}

/** "7" and "11 PM" when both share the meridiem. */
function shortTimes(s: number, e: number, o: FormatOptions) {
  const start = formatTimeShort(s, o)
  const end = formatTimeShort(e, o)
  const sm = start.match(/\s?(AM|PM)$/i)
  const em = end.match(/\s?(AM|PM)$/i)
  return { start: sm && em && sm[1] === em[1] ? start.replace(/\s?(AM|PM)$/i, '') : start, end }
}

/** Just the times of a run, e.g. "7 to 11 PM". Runs last a day at most, so the end needs no date. */
export function eventTimes(ev: Timing, o: FormatOptions, t: TFunction): string {
  const s = Date.parse(ev.startUtc)
  const e = Date.parse(ev.endUtc)
  if (Number.isNaN(s) || Number.isNaN(e)) return ''
  return s === e ? formatTimeShort(s, o) : t('event.when.multiDay', shortTimes(s, e, o))
}

function eventWhenUnsafe(ev: Timing, o: FormatOptions, t: TFunction): string {
  const s = Date.parse(ev.startUtc)
  const e = Date.parse(ev.endUtc)
  const sameDay = dateInZone(s, o.timeZone) === dateInZone(Math.max(s, e - 1), o.timeZone)
  if (sameDay) {
    if (s === e) return t('event.when.at', { day: formatWeekday(s, o), time: formatTimeShort(s, o) })
    return t('event.when.sameDay', { day: formatWeekday(s, o), ...shortTimes(s, e, o) })
  }
  return t('event.when.multiDay', {
    start: `${formatDateMedium(s, o)} ${formatTimeShort(s, o)}`,
    end: `${formatDateMedium(e, o)} ${formatTimeShort(e, o)}`,
  })
}

/** Screen-reader label for a run on the calendar. */
export function eventAriaLabel(ev: RunItem, o: FormatOptions, t: TFunction, typeName?: string): string {
  const parts = [ev.title || t('event.untitled'), eventWhen(ev, o, t)]
  if (typeName) parts.unshift(typeName)
  if (isCancelled(ev)) parts.push(t('roster.cancelled'))
  if (ev.status === 'tentative') parts.push(t('event.status.tentative'))
  if (ev.rrule || ev.occurrence) parts.push(t('event.recurring'))
  if (isMemberRun(ev)) {
    parts.push(t('event.ownedBy', { name: ev.owner.name }))
    if (ev.signups) parts.push(t('roster.spots', { filled: ev.signups.filled, size: ev.signups.size }))
    if (ev.signups?.mine) parts.push(t('roster.mine', { status: t(`roster.status.${ev.signups.mine}`) }))
  }
  return parts.join(', ')
}

/** `max` is the largest unit to use. */
export function formatFileSize(bytes: number, max: 'MB' | 'TB' = 'TB') {
  const units = ['B', 'KB', 'MB', 'GB', 'TB']
  let n = bytes
  let i = 0
  while (n >= 1024 && units[i] !== max) {
    n /= 1024
    i++
  }
  const digits = i === 0 || n >= 10 ? 0 : 1
  return `${new Intl.NumberFormat(undefined, { maximumFractionDigits: digits }).format(n)} ${units[i]}`
}
