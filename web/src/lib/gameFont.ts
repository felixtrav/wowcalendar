/**
 * The game's font is commercial, so the repository doesn't have it. A copy at
 * src/fonts/wow-font.otf is built in; without one, Philosopher is used.
 */
const files = import.meta.glob<string>('../fonts/wow-font.otf', { eager: true, import: 'default', query: '?url&no-inline' })
const url = Object.values(files)[0]

// It has one weight, which stands for bold too: the game's names aren't bold.
// Its own line metrics put the text above the middle of the line.
if (url && 'FontFace' in window)
  document.fonts.add(
    new FontFace('WoW Font', `url("${url}")`, { weight: '400 700', display: 'swap', ascentOverride: '94%', descentOverride: '28%', lineGapOverride: '0%' }),
  )
