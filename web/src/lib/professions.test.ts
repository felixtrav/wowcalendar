import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'
import { PROFESSIONS } from './professions'

it('has the same professions and specializations as the server', () => {
  const go = readFileSync('../internal/wow/wow.go', 'utf8')
  const block = /var professions = [^{]*\{\n(.*?)\n\}/s.exec(go)?.[1] ?? ''
  const server = [...block.matchAll(/\{"([\w-]+)", (.*)\},/g)].map((m) => [m[1], [...(m[2] ?? '').matchAll(/"([\w-]+)"/g)].map((s) => s[1])])
  expect(PROFESSIONS.map((p) => [p.id, p.specializations ?? []])).toEqual(server)
})
