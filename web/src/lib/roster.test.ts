import { describe, expect, it } from 'vitest'
import { makeSignup } from '@/test/fixtures'
import { groupRoster, isNamePart } from './roster'

describe('groupRoster', () => {
  it('puts raiders under their role and everyone else under what they wait for', () => {
    const groups = groupRoster([
      makeSignup({ id: 'a', role: 'dps' }),
      makeSignup({ id: 'b', role: 'tank', status: 'late' }),
      makeSignup({ id: 'c', role: 'tank', standby: true }),
      makeSignup({ id: 'd', status: 'bench' }),
      makeSignup({ id: 'e', status: 'absent' }),
    ])
    expect(groups.map((g) => [g.id, g.signups.map((s) => s.id)])).toEqual([
      ['tank', ['b']],
      ['dps', ['a']],
      ['standby', ['c']],
      ['bench', ['d']],
      ['absent', ['e']],
    ])
  })
})

describe('isNamePart', () => {
  it.each(['Thrall', 'Élune', "Kel'thuzad", 'Ño'])('accepts %s', (n) => expect(isNamePart(n)).toBe(true))
  it.each(['', 'A', 'Elowen Dawnsong', 'Trailing ', 'L33t', '<b>'])('refuses "%s"', (n) => expect(isNamePart(n)).toBe(false))
})
