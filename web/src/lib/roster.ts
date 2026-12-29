import type { RaidRole, Signup } from '@/api/types'

export type RosterGroup = { id: RaidRole | 'standby' | 'tentative' | 'bench' | 'absent'; signups: Signup[] }

const ORDER: RosterGroup['id'][] = ['tank', 'healer', 'dps', 'standby', 'tentative', 'bench', 'absent']

/** Who has a spot, by role; then everyone else by what they are waiting for. Empty groups are left out. */
export function groupRoster(signups: Signup[]): RosterGroup[] {
  const groupOf = (s: Signup): RosterGroup['id'] => {
    if (s.standby) return 'standby'
    if (s.status === 'going' || s.status === 'late') return s.role
    return s.status
  }
  return ORDER.map((id) => ({ id, signups: signups.filter((s) => groupOf(s) === id) })).filter((g) => g.signups.length > 0)
}

/** The longest first name the game allows, and what the server leaves for the last name. */
export const MAX_FIRST_NAME = 12
export const MAX_LAST_NAME = 19

/** A first or a last name; every character in Forever has both. Loosely what the game allows, mirroring the server's check. */
export const isNamePart = (name: string) => /^\p{L}[\p{L}\p{M}'-]+$/u.test(name)

/** Splits "Elowen Dawnsong"; characters from before last names were asked for have an empty one. */
export function splitName(name: string) {
  const [first = '', last = ''] = name.split(' ')
  return { first, last }
}
