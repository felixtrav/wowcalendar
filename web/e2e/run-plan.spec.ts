import { expect, test } from '@playwright/test'
import { api, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

const day = (n: number) => new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10)

test('every week of a repeating run gets its own soft reserve sheet', async ({ browser }) => {
  const { page, context } = await signedInContext(browser, 'bob')
  const ev = await api<ApiEvent>(page, 'POST', '/api/events', {
    title: uniqueTitle('Weekly reserves'),
    runType: 'raid-20',
    instanceId: 'hyjal-summit',
    start: `${day(2)}T20:00:00`,
    end: `${day(2)}T23:00:00`,
    timeZone: 'UTC',
    rrule: `FREQ=WEEKLY;BYDAY=${['SU', 'MO', 'TU', 'WE', 'TH', 'FR', 'SA'][new Date(day(2)).getUTCDay()]}`,
    lootSystem: 'soft-reserve',
  })
  const week = (n: number) => `/events/${ev.id}?occurrence=${encodeURIComponent(`${day(2 + 7 * n)}T20:00:00Z`)}`
  for (const n of [0, 1]) {
    await page.goto(week(n))
    await page.getByRole('button', { name: 'Edit' }).click()
    await expect(page.getByLabel('Soft reserve sheet')).toHaveValue('')
    await expect(page.getByText('Every other night gets its own link.')).toBeVisible()
    await page.getByLabel('Soft reserve sheet').fill(`https://softres.it/raid/week${n}`)
    // A link is only ever for one night, so nobody is asked which ones to change.
    await page.getByRole('button', { name: 'Save' }).click()
    await expect(page.getByRole('link', { name: `softres.it/raid/week${n}` })).toBeVisible()
    await expect(page.getByText('This night was changed from the series.')).toHaveCount(0)
  }
  await page.goto(week(0))
  await expect(page.getByRole('link', { name: 'softres.it/raid/week0' })).toBeVisible()
  await page.goto(week(2))
  await expect(page.getByRole('heading', { level: 1, name: ev.title })).toBeVisible()
  await expect(page.getByRole('link', { name: /softres/ })).toHaveCount(0)
  await context.close()
})
