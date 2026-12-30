#!/usr/bin/env node
// Draws the emoji the Discord bot uploads: each spec's icon on its class's color.
// Run after changing an icon in src/lib/specs.ts: npm run gen:emoji
import { mkdirSync, writeFileSync } from 'node:fs'
import { join } from 'node:path'
import { chromium } from '@playwright/test'
import { CLASS_SPECS } from '../src/lib/specs.ts'

// The colors the game gives classes.
const COLORS = {
  druid: '#ff7c0a',
  hunter: '#aad372',
  mage: '#3fc7eb',
  paladin: '#f48cba',
  priest: '#ffffff',
  rogue: '#fff468',
  shaman: '#0070dd',
  warlock: '#8788ee',
  warrior: '#c69b6d',
}
const out = join(import.meta.dirname, '..', '..', 'internal', 'discordbot', 'emoji')
mkdirSync(out, { recursive: true })

const browser = await chromium.launch()
const page = await browser.newPage({ viewport: { width: 128, height: 128 } })
for (const [cls, specs] of Object.entries(CLASS_SPECS)) {
  for (const spec of specs) {
    // As emojiName in internal/discordbot/emoji.go.
    const name = `${spec.id}-${cls}`.replace(/(^|-)(\w)/g, (_, _dash, c) => c.toUpperCase())
    await page.setContent(`<style>body{margin:0;background:transparent}</style>
      <svg width="128" height="128" viewBox="0 0 128 128" style="display:block">
        <rect x="2" y="2" width="124" height="124" rx="24" fill="${COLORS[cls]}" />
        <svg x="14" y="14" width="100" height="100" viewBox="0 0 512 512"><path d="${spec.icon}" fill="${cls === 'shaman' ? '#fff' : '#17171b'}" /></svg>
      </svg>`)
    writeFileSync(join(out, `${name}.png`), await page.screenshot({ omitBackground: true }))
  }
}
await browser.close()
