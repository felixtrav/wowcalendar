import { describe, expect, it } from 'vitest'
import type { Lockouts } from '@/api/types'
import { GAME } from '@/test/fixtures'
import { lockoutAt, savedCharacters, savedTo, timeLeft } from './lockout'

const iso = (ms: number) => new Date(ms).toISOString()

describe('lockoutAt', () => {
  it('finds the week around an instant, before and after the anchor', () => {
    const at = (s: string) => lockoutAt(GAME.raidReset, Date.parse(s))
    expect(iso(at('2026-12-17T20:00:00Z').start)).toBe('2026-12-15T15:00:00.000Z')
    expect(iso(at('2026-12-17T20:00:00Z').end)).toBe('2026-12-22T15:00:00.000Z')
    // The reset itself starts the new lockout.
    expect(iso(at('2026-12-22T15:00:00Z').start)).toBe('2026-12-22T15:00:00.000Z')
    expect(iso(at('2026-12-22T14:59:59Z').start)).toBe('2026-12-15T15:00:00.000Z')
    expect(iso(at('2020-01-01T00:00:00Z').end)).toBe('2020-01-07T15:00:00.000Z')
  })
})

describe('saved characters', () => {
  const user = { id: 'u1', name: 'Carol', avatarUrl: '' }
  const base = { characterId: 'c1', user, class: 'mage' as const }
  const lockouts: Lockouts = {
    start: '',
    end: '',
    runs: [],
    characters: [
      { ...base, name: 'Jaina', instanceId: 'onyxias-lair', defeated: ['onyxia'] },
      { ...base, name: 'Jaina', instanceId: 'hyjal-summit', defeated: [] },
    ],
  }
  it('matches the member, the character in any case, and the raid', () => {
    expect(savedTo(lockouts, 'u1', 'JAINA', 'onyxias-lair')?.defeated).toEqual(['onyxia'])
    expect(savedTo(lockouts, 'u2', 'Jaina', 'onyxias-lair')).toBeUndefined()
    expect(savedTo(lockouts, 'u1', 'Jaina', 'hyjal-summit')).toBeUndefined()
    expect(savedTo(undefined, 'u1', 'Jaina', 'onyxias-lair')).toBeUndefined()
    expect(savedCharacters(lockouts, 'hyjal-summit')).toEqual([])
  })
})

describe('timeLeft', () => {
  it.each([
    [3 * 86_400_000 + 4 * 3_600_000 + 59_000, '3 days 4 hours'],
    [2 * 86_400_000, '2 days'],
    [90 * 60_000, '1 hour 30 minutes'],
    [0, '0 minutes'],
  ])('%d ms', (ms, want) => expect(timeLeft(ms, 'en-US')).toBe(want))
})
