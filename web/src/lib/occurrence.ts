import type { CalEvent, EventDetail } from '@/api/types'
import { toUtcString, toWall, wallToIso } from './time'

/**
 * One night of a repeating run, with what was changed for it. Undefined when
 * there is no such night any more. Dates the rule never had aren't noticed
 * here; the roster's answer tells.
 */
export function nightOf(series: EventDetail, occurrence: string): EventDetail | undefined {
  const at = Date.parse(occurrence)
  const same = (iso: string) => Date.parse(iso) === at
  if (Number.isNaN(at) || !series.rrule || series.exdates.some(same)) return undefined
  const end = at + Date.parse(series.endUtc) - Date.parse(series.startUtc)
  const wall = (ms: number) => wallToIso(toWall(ms, series.timeZone))
  const night: EventDetail = {
    ...series,
    occurrence,
    overridden: false,
    // Nights never share a sheet; the series holds the first night's.
    softReserveUrl: at === Date.parse(series.startUtc) ? series.softReserveUrl : '',
    start: wall(at),
    end: wall(end),
    startUtc: toUtcString(at),
    endUtc: toUtcString(end),
  }
  const change = series.overrides.find((o) => same(o.recurrenceId))
  if (!change) return night
  if (change.cancelled) return undefined
  const { id: _id, recurrenceId: _recurrenceId, cancelled: _cancelled, ...fields } = change
  const changed = Object.fromEntries(Object.entries(fields).filter(([, v]) => v !== undefined && v !== null)) as Partial<CalEvent>
  return { ...night, ...changed, overridden: Object.keys(changed).some((k) => k !== 'softReserveUrl') }
}
