import { expect, test } from '@playwright/test'
import { createEvent, eventChip, login, signedInContext, uniqueTitle } from './helpers'

test('officers mark guild days, which look different from in-game events', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const title = uniqueTitle('Break')
  await alice.page.goto('/admin/days')
  const form = alice.page.getByRole('form', { name: 'New guild day' })
  await form.getByLabel('Name').fill(title)
  await form.getByLabel('First day').fill('2027-02-10')
  await form.getByLabel('Last day').fill('2027-02-11')
  await form.getByLabel('Note').fill('No raids this week')
  await form.getByRole('checkbox', { name: 'Repeat every year' }).click()
  await form.getByRole('button', { name: 'Add to calendar' }).click()
  await expect(alice.page.getByRole('list', { name: 'Guild days' }).getByRole('listitem').filter({ hasText: title })).toContainText('every year')

  // Visitors see both kinds, and can hide either.
  const visitor = await browser.newContext()
  const page = await visitor.newPage()
  await page.goto('/?view=week&date=2027-02-10')
  const guild = page.locator('.wc-day-guild:not(button)').filter({ hasText: title })
  const faire = page.locator('.wc-day-world:not(button)').filter({ hasText: 'Darkmoon Faire' })
  await expect(guild.first()).toBeVisible()
  await expect(faire.first()).toBeVisible()
  await faire.first().click()
  await expect(page.getByRole('dialog', { name: 'Darkmoon Faire' })).toContainText('Mulgore')
  await page.keyboard.press('Escape')
  await guild.first().click()
  await expect(page.getByRole('dialog', { name: title })).toContainText('No raids this week')
  await expect(page.getByRole('link', { name: 'Manage guild days' })).toHaveCount(0)
  await page.keyboard.press('Escape')
  await page.getByRole('checkbox', { name: 'In-game events' }).click()
  await expect(faire).toHaveCount(0)
  await page.reload()
  await expect(guild.first()).toBeVisible()
  await expect(faire).toHaveCount(0)

  // Next year the guild day is back.
  await page.goto('/?view=month&date=2028-02-10')
  await expect(guild.first()).toBeVisible()
  await visitor.close()

  await alice.page.getByRole('button', { name: `Delete ${title}` }).click()
  await alice.page.getByRole('alertdialog').getByRole('button', { name: 'Delete' }).click()
  await expect(alice.page.getByRole('button', { name: `Delete ${title}` })).toHaveCount(0)
  await alice.context.close()
})

test('planning a run mentions what else happens that day', async ({ page }) => {
  await login(page, 'bob', '/?plan=onyxias-lair')
  const form = page.getByRole('form', { name: 'Schedule run' })
  await form.getByLabel('Starts').fill('2027-02-10')
  await expect(form.getByTestId('day-notice')).toContainText('Lunar Festival (In-game event)')
  await form.getByLabel('Starts').fill('2027-02-21')
  await expect(form.getByTestId('day-notice')).toContainText('Fishing Extravaganza')
  await form.getByLabel('Starts').fill('2027-02-23')
  await expect(form.getByTestId('day-notice')).toHaveText('')
})

test('a busy week of holidays never hides the runs', async ({ page }) => {
  await login(page, 'bob')
  const title = uniqueTitle('Busy')
  // The Lunar Festival, the Darkmoon Faire and Love is in the Air overlap here.
  await createEvent(page, title, '2027-02-12', 19)
  await page.goto('/?view=month&date=2027-02-12')
  await expect(page.locator('.wc-day-world:not(button)').first()).toBeVisible()
  await expect(eventChip(page, title)).toBeVisible()
})
