import type { Instance } from '@/api/types'

export type DungeonFilter = { text: string; /** As typed; '' for any. */ level: string; /** 0 for any. */ size: number; newOnly: boolean }

export const NO_FILTER: DungeonFilter = { text: '', level: '', size: 0, newOnly: false }

/** Letters and digits only, so "zulfarrak" finds Zul'Farrak. */
const plain = (s: string) =>
  s
    .normalize('NFD')
    .toLowerCase()
    .replace(/[^\p{L}\p{N} ]/gu, '')
    .trim()

/** Matches every word against the name, abbreviation and zone. */
export function filterDungeons(list: Instance[], { text, level, size, newOnly }: DungeonFilter): Instance[] {
  const words = plain(text).split(/\s+/).filter(Boolean)
  const lvl = Number(level)
  return list.filter((d) => {
    const hay = plain(`${d.name} ${d.short} ${d.zone}`)
    return words.every((w) => hay.includes(w)) && (!lvl || (d.minLevel <= lvl && lvl <= d.maxLevel)) && (!size || d.sizes.includes(size)) && (!newOnly || d.new)
  })
}
