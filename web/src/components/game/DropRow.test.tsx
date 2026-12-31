import { renderToStaticMarkup } from 'react-dom/server'
import { describe, expect, it } from 'vitest'
import { addStrings } from '@/i18n'
import strings from '@/i18n/raid.json'
import { ItemCard } from './DropRow'

addStrings(strings)

describe('ItemCard', () => {
  const card = (dropChance?: number) =>
    renderToStaticMarkup(
      <ItemCard drop={{ id: 1, name: 'Plans: Thing', flavor: 'Old.', reagents: [{ name: 'Bar', count: 2 }], ...(dropChance && { dropChance }) }} />,
    )

  it.each([12.5, 0.02, 100])('ends with a drop chance of %d%%', (chance) => {
    expect(card(chance).replace(/<[^>]+>/g, '')).toMatch(new RegExp(`Requires Bar \\(2\\)Drop chance: ${chance}%$`))
  })

  it('points out chase items', () => {
    const level = (itemLevel: number) => renderToStaticMarkup(<ItemCard drop={{ id: 1, name: 'Thing', itemLevel }} />)
    expect(level(75)).toContain('Chase item')
    expect(level(72)).not.toContain('Chase item')
  })

  it('leaves out an unknown drop chance', () => {
    expect(card()).not.toContain('Drop chance')
  })
})
