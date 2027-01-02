import type { Signup } from '@/api/types'

const GROUP_SIZE = 5

/** Whether someone can be planned for: everyone who didn't say they can't come. */
export const mayCome = (s: Signup) => s.status !== 'absent'

/** The raid's groups, each with where its slots start. */
export function compGroups(slots: string[]) {
  const starts = Array.from({ length: Math.ceil(slots.length / GROUP_SIZE) }, (_, i) => i * GROUP_SIZE)
  return starts.map((start) => ({ start, slots: slots.slice(start, start + GROUP_SIZE) }))
}

/** The number of the group someone is in, from 1; 0 for none. */
export const groupOf = (slots: string[], id: string) => Math.floor(slots.indexOf(id) / GROUP_SIZE) + 1

/** Puts someone into a slot. Whoever was there swaps with them, or is out when they weren't in a group yet. */
export function place(slots: string[], id: string, to: number) {
  const next = [...slots]
  const from = slots.indexOf(id)
  if (from >= 0) next[from] = slots[to] ?? ''
  next[to] = id
  return next
}

/** Puts someone into a group's first free slot; nothing changes when it is full or they are in it. */
export function placeInGroup(slots: string[], id: string, start: number) {
  const group = slots.slice(start, start + GROUP_SIZE)
  const free = group.indexOf('')
  return free < 0 || group.includes(id) ? slots : place(slots, id, start + free)
}

export const unplace = (slots: string[], id: string) => slots.map((s) => (s === id ? '' : s))

/** The slots of a raid this size, without anyone who isn't on the roster anymore. */
export function fitSlots(slots: string[], size: number, signups: Signup[]) {
  const coming = new Set(signups.filter(mayCome).map((s) => s.id))
  return Array.from({ length: size }, (_, i) => (coming.has(slots[i] ?? '') ? (slots[i] ?? '') : ''))
}
