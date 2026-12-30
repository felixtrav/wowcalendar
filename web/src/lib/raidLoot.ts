import type { CharacterClass } from '@/api/types'

/** Files of their own, not inlined: small as they are, there are hundreds. */
const icons = import.meta.glob<string>('../data/icons/*', { eager: true, import: 'default', query: '?url&no-inline' })

/** A file for each raid, named after its ID in the catalog. */
const files = import.meta.glob<RaidGuide>('../data/raids/*.json', { eager: true, import: 'default' })
const guides = new Map(Object.entries(files).map(([path, guide]) => [path.replace(/^.*\/|\.json$/g, ''), guide]))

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
  /** A file in data/icons. */
  icon?: string
  /** Lines above the slot: how it binds, and whether it is unique. */
  binds?: string[]
  /** For gear, where it goes and what it is, like "Legs" and "Leather". */
  worn?: string[]
  /** Lines of the game's tooltip: armor, damage and attributes. A pair has its second part on the right. */
  stats?: (string | string[])[]
  /** What it does when worn, used or hitting something. */
  effects?: string[]
  flavor?: string
}

export type RaidGuide = {
  links: { label: string; path: string }[]
  /** By boss ID. Encounters with several enemies name them. */
  bosses: Record<string, { npcs: { id: number; name?: string }[]; drops: Drop[] }>
  trash: Drop[]
}

export const raidGuide = (id: string): RaidGuide | undefined => guides.get(id)

export const iconUrl = (icon?: string): string | undefined => (icon ? icons[`../data/icons/${icon}`] : undefined)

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
