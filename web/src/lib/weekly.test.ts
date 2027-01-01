import { describe, expect, it } from 'vitest'
import { GAME } from '@/test/fixtures'
import { firstNight, movedNight, weeklySlot } from './weekly'

const TZ = 'America/New_York'
const iso = (ms: number) => new Date(ms).toISOString()
const ms = Date.parse
const moved = (night: string, day: Parameters<typeof firstNight>[0], time: string, now: string, free = false) =>
  iso(movedNight(ms(night), day, time, TZ, GAME.raidReset, ms(now), free))

describe('weekly runs', () => {
  it('reads the day and time off a night, in its zone', () => {
    // 01:00 UTC on Wednesday is still Tuesday evening in New York.
    expect(weeklySlot(ms('2027-01-06T01:00:00Z'), TZ)).toEqual({ day: 'TU', time: '20:00' })
  })

  it('starts with the next such evening', () => {
    // A Tuesday, 15:00 in New York.
    const now = ms('2026-12-29T20:00:00Z')
    expect(iso(firstNight('TU', '20:00', TZ, now))).toBe('2026-12-30T01:00:00.000Z')
    expect(iso(firstNight('TU', '14:00', TZ, now))).toBe('2027-01-05T19:00:00.000Z')
    expect(iso(firstNight('MO', '20:00', TZ, now))).toBe('2027-01-05T01:00:00.000Z')
  })

  it('moves a night within its raid week', () => {
    // The week of Tuesday, January 5 (reset at 10:00 in New York).
    const night = '2027-01-06T01:00:00Z'
    const now = '2026-12-30T12:00:00Z'
    expect(moved(night, 'TH', '20:00', now)).toBe('2027-01-08T01:00:00.000Z')
    expect(moved(night, 'MO', '20:00', now)).toBe('2027-01-12T01:00:00.000Z')
    // Before the reset on a Tuesday belongs to the end of the week.
    expect(moved(night, 'TU', '09:00', now)).toBe('2027-01-12T14:00:00.000Z')
  })

  it('begins this raid week when that is still free', () => {
    // Thursday, with a first night planned for Wednesday after the reset.
    const now = '2026-12-31T15:00:00Z'
    const night = '2027-01-07T00:00:00Z'
    expect(moved(night, 'SU', '19:00', now, true)).toBe('2027-01-04T00:00:00.000Z')
    expect(moved(night, 'SU', '19:00', now)).toBe('2027-01-11T00:00:00.000Z')
    // Wednesday is over for this week, and a run that begins later stays there.
    expect(moved(night, 'WE', '20:00', now, true)).toBe('2027-01-07T01:00:00.000Z')
    expect(moved('2027-01-14T00:00:00Z', 'SU', '19:00', now, true)).toBe('2027-01-18T00:00:00.000Z')
  })

  it('waits a week when that moment has passed', () => {
    expect(moved('2027-01-10T01:00:00Z', 'WE', '20:00', '2027-01-08T12:00:00Z')).toBe('2027-01-14T01:00:00.000Z')
  })
})
