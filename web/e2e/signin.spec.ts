import { expect, test } from '@playwright/test'
import { login, waitForCalendar } from './helpers'

test('signing in lands on the calendar', async ({ page }) => {
  await login(page, 'alice')
  await waitForCalendar(page)
  await expect(page).toHaveURL(/view=\w+/)
  await expect(page.getByRole('radiogroup', { name: 'Calendar view' })).toBeVisible()
  await expect(page.getByRole('heading', { level: 1 })).not.toBeEmpty()
  // Admin items are visible for an admin.
  await expect(page.getByRole('link', { name: 'Members' })).toBeVisible()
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
  await expect(page.getByRole('link', { name: 'Members' })).toHaveCount(0)
})
