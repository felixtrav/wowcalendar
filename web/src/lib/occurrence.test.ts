import { describe, expect, it } from 'vitest'
import type { EventDetail } from '@/api/types'
import { makeEvent } from '@/test/fixtures'
import { nightOf } from './occurrence'

const series: EventDetail = {
  ...makeEvent({
    title: 'Weekly',
    timeZone: 'America/New_York',
    rrule: 'FREQ=WEEKLY',
    start: '2026-10-28T20:00:00',
    end: '2026-10-28T23:00:00',
    startUtc: '2026-10-29T00:00:00Z',
    endUtc: '2026-10-29T03:00:00Z',
    exdates: ['2026-11-12T01:00:00Z'],
  }),
  attachments: [],
  watching: false,
  overrides: [
    { id: 'o1', recurrenceId: '2026-11-19T01:00:00Z', cancelled: true },
    { id: 'o2', recurrenceId: '2026-11-26T01:00:00Z', cancelled: false, title: 'Turkey raid', startUtc: '2026-11-26T02:00:00Z', start: '2026-11-25T21:00:00' },
  ],
}

describe('nightOf', () => {
  it('keeps the time on the clock when the clocks change', () => {
    expect(nightOf(series, '2026-11-05T01:00:00Z')).toMatchObject({
      start: '2026-11-04T20:00:00',
      endUtc: '2026-11-05T04:00:00Z',
      title: 'Weekly',
      overridden: false,
    })
  })
  it('applies what was changed for the night', () => {
    expect(nightOf(series, '2026-11-26T01:00:00Z')).toMatchObject({ title: 'Turkey raid', startUtc: '2026-11-26T02:00:00Z', overridden: true, id: series.id })
  })
  it('gives every night its own soft reserve sheet', () => {
    const night = '2026-11-05T01:00:00Z'
    const withSheets = {
      ...series,
      softReserveUrl: 'https://a.example/1',
      overrides: [{ id: 'o3', recurrenceId: night, cancelled: false, softReserveUrl: 'https://a.example/2' }],
    }
    expect(nightOf(withSheets, series.startUtc)?.softReserveUrl).toBe('https://a.example/1')
    expect(nightOf(withSheets, night)).toMatchObject({ softReserveUrl: 'https://a.example/2', overridden: false })
    expect(nightOf(withSheets, '2026-12-03T01:00:00Z')?.softReserveUrl).toBe('')
  })
  it('knows nights that are gone', () => {
    for (const at of ['2026-11-12T01:00:00Z', '2026-11-19T01:00:00Z', 'nonsense']) expect(nightOf(series, at)).toBeUndefined()
    expect(nightOf({ ...series, rrule: '' }, '2026-11-05T01:00:00Z')).toBeUndefined()
  })
})
