import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { describe, expect, it } from 'vitest'
import { BUILTIN_THEMES, compileTheme, contrastReport, MIN_CONTRAST, validateTheme } from './compile'
import { contrastRatio, mix } from './contrast'

describe('shipped themes meet WCAG 2.2 AA contrast', () => {
  for (const theme of BUILTIN_THEMES) {
    for (const mode of ['light', 'dark'] as const) {
      describe(`${theme.id} / ${mode}`, () => {
        const vars = compileTheme(theme)[mode]
        for (const { label, ratio } of contrastReport(vars)) {
          it(`${label} ≥ ${MIN_CONTRAST}:1 (got ${ratio.toFixed(2)})`, () => {
            expect(ratio).toBeGreaterThanOrEqual(MIN_CONTRAST)
          })
        }
      })
    }
  }

  it.each(BUILTIN_THEMES.flatMap((theme) => (['light', 'dark'] as const).map((mode) => [theme, mode] as const)))(
    'run chips stay readable on $id %s',
    (theme, mode) => {
      const vars = compileTheme(theme)[mode]
      const css = readFileSync(join(__dirname, '..', 'index.css'), 'utf8')
      const block = new RegExp(`\\nhtml${mode === 'dark' ? '\\.dark' : ''} \\{([^}]*)\\}`).exec(css)?.[1] ?? ''
      const colors = [...block.matchAll(/--run-[a-z0-9-]+: (#[0-9a-f]{6})/g)].map((m) => m[1] as string)
      expect(colors).toHaveLength(5)
      // .wc-run tints the card with 22% of the run color (34% on hover) under the theme's foreground.
      for (const c of colors)
        for (const tint of [0.22, 0.34])
          expect(contrastRatio(vars['--foreground'] as string, mix(c, vars['--card'] as string, 1 - tint))).toBeGreaterThanOrEqual(MIN_CONTRAST)
    },
  )

  it('theme files pass the same schema validation as uploads', () => {
    for (const theme of BUILTIN_THEMES) {
      const { builtin: _b, ...json } = theme
      expect(validateTheme(json)).toEqual([])
    }
  })

  it('contrast math matches known values', () => {
    expect(contrastRatio('#000000', '#ffffff')).toBeCloseTo(21, 5)
    expect(contrastRatio('#ffffff', '#ffffff')).toBeCloseTo(1, 5)
    expect(contrastRatio('#777777', '#ffffff')).toBeCloseTo(4.48, 2)
  })
})
