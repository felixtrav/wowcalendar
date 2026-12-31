import { expect, test } from '@playwright/test'
import { api, eventChip, login, signedInContext, uniqueTitle } from './helpers'

type Run = { id: string; timeZone: string; start: string; startUtc: string; lootSystem: string }

test.describe('from another time zone', () => {
  test.use({ timezoneId: 'America/Los_Angeles' })

  test('new runs are in server time, or in the time of whoever plans them', async ({ page }) => {
    await login(page, 'bob', '/?plan=onyxias-lair')
    const form = page.getByRole('form', { name: 'Schedule run' })
    await expect(form.getByLabel('Starts')).toBeVisible()
    await expect(page.getByLabel('Time zone', { exact: true })).toHaveCount(0)
    const note = form.getByTestId('time-zone-note')
    await expect(note).toHaveText('Times are in server time.')
    await form.getByLabel('Start time').fill('20:07')
    await expect(form.getByLabel('End time')).toHaveValue('23:07')

    // The clock changes, the moment doesn't.
    const local = form.getByRole('checkbox', { name: /Use my local time zone instead: America\/Los Angeles/ })
    await local.click()
    await expect(form.getByLabel('Start time')).toHaveValue('17:07')
    await expect(form.getByLabel('End time')).toHaveValue('20:07')
    await expect(note).toContainText('8:07 PM server time')
    await local.click()
    await expect(form.getByLabel('Start time')).toHaveValue('20:07')
    await local.click()

    await form.getByLabel('Custom name').fill(uniqueTitle('Pacific'))
    const saved = page.waitForResponse((r) => r.url().endsWith('/api/events') && r.request().method() === 'POST')
    await form.getByRole('button', { name: 'Schedule run' }).click()
    const run = (await (await saved).json()) as Run
    expect(run.timeZone).toBe('America/Los_Angeles')
    expect(run.start).toMatch(/T17:07:00$/)
  })
})

test('the guild has a default loot system, and runs can differ', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const bob = await signedInContext(browser, 'bob')
  const settings = await api<Record<string, unknown>>(alice.page, 'GET', '/api/settings')
  try {
    await alice.page.goto('/admin/settings')
    await alice.page.getByLabel('Default loot system').selectOption({ label: 'Soft reserve' })
    await alice.page.getByRole('button', { name: 'Save' }).click()
    await expect(alice.page.getByText('Settings saved').first()).toBeVisible()

    await bob.page.goto('/?plan=onyxias-lair')
    const loot = bob.page.getByLabel('Loot system')
    await expect(loot).toHaveValue('soft-reserve')
    await expect(bob.page.getByText(/Reserve items beforehand/)).toBeVisible()
    await loot.selectOption({ label: 'DKP' })
    const title = uniqueTitle('Points')
    await bob.page.getByLabel('Custom name').fill(title)
    await bob.page.getByRole('button', { name: 'Schedule run' }).click()
    const panel = bob.page.getByRole('complementary', { name: title })
    await expect(panel.getByText('DKP', { exact: true })).toBeVisible()
  } finally {
    await api(alice.page, 'PUT', '/api/settings', settings)
  }
})

test('a run links to its soft reserve sheet', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  await bob.context.route('https://softres.it/**', (r) => r.fulfill({ contentType: 'text/html', body: 'softres' }))
  await bob.page.goto('/?plan=onyxias-lair')
  const form = bob.page.getByRole('form', { name: 'Schedule run' })
  const sheet = form.getByLabel('Soft reserve sheet')
  await expect(form.getByLabel('Loot system')).toBeVisible()
  await form.getByLabel('Loot system').selectOption({ label: 'DKP' })
  await expect(sheet).toHaveCount(0)
  await form.getByLabel('Loot system').selectOption({ label: 'Soft reserve' })

  const opened = bob.context.waitForEvent('page')
  await form.getByRole('link', { name: 'Create on softres.it' }).click()
  await expect(await opened).toHaveURL('https://softres.it/')

  const title = uniqueTitle('Reserved')
  await form.getByLabel('Custom name').fill(title)
  await sheet.fill('not a link')
  await form.getByRole('button', { name: 'Schedule run' }).click()
  await expect(form.getByText(/Enter a web link/)).toBeVisible()
  // The address its creator sees holds the key to the sheet; members only get the page.
  await sheet.fill('https://softres.it/raid/abc123?adminToken=s3cret')
  await form.getByRole('button', { name: 'Schedule run' }).click()
  const link = bob.page.getByRole('complementary', { name: title }).getByRole('link', { name: 'softres.it/raid/abc123' })
  await expect(link).toHaveAttribute('href', 'https://softres.it/raid/abc123')
  await expect(link).toHaveAttribute('target', '_blank')
})

