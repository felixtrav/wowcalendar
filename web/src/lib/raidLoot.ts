import type { CharacterClass } from '@/api/types'
import raids from '@/data/raids.json'

/** Every link of the raid pages goes here. */
const WOWHEAD = 'https://www.wowhead.com/forever/'

export type Drop = {
  id: number
  name: string
  quality?: string
  /** What it is: "Plate Head", "Two-Hand Sword", "Recipe". */
  kind?: string
  /** Item level, for gear. */
  level?: number
  /** Only these can use it; everyone when missing. */
  classes?: CharacterClass[]
}

export type RaidGuide = {
  links: { label: string; path: string }[]
  /** By boss ID. Encounters with several enemies name them. */
  bosses: Record<string, { npcs: { id: number; name?: string }[]; drops: Drop[] }>
  trash: Drop[]
}

export const raidGuide = (id: string): RaidGuide | undefined =>
  (Object.hasOwn(raids, id) ? (raids as Record<string, unknown>)[id] : undefined) as RaidGuide | undefined

export const pageUrl = (path: string) => WOWHEAD + path
export const itemUrl = (id: number) => `${WOWHEAD}item=${id}`
export const npcUrl = (id: number) => `${WOWHEAD}npc=${id}`

/** The drops that have every word of a search in their name, kind or classes. */
export function searchDrops(drops: Drop[], text: string): Drop[] {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean)
  return drops.filter((d) => {
    const about = [d.name, d.kind, ...(d.classes ?? [])].join(' ').toLowerCase()
    return words.every((w) => about.includes(w))
  })
}
