import type { Member } from '@/api/types'

const plain = (s: string) => s.normalize('NFD').replace(/\p{M}/gu, '').toLowerCase()

/** Finds people by their Discord username, with or without the @, or by the name they show. */
export function filterMembers(list: Member[], text: string): Member[] {
  const needle = plain(text.trim().replace(/^@/, ''))
  return needle ? list.filter((m) => plain(m.username).includes(needle) || plain(m.name).includes(needle)) : list
}
