import { expect, test } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

test('a run opens as a page of its own, with everything on it', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const ev = await createEvent(bob.page, uniqueTitle('Full page'), midWeekDate(1))
  await bob.page.goto(`/?event=${ev.id}`)
  const panel = bob.page.getByRole('complementary', { name: ev.title })
  const opened = bob.context.waitForEvent('page')
  await panel.getByRole('link', { name: 'Open in a new tab' }).click()
  const page = await opened
  await expect(page).toHaveURL(new RegExp(`/events/${ev.id}$`))
  await expect(page.getByRole('heading', { level: 1, name: ev.title })).toBeVisible()
  await expect(page).toHaveTitle(new RegExp(ev.title))

  // Others' sign-ups and comments show up live.
  await carol.page.goto(`/events/${ev.id}`)
  await expect(carol.page.getByRole('button', { name: 'Edit' })).toHaveCount(0)
  await carol.page
    .getByLabel('Class')
    .or(carol.page.getByLabel('Character', { exact: true }))
    .first()
    .waitFor()
  await api(carol.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: 'Pagecarol Stone', class: 'mage', spec: 'frost', status: 'going', note: '' })
  await expect(page.getByRole('region', { name: 'Roster' }).getByText('Pagecarol')).toBeVisible()
  await carol.page.getByRole('combobox', { name: 'New comment' }).fill('Nice page')
  await carol.page.getByRole('button', { name: 'Comment', exact: true }).click()
  await expect(page.getByRole('region', { name: 'Comments' }).getByText('Nice page')).toBeVisible()

  // Editing happens in place.
  const renamed = uniqueTitle('Renamed page')
  await page.getByRole('button', { name: 'Edit' }).click()
  await page.getByLabel('Custom name').fill(renamed)
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByRole('heading', { level: 1, name: renamed })).toBeVisible()
  await expect(carol.page.getByRole('heading', { level: 1, name: renamed })).toBeVisible()

  // Back to the calendar, with the run open.
  await page.getByRole('link', { name: 'Back to calendar' }).click()
  await expect(page.getByRole('complementary', { name: renamed })).toBeVisible()

  await page.goto('/events/no-such-run')
  await expect(page.getByRole('heading', { name: 'Run not found' })).toBeVisible()
})

test('the page shows server time by that name, and the reserve sheet with the loot system', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const day = new Date(Date.now() + 2 * 86_400_000).toISOString().slice(0, 10)
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Reserves'),
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    start: `${day}T19:00:00`,
    end: `${day}T22:00:00`,
    timeZone: 'America/New_York',
    lootSystem: 'soft-reserve',
    softReserveUrl: 'https://softres.it/raid/abc123',
  })
  await bob.page.goto(`/events/${ev.id}`)
  const facts = bob.page.getByRole('main').getByRole('definition')
  await expect(facts.filter({ hasText: '7 to 10 PM Server Time' })).toHaveCount(1)
  // Bob's own clock is the server's, so there is nothing to add.
  await expect(bob.page.getByText('Local Time')).toHaveCount(0)
  await expect(facts.filter({ hasText: "Onyxia's Lair" })).toContainText('Drakefire Amulet')
  await expect(facts.filter({ hasText: 'Soft reserve' }).getByRole('link', { name: 'softres.it/raid/abc123' })).toBeVisible()
  await expect(bob.page.getByRole('term').filter({ hasText: 'Soft reserve sheet' })).toHaveCount(0)
  await expect(bob.page.getByText('New York')).toHaveCount(0)

  // Someone further west also sees their own time, after server time.
  const west = await browser.newContext({ timezoneId: 'America/Los_Angeles' })
  const visitor = await west.newPage()
  await visitor.goto(`/events/${ev.id}`)
  await expect(visitor.getByRole('definition').first()).toHaveText(/\d7 to 10 PM Server Time4 to 7 PM Local Time$/)
  await west.close()
  await bob.context.close()
})

