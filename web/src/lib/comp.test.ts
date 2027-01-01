import { describe, expect, it } from 'vitest'
import { makeSignup } from '@/test/fixtures'
import { compGroups, fitSlots, groupOf, place, placeInGroup, unplace } from './comp'

const ten = (...ids: string[]) => [...ids, ...Array<string>(10 - ids.length).fill('')]

describe('raid comp', () => {
  it('has a group for every five spots', () => {
    expect(compGroups(Array<string>(40).fill(''))).toHaveLength(8)
    expect(compGroups(ten('a')).map((g) => [g.start, g.slots.length])).toEqual([
      [0, 5],
      [5, 5],
    ])
  })

  it('knows who is in which group', () => {
    const slots = place(ten('a'), 'b', 5)
    expect(['a', 'b', 'c'].map((id) => groupOf(slots, id))).toEqual([1, 2, 0])
  })

  it('swaps people who are both in a group, and replaces with someone new', () => {
    expect(place(ten('a', 'b'), 'a', 1)).toEqual(ten('b', 'a'))
    expect(place(ten('a', 'b'), 'c', 1)).toEqual(ten('a', 'c'))
    expect(place(ten('a'), 'a', 2)).toEqual(ten('', '', 'a'))
    expect(place(ten('a'), 'a', 0)).toEqual(ten('a'))
  })

  it('fills the first free slot of a group', () => {
    expect(placeInGroup(ten('a', '', 'b'), 'c', 0)).toEqual(ten('a', 'c', 'b'))
    const full = ten('a', 'b', 'c', 'd', 'e')
    expect(placeInGroup(full, 'f', 0)).toBe(full)
    expect(placeInGroup(full, 'a', 0)).toBe(full)
    expect(placeInGroup(full, 'a', 5)).toEqual(ten('', 'b', 'c', 'd', 'e', 'a'))
  })

  it('frees slots', () => {
    expect(unplace(ten('a', 'b'), 'a')).toEqual(ten('', 'b'))
    const roster = [makeSignup({ id: 'a' }), makeSignup({ id: 'b', status: 'absent' }), makeSignup({ id: 'c', status: 'tentative' })]
    expect(fitSlots(['a', 'b', 'c', 'gone'], 5, roster)).toEqual(['a', '', 'c', '', ''])
    expect(fitSlots(['', '', 'a'], 2, roster)).toEqual(['', ''])
  })
})
