import { PROFESSIONS } from '@/lib/professions'
import { CLASS_SPECS } from '@/lib/specs'
import { readdirSync, readFileSync, statSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import main from './en.json'
import raid from './raid.json'
import settings from './settings.json'

const en = { ...main, ...settings, ...raid, raids: { ...main.raids, ...raid.raids } }

function walk(dir: string, out: string[] = []) {
  for (const name of readdirSync(dir)) {
    const p = join(dir, name)
    if (statSync(p).isDirectory()) walk(p, out)
    else if (/\.(ts|tsx)$/.test(name) && !/\.test\./.test(name)) out.push(p)
  }
  return out
}

function has(key: string) {
  const lookup = (k: string) =>
    k.split('.').reduce<unknown>((node, part) => (node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined), en)
  return typeof lookup(key) === 'string' || typeof lookup(`${key}_other`) === 'string'
}

describe('i18n', () => {
  const files = walk(join(__dirname, '..'))
  const used = new Set<string>()
  for (const f of files) {
    const src = readFileSync(f, 'utf8')
    for (const m of src.matchAll(/\bt\(\s*'([a-zA-Z0-9_.-]+)'/g)) used.add(m[1] as string)
    for (const m of src.matchAll(/labelKey: '([a-zA-Z.]+)'/g)) used.add(m[1] as string)
    for (const m of src.matchAll(/'(validation\.[a-zA-Z]+)'/g)) used.add(m[1] as string)
  }

  it('finds the keys used in source', () => {
    expect(used.size).toBeGreaterThan(300)
  })

  it.each([...used].sort())('has a translation for %s', (key) => {
    expect(has(key)).toBe(true)
  })

  it('covers dynamic key families', () => {
    const families: Record<string, string[]> = {
      'calendar.views': ['month', 'week', 'day', 'agenda'],
      roles: ['viewer', 'writer', 'admin'],
      'event.status': ['confirmed', 'tentative'],
      'game.classes': ['druid', 'hunter', 'mage', 'paladin', 'priest', 'rogue', 'shaman', 'warlock', 'warrior'],
      'game.roles': ['tank', 'healer', 'dps'],
      'game.professions': PROFESSIONS.map((p) => p.id),
      'game.specializations': PROFESSIONS.flatMap((p) => p.specializations ?? []),
      'game.specs': Object.values(CLASS_SPECS).flatMap((l) => l.map((s) => s.name)),
      'roster.status': ['going', 'late', 'tentative', 'bench', 'absent'],
      'roster.answers': ['going', 'late', 'tentative', 'absent'],
      'roster.groups': ['tank', 'healer', 'dps', 'standby', 'tentative', 'bench', 'absent'],
      'raids.columns': ['name', 'levels', 'zone', 'players'],
      'recurrence.every': ['daily', 'weekly', 'monthly', 'yearly'],
      'recurrence.units': ['daily', 'weekly', 'monthly', 'yearly'],
      'recurrence.nth': ['1', '2', '3', '4', '-1'],
      'inbox.kinds': [
        'comment_reply',
        'comment_mention',
        'signup_promoted',
        'signup_changed',
        'signup_removed',
        'watch_updated',
        'watch_comments',
        'watch_signups',
        'watch_deleted',
        'watch_cancelled',
      ],
      'settings.botProblems': ['token', 'server', 'endpoint', 'unreachable'],
      'activity.subjects': ['event', 'signup', 'comment', 'attachment', 'tag', 'user', 'settings', 'theme'],
      'event.fields': [
        'title',
        'description',
        'location',
        'softReserveUrl',
        'plannedBosses',
        'entrance',
        'start',
        'end',
        'timeZone',
        'rrule',
        'status',
        'tags',
        'runType',
        'instanceId',
        'lootSystem',
        'guildRun',
        'discordHidden',
        'discordChannelId',
      ],
    }
    for (const [prefix, names] of Object.entries(families)) for (const n of names) expect(has(`${prefix}.${n}`), `${prefix}.${n}`).toBe(true)
  })
})
