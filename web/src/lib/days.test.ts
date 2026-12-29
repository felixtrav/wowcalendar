import { describe, expect, it } from 'vitest'
import type { GuildDay, WorldEvent } from '@/api/types'
import { dayRange, specialDays } from './days'

const veil: WorldEvent = { id: 'wv', name: 'Feast of Winter Veil', note: '', start: '2026-12-15', end: '2027-01-01', weekly: false }
const day = (over: Partial<GuildDay>): GuildDay => ({ id: 'd', title: 'Break', note: '', start: '2026-12-24', end: '2027-01-01', yearly: false, ...over })
const dates = (list: ReturnType<typeof specialDays>) => list.map((d) => `${d.start} ${d.end}`)

describe('specialDays', () => {
  it('keeps what touches the range, both ends included', () => {
    expect(specialDays([veil], [], '2027-01-01', '2027-01-31')).toHaveLength(1)
    expect(specialDays([veil], [], '2026-12-01', '2026-12-15')).toHaveLength(1)
    expect(specialDays([veil], [], '2027-01-02', '2027-01-31')).toHaveLength(0)
    expect(specialDays([veil], [day({})], '2026-12-24', '2026-12-24').map((d) => d.kind)).toEqual(['world', 'guild'])
  })

  it('repeats yearly days, also over New Year, but not before they began', () => {
    const yearly = [day({ yearly: true })]
    expect(dates(specialDays([], yearly, '2028-01-01', '2028-12-31'))).toEqual(['2027-12-24 2028-01-01', '2028-12-24 2029-01-01'])
    expect(specialDays([], yearly, '2025-12-01', '2026-01-31')).toHaveLength(0)
    expect(specialDays([], [day({})], '2027-12-01', '2027-12-31')).toHaveLength(0)
  })

  it('celebrates leap days on February 28 in other years', () => {
    const leap = [day({ start: '2024-02-29', end: '2024-02-29', yearly: true })]
    expect(dates(specialDays([], leap, '2027-02-01', '2027-03-01'))).toEqual(['2027-02-28 2027-02-28'])
    expect(dates(specialDays([], leap, '2028-02-01', '2028-03-01'))).toEqual(['2028-02-29 2028-02-29'])
  })

  it('repeats weekly events from their first week on', () => {
    const contest: WorldEvent = { id: 'f', name: 'Fishing', note: '', start: '2026-11-08', end: '2026-11-08', weekly: true }
    expect(dates(specialDays([contest], [], '2028-02-01', '2028-02-29')).map((d) => d.slice(0, 10))).toEqual([
      '2028-02-06',
      '2028-02-13',
      '2028-02-20',
      '2028-02-27',
    ])
    expect(specialDays([contest], [], '2027-02-14', '2027-02-14')).toHaveLength(1)
    expect(specialDays([contest], [], '2027-02-15', '2027-02-20')).toHaveLength(0)
    expect(dates(specialDays([contest], [], '2026-10-01', '2026-11-10'))).toEqual(['2026-11-08 2026-11-08'])
  })

  it('names one date or both', () => {
    expect(dayRange({ start: '2027-03-29', end: '2027-03-29' })).not.toContain('–')
    expect(dayRange(veil)).toContain('–')
  })
})
