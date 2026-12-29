import { describe, expect, it } from 'vitest'
import { buildCatalog } from '@/api/queries'
import { GAME, makeEvent } from '@/test/fixtures'
import { changedFields, endAfter, eventFormSchema, formFromDraft, formFromEvent, formToPayload, inTimeZone, needsSeriesScope, wallMinutes } from './formModel'

const catalog = buildCatalog(GAME)
const draft = {
  runType: 'raid-40',
  instanceId: 'onyxias-lair',
  start: '2027-01-03T18:00:00',
  end: '2027-01-03T21:00:00',
  timeZone: 'America/Los_Angeles',
  lootSystem: 'dkp',
} as const

const issues = (patch: object) => {
  const r = eventFormSchema.safeParse({ ...formFromDraft(draft), ...patch })
  return r.success ? [] : r.error.issues.map((i) => i.message)
}

describe('run form', () => {
  it('turns a draft into what the API expects, leaving the title to the server', () => {
    expect(formToPayload(formFromDraft(draft))).toMatchObject({ ...draft, title: '', status: 'confirmed', rrule: '' })
  })

  it('shows an automatic title as empty, and keeps a custom one', () => {
    const ev = makeEvent({ title: "Onyxia's Lair" })
    expect(formFromEvent(ev, catalog).title).toBe('')
    expect(formFromEvent({ ...ev, title: 'Head for the drakefire' }, catalog).title).toBe('Head for the drakefire')
  })

  it('sends only what changed, so an unnamed run can follow its destination', () => {
    const before = formFromEvent(makeEvent({ title: "Onyxia's Lair" }), catalog)
    const diff = changedFields(formToPayload(before), formToPayload({ ...before, runType: 'raid-20', instanceId: 'hyjal-summit' }))
    expect(diff).toEqual({ runType: 'raid-20', instanceId: 'hyjal-summit' })
    expect(needsSeriesScope(diff)).toBe(false)
    expect(needsSeriesScope({ rrule: 'FREQ=WEEKLY' })).toBe(true)
  })

  it('rejects runs that end before they start or last over a day', () => {
    expect(issues({})).toEqual([])
    expect(issues({ endTime: '18:00' })).toEqual(['validation.endBeforeStart'])
    expect(issues({ endDate: '2027-01-05' })).toEqual(['validation.tooLong'])
    expect(issues({ startTime: '25:00' })).toEqual(['validation.timeInvalid'])
  })

  it('moves the end along with the start, across midnight', () => {
    const form = formFromDraft({ ...draft, start: '2027-01-03T22:30:00', end: '2027-01-04T01:30:00' })
    expect(wallMinutes(form)).toBe(180)
    expect(endAfter('2027-01-31', '23:00', 180)).toEqual({ endDate: '2027-02-01', endTime: '02:00' })
    expect(endAfter('', '23:00', 180)).toBeNull()
  })

  it('switches clocks without moving the run', () => {
    const form = formFromDraft({ ...draft, start: '2027-01-03T20:00:00', end: '2027-01-03T23:00:00' })
    const local = inTimeZone(form, 'America/New_York')
    expect(local).toEqual({ startDate: '2027-01-03', startTime: '23:00', endDate: '2027-01-04', endTime: '02:00', timeZone: 'America/New_York' })
    expect(inTimeZone(local, 'America/Los_Angeles')).toMatchObject({ startTime: '20:00', endDate: '2027-01-03' })
    expect(inTimeZone({ ...form, startTime: '' }, 'UTC')).toMatchObject({ startDate: '2027-01-03', startTime: '', timeZone: 'UTC' })
  })
})
