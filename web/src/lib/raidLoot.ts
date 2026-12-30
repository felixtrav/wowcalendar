import type { TFunction } from 'i18next'
import type { CharacterClass } from '@/api/types'

/** Files of their own, not inlined: small as they are, there are hundreds. */
const icons = import.meta.glob<string>('../data/icons/*', { eager: true, import: 'default', query: '?url&no-inline' })

/** A file for each raid, named after its ID in the catalog. */
const files = import.meta.glob<RaidGuide>('../data/raids/*.json', { eager: true, import: 'default' })
const guides = new Map(Object.entries(files).map(([path, guide]) => [path.replace(/^.*\/|\.json$/g, ''), guide]))

/** Every link of the raid pages goes here. */
const WOWHEAD = 'https://www.wowhead.com/forever/'

/** Where gear goes, in the game's words. */
export const SLOTS = [
  'Head',
  'Neck',
  'Shoulder',
  'Back',
  'Chest',
  'Wrist',
  'Hands',
  'Waist',
  'Legs',
  'Feet',
  'Finger',
  'Trinket',
  'One-Hand',
  'Two-Hand',
  'Main Hand',
  'Off Hand',
  'Held In Off-hand',
  'Ranged',
  'Thrown',
  'Relic',
] as const

/** What gear is made of, or what kind of weapon it is; for the rest, what it is. */
export const TYPES = [
  'Cloth',
  'Leather',
  'Mail',
  'Plate',
  'Shield',
  'Axe',
  'Bow',
  'Crossbow',
  'Dagger',
  'Fist Weapon',
  'Gun',
  'Mace',
  'Polearm',
  'Staff',
  'Sword',
  'Thrown',
  'Wand',
  'Idol',
  'Libram',
  'Totem',
  'Head tier token',
  'Shoulder tier token',
  'Chest tier token',
  'Hands tier token',
  'Legs tier token',
  'Feet tier token',
  'Bag',
  'Mount',
  'Quest item',
  'Recipe',
  'Shard',
  'Skinning',
  'Spell book',
  'Toy',
] as const

export const ATTRIBUTES = ['strength', 'agility', 'stamina', 'intellect', 'spirit'] as const
export const SCHOOLS = ['arcane', 'fire', 'frost', 'holy', 'nature', 'shadow'] as const
type School = (typeof SCHOOLS)[number]

/** An item, with what the game's tooltip says about it. */
export type Drop = {
  id: number
  name: string
  quality?: 'uncommon' | 'rare' | 'epic' | 'legendary'
  itemLevel?: number
  requiredLevel?: number
  unique?: boolean
  binds?: 'pickup' | 'equip' | 'quest'
  slot?: (typeof SLOTS)[number]
  type?: (typeof TYPES)[number]
  /** Only these can use it; everyone when missing. */
  classes?: CharacterClass[]
  /** A file in data/icons. */
  icon?: string
  damage?: { min: number; max: number; school?: School; speed: number }
  armor?: number
  block?: number
  stats?: Partial<Record<(typeof ATTRIBUTES)[number], number>>
  /** Armor on top of what such an item has. */
  bonusArmor?: number
  resistances?: Partial<Record<School | 'all', number>>
  set?: string
  effects?: { trigger: 'equip' | 'hit' | 'use'; text: string }[]
  flavor?: string
}

/** A line of a tooltip; a second part goes on the right. */
export type Line = [left: string, right?: string]

/** The lines of an item's tooltip below its name, in the game's order. */
export function tooltip(d: Drop, t: TFunction): { lines: Line[]; effects: string[] } {
  const lines: Line[] = []
  const add = (key: string, value?: number) => value && lines.push([t(`raid.tooltip.${key}`, { value: value.toLocaleString('en-US') })])
  const bonus = (key: string, value?: number) => value && lines.push([t(`raid.tooltip.${key}`, { value: value > 0 ? `+${value}` : value })])
  if (d.binds) lines.push([t(`raid.tooltip.binds.${d.binds}`)])
  if (d.unique) lines.push([t('raid.tooltip.unique')])
  if (d.slot) lines.push(d.type ? [d.slot, d.type] : [d.slot])
  else if (d.type) lines.push([d.type])
  if (d.damage) {
    const { min, max, speed, school } = d.damage
    const damage = t('raid.tooltip.damage', { min, max, school: school ? ` ${t(`raid.tooltip.schools.${school}`)}` : '' })
    lines.push([damage, t('raid.tooltip.speed', { speed: speed.toFixed(2) })])
    lines.push([t('raid.tooltip.dps', { dps: ((min + max) / 2 / speed).toFixed(2) })])
  }
  add('armor', d.armor)
  add('block', d.block)
  for (const a of ATTRIBUTES) bonus(`attributes.${a}`, d.stats?.[a])
  for (const s of [...SCHOOLS, 'all'] as const) bonus(`resistances.${s}`, d.resistances?.[s])
  bonus('armor', d.bonusArmor)
  add('requiredLevel', d.requiredLevel)
  const effects = (d.effects ?? []).map((e) => t(`raid.tooltip.effects.${e.trigger}`, { text: e.text }))
  if (d.set) effects.push(t('raid.tooltip.set', { set: d.set }))
  return { lines, effects }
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

/** The drops that have every word of a search in their name, slot, type or classes. */
export function searchDrops(drops: Drop[], text: string): Drop[] {
  const words = text.toLowerCase().split(/\s+/).filter(Boolean)
  return drops.filter((d) => {
    const about = [d.name, d.slot, d.type, ...(d.classes ?? [])].join(' ').toLowerCase()
    return words.every((w) => about.includes(w))
  })
}
