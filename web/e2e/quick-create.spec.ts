import { expect, test } from '@playwright/test'
import { eventChip, gotoWeek, login, midWeekDate, slotPoint } from './helpers'

// These use a week no other spec touches: they drag over a slot, which needs it empty.
test('a writer creates an event by dragging across empty slots', async ({ page }) => {
  await login(page, 'bob')
  const date = midWeekDate(3)
  await gotoWeek(page, date)

  const from = await slotPoint(page, date, '09:00:00')
  const to = await slotPoint(page, date, '10:30:00')
  await page.mouse.move(from.x, from.y)
  await page.mouse.down()
  await page.mouse.move(to.x, to.y, { steps: 8 })
  await page.mouse.up()

  const popover = page.getByRole('dialog', { name: 'New run' })
  await expect(popover).toBeVisible()
  // Runs are named after their destination.
  const title = 'Scholomance'
  await popover.getByLabel('Run type').selectOption('dungeon-5')
  // Names only, without levels.
  await expect(popover.getByLabel('Destination').locator('option[value=scholomance]')).toHaveText('Scholomance')
  await popover.getByLabel('Destination').selectOption('scholomance')
  const created = page.waitForResponse((r) => r.url().endsWith('/api/events') && r.request().method() === 'POST')
  await popover.getByRole('button', { name: 'Schedule run' }).click()
  expect((await created).status()).toBe(201)

  await expect(eventChip(page, title)).toBeVisible()
  // Survives a reload (it was saved, not just drawn).
  await page.reload()
  await expect(eventChip(page, title)).toBeVisible()
})

test('"More options" opens the full form', async ({ page }) => {
  await login(page, 'bob')
  const date = midWeekDate(3)
  await gotoWeek(page, date)
  const p = await slotPoint(page, date, '15:00:00')
  await page.mouse.click(p.x, p.y)
  const popover = page.getByRole('dialog', { name: 'New run' })
  await expect(popover).toBeVisible()
  await popover.getByLabel('Run type').selectOption('raid-20')
  await popover.getByLabel('Destination').selectOption('hyjal-summit')
  await popover.getByRole('button', { name: 'More options' }).click()
  const panel = page.getByRole('complementary', { name: 'New run' })
  await expect(panel.getByLabel('Run type')).toHaveValue('raid-20')
  await expect(panel.getByLabel('Destination')).toHaveValue('hyjal-summit')
  await expect(panel.getByLabel('Custom name')).toHaveAttribute('placeholder', 'Hyjal Summit')
  // The end follows the start.
  await panel.getByLabel('Start time').fill('20:00')
  await expect(panel.getByLabel('End time')).toHaveValue('23:00')
  await expect(panel.getByText(/Anyone can see the run type/)).toBeVisible()
  await expect(panel.getByLabel('Repeats')).toBeVisible()
})