test('roster lines and reserve links that are too long scroll on one line', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const page = bob.page
  await page.setViewportSize({ width: 1440, height: 900 })
  const ev = await createEvent(page, uniqueTitle('Long lines'), midWeekDate(1))
  await api(
    page,
    'PATCH',
    `/api/events/${ev.id}`,
    { softReserveUrl: 'https://softres.it/raid/abc123-a-sheet-with-quite-a-long-address' },
    { 'If-Match': `${ev.version}` },
  )
  const signup = {
    characterName: 'Longbob Stone',
    class: 'druid',
    spec: 'feral-tank',
    status: 'tentative',
    note: 'Here until the last boss, then off to bed',
  }
  await api(page, 'PUT', `/api/events/${ev.id}/signups/me`, signup)
  await page.goto(`/events/${ev.id}`)
  const line = (text: string) => page.locator('.scroll-text', { hasText: text })
  const moving = (text: string) => line(text).evaluate((n) => n.getAnimations({ subtree: true }).length)
  const link = page.getByRole('link', { name: 'softres.it/raid/abc123' })
  await expect(line('softres.it')).toHaveAttribute('data-long')
  expect((await link.boundingBox())!.height).toBeLessThan(24)
  await expect(line('until the last boss')).toHaveAttribute('data-long')
  expect(await moving('softres.it')).toBe(0)
  await link.hover()
  expect(await moving('softres.it')).toBe(1)
  expect(await moving('until the last boss')).toBe(0)
  await page.getByTestId('signup-row').hover()
  expect(await moving('until the last boss')).toBe(1)
  await bob.context.close()
})

test('a repeating run opens on one of its nights', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const page = bob.page
  const day = (n: number) => new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10)
  const ev = await api<ApiEvent>(page, 'POST', '/api/events', {
    title: uniqueTitle('Weekly page'),
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    start: `${day(2)}T20:00:00`,
    end: `${day(2)}T23:00:00`,
    timeZone: 'UTC',
    rrule: 'FREQ=WEEKLY',
  })
  const second = `${day(9)}T20:00:00Z`
  const night = `/events/${ev.id}?occurrence=${encodeURIComponent(second)}`
  await api(page, 'PATCH', `/api/events/${ev.id}?scope=this&occurrence=${encodeURIComponent(second)}`, { location: 'Second stone' }, { 'If-Match': '1' })

  await page.goto(`/events/${ev.id}`)
  await expect(page.getByRole('heading', { level: 1, name: ev.title })).toBeVisible()
  await expect(page.getByRole('region', { name: 'Roster' }).getByRole('progressbar')).toBeVisible()
  await expect(page.getByText('Second stone')).toHaveCount(0)
  await page.goto(night)
  await expect(page.getByText('Second stone')).toBeVisible()

  // Moving the whole series leaves that address behind; the page follows the run.
  await page.getByRole('button', { name: 'Edit' }).click()
  await page.getByLabel('Start time').fill('21:00')
  await page.getByRole('button', { name: 'Save' }).click()
  await page.getByRole('radio', { name: 'All nights' }).click()
  await page.getByRole('dialog').getByRole('button', { name: 'Save' }).click()
  await expect(page).toHaveURL(new RegExp(`/events/${ev.id}$`))
  await page.goto(night)
  await expect(page.getByText(/no longer part of the series/)).toBeVisible()
  await page.getByRole('link', { name: 'Show the next night' }).click()
  await expect(page.getByRole('heading', { level: 1, name: ev.title })).toBeVisible()
})

test('visitors get the public side of a run page', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const ev = await createEvent(bob.page, uniqueTitle('Open door'))
  await api(bob.page, 'PATCH', `/api/events/${ev.id}`, { location: 'Secret stone' }, { 'If-Match': String(ev.version) })
  const visitor = await browser.newContext()
  const page = await visitor.newPage()
  await page.goto(`/events/${ev.id}`)
  await expect(page.getByRole('heading', { level: 1, name: ev.title })).toBeVisible()
  await expect(page.getByText('Secret stone')).toHaveCount(0)
  await page.getByRole('main').getByRole('link', { name: 'Sign in with Discord' }).click()
  await page.getByRole('link', { name: /carol/i }).click()
  await expect(page).toHaveURL(new RegExp(`/events/${ev.id}$`))
  await expect(page.getByRole('definition').filter({ hasText: 'Secret stone' })).toBeVisible()
  await visitor.close()
})
