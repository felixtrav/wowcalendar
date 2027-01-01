import { describe, expect, it } from 'vitest'
import type { Member } from '@/api/types'
import { filterMembers } from './members'

const member = (username: string, name: string): Member => ({ id: username, username, name, avatarUrl: '', role: 'viewer' })
const list = [member('leaf_42', 'Zoë'), member('stone.fist', 'Borin')]
const found = (text: string) => filterMembers(list, text).map((m) => m.username)

describe('filterMembers', () => {
  it('finds people by Discord username, with or without the @', () => {
    expect(found('LEAF_')).toEqual(['leaf_42'])
    expect(found(' @stone.f ')).toEqual(['stone.fist'])
  })
  it('finds them by the name they show, whatever the accents', () => {
    expect(found('zoe')).toEqual(['leaf_42'])
  })
  it('lists everyone without a search, and nobody for an unknown name', () => {
    expect(found('  ')).toHaveLength(2)
    expect(found('nope')).toEqual([])
  })
})
