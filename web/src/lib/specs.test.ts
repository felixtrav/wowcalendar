import { readFileSync } from 'node:fs'
import { expect, it } from 'vitest'
import { CLASS_SPECS } from './specs'

it('has the same specs as the server', () => {
  const go = readFileSync('../internal/wow/wow.go', 'utf8')
  const block = /var classSpecs = [^{]*\{\n(.*?)\n\}/s.exec(go)?.[1] ?? ''
  const server = Object.fromEntries(
    [...block.matchAll(/"(\w+)":\s+\{(.*)\},/g)].map((m) => [m[1], [...(m[2] ?? '').matchAll(/\{"([\w-]+)", "(\w+)"\}/g)].map((s) => `${s[1]} ${s[2]}`)]),
  )
  expect(Object.fromEntries(Object.entries(CLASS_SPECS).map(([c, l]) => [c, l.map((s) => `${s.id} ${s.role}`)]))).toEqual(server)
})