test('officers set up weekly runs for the guild', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const bob = await signedInContext(browser, 'bob')
  const title = uniqueTitle('Guild night')
  await alice.page.goto('/raids?raid=hyjal-summit')
  await alice.page.getByRole('button', { name: 'Add weekly run to Hyjal Summit' }).click()
  const dialog = alice.page.getByRole('dialog')
  await dialog.getByLabel('Day').selectOption('Thursday')
  await dialog.getByLabel('Start time').fill('20:00')
  await dialog.getByLabel('Loot system').selectOption({ label: 'Loot council' })
  await dialog.getByLabel('Custom name').fill(title)
  await expect(dialog.getByText(/First run: Thu/)).toBeVisible()
  await dialog.getByRole('button', { name: 'Save' }).click()
  const row = alice.page
    .getByRole('article', { name: /Hyjal Summit/ })
    .getByTestId('guild-run')
    .filter({ hasText: title })
  await expect(row).toContainText('Thursday')
  await expect(row).toContainText('Loot council')
  // One per raid.
  await expect(alice.page.getByRole('button', { name: 'Add weekly run to Hyjal Summit' })).toHaveCount(0)

  // Raid leaders see it, can't change it, and may still plan their own.
  await bob.page.goto('/raids?raid=hyjal-summit')
  const card = bob.page.getByRole('article', { name: /Hyjal Summit/ })
  await expect(card.getByTestId('guild-run').filter({ hasText: title })).toBeVisible()
  await expect(card.getByRole('button', { name: /weekly run/ })).toHaveCount(0)
  await expect(card.getByRole('link', { name: 'Plan a run to Hyjal Summit' })).toBeVisible()

  await row.getByRole('button', { name: `Edit weekly run ${title}` }).click()
  await dialog.getByLabel('Day').selectOption('Friday')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(row).toContainText('Friday')
  // Bob sees it live.
  await expect(card.getByTestId('guild-run').filter({ hasText: title })).toContainText('Friday')

  // The list of raids leads to this lockout's night, if it has one.
  const raids = alice.page.getByRole('navigation', { name: 'Raids' })
  await expect(raids.getByRole('listitem').filter({ hasText: "Onyxia's Lair" })).toContainText('No weekly guild run before the reset')

  await row.getByRole('link', { name: title }).click()
  await expect(alice.page.getByRole('complementary', { name: title }).getByText('Weekly guild run')).toBeVisible()
  await alice.page.goto('/raids?raid=hyjal-summit')
  await row.getByRole('button', { name: `Remove weekly run ${title}` }).click()
  await alice.page.getByRole('alertdialog').getByRole('button', { name: 'Remove' }).click()
  await expect(row).toHaveCount(0)
  await expect(alice.page.getByRole('button', { name: 'Add weekly run to Hyjal Summit' })).toBeVisible()
  await expect(card.getByTestId('guild-run').filter({ hasText: title })).toHaveCount(0)
})

