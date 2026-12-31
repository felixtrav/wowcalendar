import type { CharacterLockout, Instance, Lockouts, PublicInfo, RaidNight } from '@/api/types'

const DAY = 86_400_000

/** The raid week an instant falls in, in ms. Mirrors internal/wow/reset.go. */
export function lockoutAt(reset: PublicInfo['raidReset'], at: number): { start: number; end: number } {
  const length = reset.intervalDays * DAY
  const anchor = Date.parse(reset.anchor)
  const start = anchor + Math.floor((at - anchor) / length) * length
  return { start, end: start + length }
}

const sameName = (a: string, b: string) => a.localeCompare(b, undefined, { sensitivity: 'accent' }) === 0

/** What a member's character has defeated in a raid this lockout, if anything. */
export function savedTo(lockouts: Lockouts | undefined, userId: string, name: string, instanceId: string): CharacterLockout | undefined {
  return lockouts?.characters.find((c) => c.instanceId === instanceId && c.user.id === userId && c.defeated.length > 0 && sameName(c.name, name))
}

/** Every character saved to a raid this lockout, by name. */
export function savedCharacters(lockouts: Lockouts | undefined, instanceId: string): CharacterLockout[] {
  return lockouts?.characters.filter((c) => c.instanceId === instanceId && c.defeated.length > 0) ?? []
}

const NIGHT = 6 * 3_600_000

/** The weekly guild run to a raid this lockout: the next one, or the last when all are over. */
export function guildNight(lockouts: Lockouts | undefined, instanceId: string, now: number): RaidNight | undefined {
  const nights = lockouts?.runs.filter((r) => r.guildRun && r.instanceId === instanceId).sort((a, b) => Date.parse(a.startUtc) - Date.parse(b.startUtc)) ?? []
  return nights.find((r) => Date.parse(r.startUtc) + NIGHT > now) ?? nights.at(-1)
}

/** Bosses between a character and a cleared raid; secret bosses don't count. */
export function requiredBosses(instance: Instance) {
  return instance.bosses.filter((b) => !b.optional)
}

/** "3 days 4 hours", in the two largest units that say something. */
export function timeLeft(ms: number, locale?: string): string {
  const minutes = Math.max(0, Math.floor(ms / 60_000))
  const parts: [number, string][] = [
    [Math.floor(minutes / 1440), 'day'],
    [Math.floor(minutes / 60) % 24, 'hour'],
    [minutes % 60, 'minute'],
  ]
  const first = parts.findIndex(([n]) => n > 0)
  const shown = first < 0 ? parts.slice(2) : parts.slice(first, first + 2).filter(([n]) => n > 0)
  return shown.map(([n, unit]) => new Intl.NumberFormat(locale, { style: 'unit', unit, unitDisplay: 'long' }).format(n)).join(' ')
}
