import type { TFunction } from 'i18next'
import { describe, expect, it } from 'vitest'
import { buildCatalog } from '@/api/queries'
import type { PublicRun } from '@/api/types'
import { GAME, makeEvent } from '@/test/fixtures'
import { toDayInput, toEventInput } from './eventInput'

const t = ((k: string, o?: object) => (o ? `${k}:${JSON.stringify(o)}` : k)) as unknown as TFunction
const ctx = {
  catalog: buildCatalog(GAME),
  glowing: new Set<string>(),
  fmt: { timeZone: 'America/New_York', clock24h: false, locale: 'en-US' },
  t,
  now: Date.parse('2026-10-01T00:00:00Z'),
}
const publicRun: PublicRun = {
  id: 'ev1',
  title: "Onyxia's Lair",
  runType: 'raid-40',
  instanceId: 'onyxias-lair',
  start: '2026-10-30T19:00:00',
  end: '2026-10-30T23:00:00',
  startUtc: '2026-10-30T23:00:00Z',
  endUtc: '2026-10-31T03:00:00Z',
  timeZone: 'America/New_York',
  rrule: '',
  status: 'confirmed',
}

describe('toEventInput', () => {
  it('colors a run by its type and names the type for screen readers', () => {
    const input = toEventInput(publicRun, ctx)
    expect(input.color).toBe('var(--run-raid-40)')
    expect(input.extendedProps?.label).toContain('40-player Raid')
  })

  it('never lets visitors move a run, and says nothing about its roster', () => {
    const input = toEventInput(publicRun, ctx)
    expect(input).toMatchObject({ startEditable: false, durationEditable: false })
    expect(input.extendedProps?.label).not.toContain('roster')
  })

  it('lets its leader move it and marks runs you signed up for', () => {
    const mine = toEventInput(makeEvent({ signups: { filled: 3, size: 40, mine: 'going' } }), ctx)
    expect(mine.startEditable).toBe(true)
    expect(mine.className).toContain('wc-mine')
    expect(mine.extendedProps?.label).toContain('roster.spots:{"filled":3,"size":40}')
    expect(toEventInput(makeEvent({ signups: { filled: 3, size: 40, mine: 'absent' } }), ctx).className).not.toContain('wc-mine')
  })

  it('dims runs once they are closed, or a day after their end', () => {
    const at = (now: string, closed?: boolean) =>
      toEventInput(makeEvent({ startUtc: '2026-10-30T23:00:00Z', endUtc: '2026-10-31T03:00:00Z', signups: { filled: 3, size: 40, closed } }), {
        ...ctx,
        now: Date.parse(now),
      }).className
    expect(at('2026-10-31T05:00:00Z')).not.toContain('wc-past')
    expect(at('2026-10-31T01:00:00Z', true)).toContain('wc-past')
    expect(at('2026-11-01T04:00:00Z')).toContain('wc-past')
    expect(at('2026-11-05T04:00:00Z', false)).not.toContain('wc-past')
    expect(at('2026-10-29T04:00:00Z', true)).not.toContain('wc-past')
  })

  it('keeps the nights of a series apart and dims past ones', () => {
    const input = toEventInput({ ...publicRun, occurrence: '2026-10-30T23:00:00Z' }, { ...ctx, now: Date.parse('2026-11-01T00:00:00Z') })
    expect(input.id).toBe('ev1|2026-10-30T23:00:00Z')
    expect(input.className).toContain('wc-past')
  })
})

describe('toDayInput', () => {
  const veil = { key: 'wv', kind: 'world', title: 'Winter Veil', note: '', start: '2026-12-15', end: '2027-01-01' } as const

  it('spans its days, last one included, and can not be moved', () => {
    expect(toDayInput(veil, t)).toMatchObject({ start: '2026-12-15', end: '2027-01-02', allDay: true, editable: false, className: 'wc-day wc-day-world' })
    expect(toDayInput({ ...veil, kind: 'guild' }, t).className).toContain('wc-day-guild')
  })

  it('appears once in the agenda, with its last day', () => {
    const input = toDayInput(veil, t, '2026-12-29')
    expect(input).toMatchObject({ start: '2026-12-29', end: '2026-12-30' })
    expect(input.title).toContain('days.until')
    expect(toDayInput({ ...veil, end: '2026-12-29' }, t, '2026-12-29').title).toBe('Winter Veil')
  })
})
