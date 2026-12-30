import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { z } from 'zod'
import { CLASS_SPECS } from '@/lib/specs'
import i18n, { addStrings } from '@/i18n'
import strings from '@/i18n/raid.json'
import { ATTRIBUTES, iconUrl, pageUrl, raidGuide, SCHOOLS, searchDrops, SLOTS, tooltip, TYPES } from './raidLoot'

const catalog = readFileSync(join(__dirname, '../../../internal/wow/wow.go'), 'utf8')
const ids = [...catalog.matchAll(/\{"([a-z-]+)", "[^"]+", "[^"]+", Raid,/g)].map((m) => m[1] as string)

addStrings(strings)

const text = z.string().regex(/^\S(.*\S)?$/)
const whole = z.number().int()
const above0 = whole.positive()
/** Everything an item can have; a misspelled field or value fails. */
const Item = z.strictObject({
  id: above0,
  name: text,
  quality: z.enum(['uncommon', 'rare', 'epic', 'legendary']).optional(),
  itemLevel: above0.optional(),
  requiredLevel: above0.optional(),
  unique: z.boolean().optional(),
  binds: z.enum(['pickup', 'equip', 'quest']).optional(),
  slot: z.enum(SLOTS).optional(),
  type: z.enum(TYPES).optional(),
  classes: z
    .array(z.enum(Object.keys(CLASS_SPECS)))
    .min(1)
    .optional(),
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
        for (const d of boss.drops) if (d.icon) expect(iconUrl(d.icon), d.name).toBeTruthy()
        expect(new Set(boss.drops.map((d) => d.id)).size).toBe(boss.drops.length)
      }
      for (const d of guide.trash) if (d.icon) expect(iconUrl(d.icon), d.name).toBeTruthy()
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