test('dungeons can be searched and filtered, and locked bosses are marked', async ({ page }) => {
  await page.goto('/raids?raid=barrow-deeps')
  const deeps = page.getByRole('article', { name: /Barrow Deeps/ })
  await expect(deeps.getByText('New in Forever')).toBeVisible()
  await expect(deeps.getByTestId('boss-key')).toHaveCount(4)
  await expect(deeps.getByRole('listitem').filter({ hasText: 'Sonya Darkhallow' })).toContainText('needs the Brooch of the Wardens')
  await expect(deeps.getByRole('listitem').filter({ hasText: 'Chillhowl' }).getByTestId('boss-key')).toHaveCount(0)
  await expect(page.getByRole('button', { name: /weekly run/ })).toHaveCount(0)

  const rows = page.getByRole('table').getByRole('row')
  const all = await rows.count()
  await page.getByRole('searchbox', { name: 'Search by name or zone' }).fill('ubrs')
  await expect(rows).toHaveCount(2)
  await expect(rows.last().getByRole('cell').nth(2)).toHaveText('10')
  await page.getByRole('searchbox').fill('')
  await page.getByLabel('Level', { exact: true }).fill('18')
  await expect(rows.filter({ hasText: 'The Deadmines' })).toBeVisible()
  await expect(rows.filter({ hasText: 'Scholomance' })).toHaveCount(0)
  await page.getByRole('checkbox', { name: 'New in Forever' }).click()
  // Hall of Thanes and Ruins of Lordaeron.
  await expect(rows).toHaveCount(3)
  await page.getByLabel('Level', { exact: true }).fill('5')
  await page.getByRole('button', { name: 'Clear filters' }).click()
  await expect(rows).toHaveCount(all)
})

test('officers set the region, ruleset and faction, which everyone sees', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const settings = await api<Record<string, unknown>>(alice.page, 'GET', '/api/settings')
  const visitor = await browser.newContext()
  try {
    await alice.page.goto('/admin/settings')
    await alice.page.getByLabel('Region').selectOption('kr')
    await alice.page.getByLabel('Ruleset').selectOption('rp-pvp')
    await alice.page.getByLabel('Faction').selectOption('horde')
    await alice.page.getByRole('button', { name: 'Save' }).click()
    await expect(alice.page.getByText('Settings saved').first()).toBeVisible()

    const page = await visitor.newPage()
    await page.goto('/')
    const tags = page.getByRole('main').getByRole('list', { name: 'Where the guild plays' })
    await expect(tags.getByRole('listitem')).toHaveText([/Korea/, 'RP-PvP', 'Horde'])
    await expect(page.getByRole('navigation').getByRole('list', { name: 'Where the guild plays' })).toHaveCount(0)
    // The mouse starts out over the sidebar, so come in from the calendar.
    await page.getByRole('main').hover()
    await page.getByRole('navigation').hover()
    await expect(page.getByRole('navigation').getByRole('list', { name: 'Where the guild plays' })).toContainText('Horde')
  } finally {
    await api(alice.page, 'PUT', '/api/settings', settings)
    await visitor.close()
    await alice.context.close()
  }
})

test('run filters work per category and per size', async ({ page }) => {
  await login(page, 'bob', '/?view=week&date=2027-05-12')
  const run = (runType: string, instanceId: string, title: string, start: string, end: string) =>
    api(page, 'POST', '/api/events', { title, runType, instanceId, start, end, timeZone: 'America/New_York' })
  const [raid, dungeon] = [uniqueTitle('Lair'), uniqueTitle('Spire')]
  await run('raid-40', 'onyxias-lair', raid, '2027-05-12T19:00:00', '2027-05-12T21:00:00')
  await run('dungeon-10', 'upper-blackrock-spire', dungeon, '2027-05-13T19:00:00', '2027-05-13T21:00:00')
  await page.reload()
  const filters = page.getByRole('group', { name: 'Run types' })
  await expect(eventChip(page, raid)).toBeVisible()
  await expect(eventChip(page, dungeon)).toBeVisible()
  await filters.getByRole('button', { name: 'Raids', exact: true }).click()
  await expect(eventChip(page, dungeon)).toHaveCount(0)
  await expect(filters.getByRole('button', { name: '40-player Raids' })).toHaveAttribute('aria-pressed', 'true')
  await filters.getByRole('button', { name: '40-player Raids' }).click()
  await expect(eventChip(page, raid)).toHaveCount(0)
  await filters.getByRole('button', { name: 'All runs' }).click()
  await expect(eventChip(page, raid)).toBeVisible()
  await expect(eventChip(page, dungeon)).toBeVisible()
})
