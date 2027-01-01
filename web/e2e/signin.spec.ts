import { expect, test, type Page } from '@playwright/test'
import { login, signedInContext, waitForCalendar } from './helpers'

test('signing in lands on the calendar', async ({ page }) => {
  await login(page, 'alice')
  await waitForCalendar(page)
  await expect(page).toHaveURL(/view=\w+/)
  await expect(page.getByRole('radiogroup', { name: 'Calendar view' })).toBeVisible()
  await expect(page.getByRole('heading', { level: 1 })).not.toBeEmpty()
  // Admin items are visible for an admin.
  await expect(page.getByRole('link', { name: 'Manage members' })).toBeVisible()
})

test('someone outside the guild Discord is turned away', async ({ page }) => {
  await page.goto('/auth/login?return=/')
  await page.getByRole('link', { name: /eve/i }).click()
  await expect(page.getByText(/Discord server/i).first()).toBeVisible()
  expect((await page.request.get('/api/me')).status()).toBe(401)
})

test('viewers do not see writer or admin controls', async ({ page }) => {
  await login(page, 'carol')
  await waitForCalendar(page)
  await expect(page.getByRole('button', { name: 'New run' })).toHaveCount(0)
  await expect(page.getByRole('link', { name: 'Manage members' })).toHaveCount(0)
})

test('the sidebar expands under a click without losing it', async ({ browser }) => {
  // Presses a link of the collapsed sidebar and lets go once it has expanded.
  const slowClick = async (page: Page, name: string) => {
    const nav = page.getByRole('navigation', { name: 'Main navigation' }).first()
    await page.mouse.move(700, 400)
    await expect.poll(async () => (await nav.boundingBox())?.width).toBeLessThan(60)
    const box = (await nav.getByRole('link', { name }).boundingBox())!
    await page.mouse.move(box.x + box.width / 2, box.y + box.height / 2)
    await page.mouse.down()
    await expect.poll(async () => (await nav.boundingBox())?.width).toBeGreaterThan(200)
    await page.mouse.up()
  }
  const { page } = await signedInContext(browser, 'alice')
  await slowClick(page, 'Dungeons & raids')
  await expect(page).toHaveURL(/\/raids/)
  // Below the admin heading, which only shows when expanded. The sidebar stays open while it has the focus.
  await page.reload()
  await slowClick(page, 'Trash')
  await expect(page).toHaveURL(/\/trash/)

  const visitor = await browser.newPage()
  await visitor.goto('/raids')
  await slowClick(visitor, 'Sign in with Discord')
  await expect(visitor).not.toHaveURL(/\/raids$/)
})
