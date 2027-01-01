import { expect, test } from '@playwright/test'
import { api, createEvent, eventChip, gotoWeek, midWeekDate, signedInContext, uniqueTitle } from './helpers'

test('visitors see what is planned, but never who is going', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const title = uniqueTitle('Dragon night')
  const ev = await createEvent(bob.page, title, midWeekDate(1), 18, 3)
  await api(bob.page, 'PATCH', `/api/events/${ev.id}`, { location: 'Secret stone', description: 'Secret strategy' }, { 'If-Match': String(ev.version) })
  await api(bob.page, 'PUT', `/api/events/${ev.id}/signups/me`, {
    characterName: 'Ironbraid Stone',
    class: 'warrior',
    spec: 'protection',
    status: 'going',
    note: '',
  })

  const visitor = await browser.newContext()
  const page = await visitor.newPage()
  const bodies: Promise<string>[] = []
  page.on('response', (r) => {
    if (r.url().includes('/api/')) bodies.push(r.text().catch(() => ''))
  })
  await gotoWeek(page, midWeekDate(1))
  await expect(page.getByRole('button', { name: 'New run' })).toHaveCount(0)
  await eventChip(page, title).click()
  const panel = page.getByRole('complementary', { name: title })
  await expect(panel.getByText('Dustwallow Marsh')).toBeVisible()
  await expect(panel.getByText(/6 to 9 PM/).first()).toBeVisible()
  await expect(panel.getByRole('link', { name: 'Sign in with Discord' })).toBeVisible()
  await expect(panel.getByRole('tab')).toHaveCount(0)
  expect((await Promise.all(bodies)).join('')).not.toMatch(/Ironbraid|Bob|Secret/)

  // Neither do the members' endpoints answer without a session.
  for (const path of [
    '/api/events?from=2027-01-01T00:00:00Z&to=2027-02-01T00:00:00Z',
    `/api/events/${ev.id}`,
    `/api/events/${ev.id}/signups`,
    `/api/events/${ev.id}/comments`,
  ])
    expect((await page.request.get(path)).status(), path).toBe(401)

  // Pages for members ask to sign in.
  await page.goto('/inbox')
  await expect(page.getByRole('heading', { name: 'Guild members only' })).toBeVisible()

  await visitor.close()
  await bob.context.close()
})

test('signing in from a run comes back to its roster', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const ev = await createEvent(bob.page, uniqueTitle('Join us'))
  const visitor = await browser.newContext()
  const page = await visitor.newPage()
  await page.goto(`/?event=${ev.id}`)
  await page.getByRole('complementary', { name: ev.title }).getByRole('link', { name: 'Sign in with Discord' }).click()
  await page.getByRole('link', { name: /carol/i }).click()
  await expect(page.getByRole('complementary', { name: ev.title }).getByRole('tab', { name: 'Roster', selected: true })).toBeVisible()
  await visitor.close()
  await bob.context.close()
})

test('times switch between server time and your own', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const title = uniqueTitle('Zones')
  await createEvent(bob.page, title, midWeekDate(), 18, 3)
  const visitor = await browser.newContext({ timezoneId: 'America/Los_Angeles' })
  const page = await visitor.newPage()
  await gotoWeek(page)
  await expect(eventChip(page, title)).toContainText('6:00')
  await page.getByRole('radio', { name: 'My time' }).click()
  await expect(eventChip(page, title)).toContainText('3:00')
  // Remembered on this device.
  await page.reload()
  await expect(eventChip(page, title)).toContainText('3:00')
  await visitor.close()
  await bob.context.close()
})

test('calendar feeds are gone', async ({ request }) => {
  expect((await request.get('/ics/an-old-token.ics')).status()).toBe(404)
  expect((await request.get('/api/me/feed-token')).status()).toBe(404)
})
