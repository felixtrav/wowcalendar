import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { z } from 'zod'
import { FACTIONS, type Faction } from '@/api/types'
import { CLASS_SPECS } from '@/lib/specs'
import { PROFESSIONS } from '@/lib/professions'
import i18n, { addStrings } from '@/i18n'
import strings from '@/i18n/raid.json'
import { ATTRIBUTES, factionDrops, iconUrl, pageUrl, raidGuide, RIDING, SCHOOLS, searchDrops, SLOTS, tooltip, TYPES, type Drop } from './raidLoot'

const catalog = readFileSync(join(__dirname, '../../../internal/wow/wow.go'), 'utf8')
const ids = [...catalog.matchAll(/\{"([a-z-]+)", "[^"]+", "[^"]+", Raid,/g)].map((m) => m[1] as string)

addStrings(strings)

const text = z.string().regex(/^\S(.*\S)?$/)
const whole = z.number().int()
const above0 = whole.positive()
const PROFESSION_IDS = PROFESSIONS.map((p) => p.id)
const SPECIALIZATIONS = PROFESSIONS.flatMap((p) => p.specializations ?? [])
/** Everything an item can have; a misspelled field or value fails. */
const Made = z.strictObject({
  id: above0,
  name: text,
  faction: z.enum(FACTIONS).optional(),
  quality: z.enum(['common', 'uncommon', 'rare', 'epic', 'legendary']).optional(),
  itemLevel: above0.optional(),
  requiredLevel: above0.optional(),
  unique: z.boolean().optional(),
  uniqueEquipped: z.union([z.literal(true), z.strictObject({ group: text, max: above0 })]).optional(),
  binds: z.enum(['pickup', 'equip', 'quest']).optional(),
  slot: z.enum(SLOTS).optional(),
  type: z.enum(TYPES).optional(),
  accountWide: z.boolean().optional(),
  bagSlots: above0.optional(),
  startsQuest: z.boolean().optional(),
  classes: z
    .array(z.enum(Object.keys(CLASS_SPECS)))
    .min(1)
    .optional(),
  profession: z.strictObject({ id: z.enum(PROFESSION_IDS), skill: above0.optional(), specialization: z.enum(SPECIALIZATIONS).optional() }).optional(),
  riding: z.enum(RIDING).optional(),
  icon: text.optional(),
  damage: z
    .strictObject({ min: above0, max: above0, school: z.enum(SCHOOLS).optional(), speed: z.number().positive() })
    .refine((d) => d.min <= d.max)
    .optional(),
  armor: above0.optional(),
  block: above0.optional(),
  stats: z.partialRecord(z.enum(ATTRIBUTES), whole).optional(),
  bonusArmor: above0.optional(),
  resistances: z.partialRecord(z.enum([...SCHOOLS, 'all']), whole).optional(),
  set: text.optional(),
  effects: z
    .array(z.strictObject({ trigger: z.enum(['equip', 'hit', 'use']), text }))
    .min(1)
    .optional(),
  flavor: text.optional(),
})
/** What drops has a chance to; recipes also have what they make, and from what. */
const Item = Made.extend({
  dropChance: z.number().positive().max(100).optional(),
  creates: Made.optional(),
  reagents: z
    .array(z.strictObject({ id: above0.optional(), name: text, count: above0 }))
    .min(1)
    .optional(),
})

describe('raid guides', () => {
  it('cover every raid and boss of the catalog', () => {
    expect(ids.length).toBeGreaterThan(2)
    expect(readdirSync(join(__dirname, '../data/raids')).sort()).toEqual(ids.map((id) => `${id}.json`).sort())
    for (const id of ids) {
      const block = catalog.slice(catalog.indexOf(`"${id}": {`))
      const bosses = [...block.slice(0, block.search(/\n\t\},?\n|\n\t\}\},\n/)).matchAll(/\{"([a-z-]+)", "[^"]+", (?:true|false),/g)].map((m) => m[1])
      expect(bosses.length, id).toBeGreaterThan(0)
      expect(Object.keys(raidGuide(id)?.bosses ?? {}).sort(), id).toEqual(bosses.sort())
    }
  })

  it('have an ID and a name for every drop, and links on Wowhead only', () => {
    for (const id of ids) {
      const guide = raidGuide(id)!
      for (const boss of Object.values(guide.bosses)) {
        expect(boss.npcs.length).toBeGreaterThan(0)
        expect(boss.drops.length).toBeGreaterThan(0)
        for (const d of boss.drops) expect(d.id > 0 && d.name.length > 0).toBe(true)
        expect(new Set(boss.drops.map((d) => d.id)).size).toBe(boss.drops.length)
      }
      const drops = [...Object.values(guide.bosses).flatMap((b) => b.drops), ...guide.trash]
      for (const d of drops.flatMap((d) => (d.creates ? [d, d.creates] : [d]))) if (d.icon) expect(iconUrl(d.icon), d.name).toBeTruthy()
      for (const l of guide.links) expect(new URL(pageUrl(l.path)).href).toMatch(/^https:\/\/www\.wowhead\.com\/forever\/[a-z]/)
    }
  })

  it('have only fields and values the page knows', () => {
    for (const id of ids) {
      const guide = raidGuide(id)!
      for (const d of [...Object.values(guide.bosses).flatMap((b) => b.drops), ...guide.trash]) {
        expect(Item.safeParse(d).error?.message, `${id}: ${d.name}`).toBeUndefined()
      }
    }
  })

  it('make the lines of the tooltip', () => {
    const dreampiercer = raidGuide('hyjal-summit')?.bosses['bandalar']?.drops.find((d) => d.name === 'Dreampiercer')
    expect(tooltip(dreampiercer!, i18n.t).lines).toContainEqual(['171 - 258 Damage', 'Speed 3.20'])
    expect(tooltip(dreampiercer!, i18n.t).lines).toContainEqual(['(67.03 damage per second)'])
  })

  it('say what mounts, recipes and unique items need', () => {
    const lines = (d: Partial<Drop>) => tooltip({ id: 1, name: 'Thing', ...d }, i18n.t).lines.map(([left]) => left)
    expect(lines({ uniqueEquipped: true })).toEqual(['Unique-Equipped'])
    expect(lines({ uniqueEquipped: { group: 'Gift of the Wild Gods', max: 1 } })).toEqual(['Unique-Equipped: Gift of the Wild Gods (1)'])
    expect(lines({ type: 'Mount', accountWide: true, requiredLevel: 60, riding: 'Journeyman' })).toEqual([
      'Mount',
      'Requires level 60',
      'Requires Journeyman Riding',
    ])
    expect(tooltip({ id: 1, name: 'Thing', type: 'Mount', accountWide: true }, i18n.t).lines[0]?.[2]).toEqual({ note: '(Account-wide)' })
    expect(tooltip({ id: 1, name: 'Thing', type: 'Toy' }, i18n.t).lines[0]?.[2]).toEqual({ blue: true })
    expect(lines({ type: 'Recipe', profession: { id: 'blacksmithing', skill: 300, specialization: 'armorsmith' } })).toEqual([
      'Recipe',
      'Requires Blacksmithing (300)',
      'Requires Armorsmith',
    ])
    for (const { id, specializations } of PROFESSIONS)
      for (const s of specializations ?? []) expect(lines({ profession: { id, specialization: s } })[1]).toMatch(/^Requires [A-Z][A-Za-z ]+$/)
    expect(lines({ profession: { id: 'engineering', specialization: 'gnomish' } })).toContain('Requires Gnomish Engineer')
    expect(lines({ profession: { id: 'tailoring' } })).toEqual(['Requires Tailoring'])
    expect(lines({ type: 'Bag', bagSlots: 18 })).toEqual(['18 Slot Bag'])
    expect(lines({ type: 'Soul Bag', bagSlots: 28 })).toEqual(['28 Slot Soul Bag'])
    expect(lines({ type: 'Quest item', startsQuest: true })).toEqual(['This Item Begins a Quest'])
  })

  it('say the same about an item in every raid that has it', () => {
    const seen = new Map<number, Drop>()
    for (const id of ids) {
      const guide = raidGuide(id)!
      for (const { dropChance: _, ...d } of [...Object.values(guide.bosses).flatMap((b) => b.drops), ...guide.trash]) {
        expect(d, `${id}: ${d.name}`).toEqual(seen.get(d.id) ?? d)
        seen.set(d.id, d)
      }
    }
  })

  it('never say the same thing twice', () => {
    for (const id of ids) {
      const guide = raidGuide(id)!
      for (const d of [...Object.values(guide.bosses).flatMap((b) => b.drops), ...guide.trash]) {
        const lines = tooltip(d, i18n.t).lines.map(([left]) => left)
        expect(new Set(lines).size, `${d.name}: ${lines.join(', ')}`).toBe(lines.length)
      }
    }
  })

  it("have the head of Onyxia for the guild's faction", () => {
    const heads = (faction: Faction | '') =>
      factionDrops(raidGuide('onyxias-lair')!.bosses['onyxia']!.drops, faction)
        .filter((d) => d.name === 'Head of Onyxia')
        .map((d) => d.id)
    expect(heads('horde')).toEqual([18422])
    expect(heads('alliance')).toEqual([18423])
    expect(heads('')).toEqual([18423])
  })

  it('are only there for raids', () => {
    expect(raidGuide('scholomance')).toBeUndefined()
    expect(raidGuide('constructor')).toBeUndefined()
  })
})

describe('searchDrops', () => {
  const drops = [
    { id: 1, name: 'Stormhelm', slot: 'Head' as const, type: 'Plate' as const },
    { id: 2, name: 'Corrupted Helm of the Warden', type: 'Head tier token' as const, classes: ['mage' as const] },
  ]
  it.each([
    ['', [1, 2]],
    ['head', [1, 2]],
    ['PLATE  head', [1]],
    ['mage', [2]],
    ['sword', []],
  ])('finds %j', (text, ids) => {
    expect(searchDrops(drops, text).map((d) => d.id)).toEqual(ids)
  })
})
