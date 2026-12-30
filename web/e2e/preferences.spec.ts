import { expect, test } from '@playwright/test'
import { api, signedInContext } from './helpers'

test('preferences save immediately and change how the calendar renders', async ({ browser }) => {
  const { context, page } = await signedInContext(browser, 'carol')
  await page.goto('/preferences')
  await page.getByRole('radio', { name: '24-hour' }).click()
  await page.getByLabel('Week starts on').selectOption({ label: 'Sunday' })
  await page.getByLabel('Default view').selectOption({ label: 'Week' })

  await expect
    .poll(async () => (await api<{ preferences: { clock24h: boolean; weekStart: number; defaultView: string } }>(page, 'GET', '/api/me')).preferences)
    .toMatchObject({ clock24h: true, weekStart: 0, defaultView: 'week' })

  // The game's pictures replace the simple icons.
  const pictures = page.getByTestId('icon-preview').locator('img')
  await expect(pictures).toHaveCount(0)
  await page.getByRole('radio', { name: 'In-game' }).click()
  await expect(pictures).toHaveCount(3)
  await expect.poll(() => pictures.evaluateAll((all) => all.every((i) => (i as HTMLImageElement).naturalWidth > 0))).toBe(true)

  // A fresh visit opens the week view, starting on Sunday, with 24-hour times.
  await page.goto('/')
  await expect(page.getByRole('radio', { name: 'Week', checked: true })).toBeVisible()
  await expect(page.locator('.fc-col-header-cell, [role="columnheader"]').first()).toContainText(/Sun/i)
  await expect(page.getByText('13:00').first()).toBeVisible()

  // Restore defaults for other tests.
  await api(page, 'PUT', '/api/me/preferences', {
    themeId: 'default',
    colorMode: 'system',
    timeZone: '',
    weekStart: 1,
    clock24h: false,
    defaultView: 'month',
    gameIcons: false,
  })
  await context.close()
})
