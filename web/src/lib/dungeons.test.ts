import { describe, expect, it } from 'vitest'
import type { Instance } from '@/api/types'
import { filterDungeons, NO_FILTER } from './dungeons'

const make = (name: string, short: string, zone: string, minLevel: number, maxLevel: number, sizes = [5], isNew = false) =>
  ({ id: short, name, short, zone, minLevel, maxLevel, sizes, new: isNew }) as Instance
const list = [
  make("Zul'Farrak", 'ZF', 'Tanaris', 44, 54),
  make('Blackmaw Hold', 'BMH', 'Azshara', 55, 60, [5], true),
  make('Upper Blackrock Spire', 'UBRS', 'Blackrock Mountain', 59, 60, [10]),
]
const find = (patch: object) => filterDungeons(list, { ...NO_FILTER, ...patch }).map((d) => d.short)

describe('filterDungeons', () => {
  it('searches names, abbreviations and zones, ignoring punctuation and case', () => {
    expect(find({})).toHaveLength(3)
    expect(find({ text: 'zulfarrak' })).toEqual(['ZF'])
    expect(find({ text: "Zul'F" })).toEqual(['ZF'])
    expect(find({ text: ' ubrs ' })).toEqual(['UBRS'])
    expect(find({ text: 'mountain spire' })).toEqual(['UBRS'])
    expect(find({ text: 'molten' })).toEqual([])
  })

  it('narrows by level, size and new', () => {
    expect(find({ level: '55' })).toEqual(['BMH'])
    expect(find({ level: '60' })).toEqual(['BMH', 'UBRS'])
    expect(find({ size: 10 })).toEqual(['UBRS'])
    expect(find({ newOnly: true, level: '60' })).toEqual(['BMH'])
  })
})
