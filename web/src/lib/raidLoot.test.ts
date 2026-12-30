import { readdirSync, readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { iconUrl, pageUrl, raidGuide, searchDrops } from './raidLoot'

const catalog = readFileSync(join(__dirname, '../../../internal/wow/wow.go'), 'utf8')
const ids = [...catalog.matchAll(/\{"([a-z-]+)", "[^"]+", "[^"]+", Raid,/g)].map((m) => m[1] as string)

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

  it('are only there for raids', () => {
    expect(raidGuide('scholomance')).toBeUndefined()
    expect(raidGuide('constructor')).toBeUndefined()
  })
})

describe('searchDrops', () => {
  const drops = [
    { id: 1, name: 'Stormhelm', kind: 'Plate Head' },
    { id: 2, name: 'Corrupted Helm of the Warden', kind: 'Head tier token', classes: ['mage' as const] },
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
