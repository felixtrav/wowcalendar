import { devices, expect, test, type Page } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

/** Wall time in New York, `minutes` from now. */
function nyTime(minutes: number) {
  const parts = new Intl.DateTimeFormat('sv-SE', { timeZone: 'America/New_York', dateStyle: 'short', timeStyle: 'medium' }).format(
    Date.now() + minutes * 60_000,
  )
  return parts.replace(' ', 'T')
}

/** A raid that started ten minutes ago. */
const runningRaid = (page: Page, title: string) =>
  api<ApiEvent>(page, 'POST', '/api/events', {
    title,
    runType: 'raid-10',
    instanceId: 'barrow-deeps',
    start: nyTime(-10),
    end: nyTime(120),
    timeZone: 'America/New_York',
  })

test('an admin signs in without Discord and runs the calendar', async ({ page }) => {
  // Nothing points visitors to it; admins know the address.
  await page.goto('/inbox')
  await expect(page.locator('main').getByRole('link', { name: 'Sign in with Discord' })).toBeVisible()
  await expect(page.getByText(/admin/i)).toHaveCount(0)
  await expect(page.locator('a[href*="admin"]')).toHaveCount(0)
  await page.goto('/admin/login')
  await page.getByLabel('Username').fill('raidboss')
  await page.getByLabel('Password').fill('not the password')
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page.getByRole('alert')).toHaveText('Wrong username or password.')
  await page.getByLabel('Password').fill('correct horse battery')
  await page.getByRole('button', { name: 'Sign in' }).click()
  await expect(page.getByRole('link', { name: 'Manage members' })).toBeVisible()
  await expect(page.getByRole('link', { name: 'My characters' })).toHaveCount(0)

  // It manages runs but can't join them.
  const ev = await createEvent(page, uniqueTitle('Officer run'), midWeekDate(1))
  await page.goto(`/?event=${ev.id}&tab=roster`)
  await expect(page.getByText("You're using an admin login")).toBeVisible()

  // Add another login; its role is fixed.
  await page.goto('/admin/people')
  await page.getByRole('button', { name: 'Add admin login' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('Username').fill('second')
  await dialog.getByLabel('Password').fill('short')
  await dialog.getByRole('button', { name: 'Add admin login' }).click()
  await expect(dialog.getByRole('alert')).toHaveText(/at least 12/)
  await dialog.getByLabel('Password').fill('another long phrase')
  await dialog.getByRole('button', { name: 'Add admin login' }).click()
  await expect(dialog).toHaveCount(0)
  const row = page.getByRole('row').filter({ hasText: '@second' })
  await expect(row.getByText('Admin login')).toBeVisible()
  await expect(row.getByRole('combobox')).toBeDisabled()
  // Only the server's command line sets someone else's password.
  await expect(row.getByRole('button', { name: /password/i })).toHaveCount(0)
  await expect(row.getByRole('button', { name: /^Erase/ })).toBeVisible()

  // Officers can't touch it.
  await (await signedInContext(page.context().browser()!, 'carol')).context.close()
  const alice = await signedInContext(page.context().browser()!, 'alice')
  await alice.page.goto('/admin/people')
  const theirs = alice.page.getByRole('row').filter({ hasText: '@second' })
  await expect(theirs.getByText('Admin login')).toBeVisible()
  await expect(theirs.getByRole('switch')).toBeDisabled()
  await expect(theirs.getByRole('button', { name: /session|password|erase/i })).toHaveCount(0)
  await expect(alice.page.getByRole('button', { name: 'Add admin login' })).toHaveCount(0)
  await expect(alice.page.getByRole('row').filter({ hasText: '@carol' }).getByRole('switch')).toBeEnabled()

  // Nor another officer, once there is one: she can't take it back.
  const carol = (at: typeof page) => at.getByRole('row').filter({ hasText: '@carol' })
  await carol(alice.page).getByRole('combobox').click()
  await alice.page.getByRole('option', { name: 'Officer' }).click()
  await expect(alice.page.getByText('Only an admin login can undo this.')).toBeVisible()
  await alice.page.getByRole('button', { name: 'Make officer' }).click()
  await expect(carol(alice.page).getByRole('combobox')).toBeDisabled()
  await expect(carol(alice.page).getByRole('switch')).toBeDisabled()
  await expect(carol(alice.page).getByRole('button')).toHaveCount(0)
  await expect(
    alice.page
      .getByRole('row')
      .filter({ hasText: '@alice' })
      .getByRole('button', { name: /session/ }),
  ).toBeVisible()
  await alice.context.close()
  await page.reload()
  await carol(page).getByRole('combobox').click()
  await page.getByRole('option', { name: 'Member' }).click()
  await expect(carol(page).getByRole('combobox')).toHaveText('Member')

  await page.goto('/preferences')
  await page.getByLabel('Current password').fill('correct horse battery')
  await page.getByLabel('New password').fill('correct horse battery')
  await page.getByRole('button', { name: 'Change password' }).click()
  await expect(page.getByText('Password changed').first()).toBeVisible()
})

test('without any admin, the sign-in page creates the first one', async ({ page }) => {
  // The test server has an admin already, so pretend it doesn't. It still refuses, as it should.
  let pretend = true
  await page.route('**/api/public/info', async (route) => {
    const res = await route.fetch()
    await route.fulfill({ response: res, json: { ...(await res.json()), ...(pretend ? { needsAdmin: true } : {}) } })
  })
  await page.goto('/admin/login')
  await expect(page.getByRole('heading', { name: 'Create the first admin' })).toBeVisible()
  await page.getByLabel('Username').fill('latecomer')
  await page.getByLabel('Password', { exact: true }).fill('correct horse battery')
  await page.getByLabel('Repeat password').fill('something else')
  await page.getByRole('button', { name: 'Create admin' }).click()
  await expect(page.getByText("The passwords don't match.")).toBeVisible()
  await page.getByLabel('Repeat password').fill('correct horse battery')
  pretend = false
  await page.getByRole('button', { name: 'Create admin' }).click()
  await expect(page.getByText(/already has an admin/)).toBeVisible()
  await expect(page.getByRole('heading', { name: 'Admin sign-in' })).toBeVisible()
})

test("raid pages link to the items of the guild's faction", async ({ page }) => {
  let faction = 'horde'
  await page.route('**/api/public/info', async (route) => {
    const res = await route.fetch()
    const info = await res.json()
    await route.fulfill({ response: res, json: { ...info, instance: { ...info.instance, faction } } })
  })
  const head = page.getByRole('link', { name: 'Head of Onyxia' })
  await page.goto('/raids/onyxias-lair')
  await page.getByLabel('Search drops').fill('onyxia')
  await expect(head).toHaveAttribute('href', 'https://www.wowhead.com/forever/item=18422')
  await head.hover()
  await expect(page.getByTestId('item-card').first()).toContainText('This Item Begins a Quest')
  await expect(page.getByTestId('item-card').first()).toContainText('Drop chance: 100%')
  await page.getByRole('link', { name: 'Onyxia Hide Backpack' }).hover()
  await expect(page.getByTestId('item-card').first()).toContainText('18 Slot Bag')
  faction = 'alliance'
  await page.reload()
  await page.getByLabel('Search drops').fill('onyxia')
  await expect(head).toHaveAttribute('href', 'https://www.wowhead.com/forever/item=18423')
})

test('only item names that do not fit fade out, and scroll when pointed at', async ({ page }) => {
  await page.setViewportSize({ width: 1100, height: 800 })
  await page.goto('/raids/barrow-deeps')
  await page.getByRole('button', { name: 'Umbrinoth' }).click()
  const name = (text: string) => page.locator('.scroll-text', { hasText: text })
  await expect(name('Pauldrons of Shattered Summits')).toHaveAttribute('data-long')
  await expect(name('Felbrand')).not.toHaveAttribute('data-long')
  // The marked ones are exactly those cut off.
  const wrong = await page
    .locator('.scroll-text:visible')
    .evaluateAll((all) => all.filter((n) => n.scrollWidth > n.clientWidth + 1 !== n.hasAttribute('data-long')).length)
  expect(wrong).toBe(0)
  const moving = () => name('Pauldrons of Shattered Summits').evaluate((n) => n.getAnimations({ subtree: true }).length)
  expect(await moving()).toBe(0)
  await name('Pauldrons of Shattered Summits').hover()
  expect(await moving()).toBe(1)
  await page.emulateMedia({ reducedMotion: 'reduce' })
  expect(await moving()).toBe(0)
  await page.setViewportSize({ width: 1500, height: 800 })
  await expect(name('Pauldrons of Shattered Summits')).not.toHaveAttribute('data-long')
})

test('visitors can look up dungeons and raids', async ({ page }) => {
  await page.goto('/raids')
  await expect(page.getByTestId('raid-reset')).toContainText('Raids reset in')
  // One raid is open at a time, and the address remembers which.
  await page
    .getByRole('navigation', { name: 'Raids' })
    .getByRole('link', { name: /Onyxia's Lair/ })
    .click()
  const onyxia = page.getByRole('article', { name: /Onyxia's Lair/ })
  await expect(onyxia.getByText('Drakefire Amulet')).toBeVisible()
  await page
    .getByRole('navigation', { name: 'Raids' })
    .getByRole('link', { name: /Hyjal Summit/ })
    .click()
  await expect(page.getByRole('article')).toHaveCount(1)
  await expect(page).toHaveURL(/raid=hyjal-summit/)
  await page.reload()
  await expect(page.getByRole('article', { name: /Hyjal Summit/ }).getByText('The Wild King')).toBeVisible()
  await expect(page.getByRole('row').filter({ hasText: 'Scholomance' })).toContainText('Western Plaguelands')
  await expect(page.getByText('This lockout')).toHaveCount(0)
  await expect(page.getByRole('link', { name: /Plan a run/ })).toHaveCount(0)
})

test('links to a boss open its card', async ({ page }) => {
  const card = page.getByRole('region', { name: /Elder Tangleclaw/ })
  // At the top of the page, and bosses further down don't get that far.
  const expectOpen = async () => {
    await expect(card.getByRole('button', { name: 'Elder Tangleclaw' })).toHaveAttribute('aria-expanded', 'true')
    await expect.poll(async () => (await card.boundingBox())?.y).toBeLessThan(100)
    await expect(page.getByRole('button', { name: 'Chillhowl' })).toHaveAttribute('aria-expanded', 'false')
  }
  await page.goto('/raids/barrow-deeps#elder-tangleclaw')
  await expectOpen()

  await page.goto('/raids?raid=barrow-deeps')
  await page.getByRole('article').getByRole('link', { name: 'Elder Tangleclaw' }).click()
  await expect(page).toHaveURL(/\/raids\/barrow-deeps#elder-tangleclaw$/)
  await expectOpen()

  // Also when the browser remembers how far other pages were scrolled.
  for (const raid of ['Hyjal Summit', 'Barrow Deeps']) {
    await page.goto('/raids')
    await page.getByRole('navigation', { name: 'Raids' }).getByRole('link', { name: raid }).click()
    await page.getByRole('link', { name: 'Bosses and drops' }).click()
    await expect(page.getByRole('heading', { level: 1, name: raid })).toBeVisible()
    await page.goto('/raids/barrow-deeps#elder-tangleclaw')
    await expectOpen()
  }
})

test('a raid has a page with its drops', async ({ page }) => {
  await page.goto('/raids?raid=hyjal-summit')
  await page
    .getByRole('article', { name: /Hyjal Summit/ })
    .getByRole('link', { name: 'Bosses and drops' })
    .click()
  await expect(page).toHaveURL(/\/raids\/hyjal-summit$/)
  await expect(page.getByRole('heading', { level: 1, name: 'Hyjal Summit' })).toBeVisible()
  const bandalar = page.getByRole('region', { name: 'Bandalar, Summit Guardian' })
  // Bosses start closed, with their drops already loaded.
  const card = bandalar.getByRole('button', { name: 'Bandalar, Summit Guardian' })
  await expect(card).toHaveAttribute('aria-expanded', 'false')
  await expect(page.getByText('Dreampiercer')).toBeAttached()
  await expect(page.getByText('Dreampiercer')).toBeHidden()
  await card.click()
  await expect(bandalar.getByRole('link', { name: 'Dreampiercer' })).toHaveAttribute('href', 'https://www.wowhead.com/forever/item=278202')
  await expect(bandalar.getByRole('link', { name: 'Bandalar, Summit Guardian on Wowhead' })).toHaveAttribute(
    'href',
    'https://www.wowhead.com/forever/npc=249790',
  )
  const icon = bandalar.getByRole('link', { name: 'Dreampiercer' }).locator('img')
  await expect.poll(() => icon.evaluate((i: HTMLImageElement) => i.naturalWidth)).toBeGreaterThan(0)
  await bandalar.getByRole('link', { name: 'Dreampiercer' }).hover()
  await expect(page.getByTestId('item-card').first()).toContainText('+22 Strength')
  await expect(page.getByTestId('item-card').first()).toContainText('Binds when picked upTwo-HandPolearm171 - 258 DamageSpeed 3.20')
  await expect(page.getByTestId('item-card').first()).not.toContainText('Durability')
  await expect(page.getByRole('region', { name: 'Trash' })).toContainText('Frost Giant Belt')
  await page.getByLabel('Search drops').fill('plate waist')
  await expect(page.getByText('Dreampiercer')).toHaveCount(0)
  // A search opens the cards it finds something in.
  await expect(page.getByRole('link', { name: 'Frost Giant Belt' })).toBeVisible()
  await page.getByLabel('Search drops').fill('nothing like this')
  await page.getByRole('button', { name: 'Clear search' }).click()
  await expect(page.getByText('Dreampiercer')).toBeVisible()
  await expect(page.getByText('Frost Giant Belt')).toBeHidden()
  for (const link of await page.locator('a[target=_blank]').all()) expect(await link.getAttribute('href')).toMatch(/^https:\/\/www\.wowhead\.com\/forever\//)
  await page.getByLabel('Search drops').fill('soul bag')
  await page.getByRole('link', { name: 'Pattern: Felblood Soul Bag' }).hover()
  await expect(page.getByTestId('item-card').first()).toContainText('30 Slot Soul Bag')
  await page.getByLabel('Search drops').fill('groverunner')
  await page.getByRole('link', { name: 'Mossmane Groverunner' }).hover()
  await expect(page.getByTestId('item-card').first()).toContainText('Mount (Account-wide)Requires level 60Requires Journeyman Riding')
  await expect(page.getByTestId('item-card').first()).toContainText('“Summons and dismisses a rideable moose.”')
  await page.goto('/raids/barrow-deeps')
  await page.getByLabel('Search drops').fill('dominion')
  await expect(page.getByRole('link', { name: /Armplates of Dominion Item level 75, Chase item/ })).toBeVisible()
  await page.getByLabel('Search drops').fill('lionheart')
  await page.getByRole('link', { name: 'Plans: Lionheart Helm' }).hover()
  await expect(page.getByTestId('item-card').first()).toContainText('Requires Blacksmithing (300)Requires Armorsmith')
  await expect(page.getByTestId('item-card').first()).toContainText('Binds when equippedHeadPlate565 Armor+18 StrengthRequires level 56')
  await expect(page.getByTestId('item-card').first()).toContainText('Requires Thorium Bar (80), Arcanite Bar (12)')
  await page.goto('/raids/scholomance')
  await expect(page.getByRole('heading', { name: 'Hyjal Summit' })).toHaveCount(0)
})

test('on a phone, tapping an item shows its card first', async ({ browser }) => {
  const context = await browser.newContext({ ...devices['Pixel 7'] })
  const page = await context.newPage()
  await page.goto('/raids/onyxias-lair')
  await page.getByRole('button', { name: 'Onyxia', exact: true }).tap()
  await page.getByRole('button', { name: /^Deathbringer/ }).tap()
  const card = page.getByRole('dialog', { name: 'Deathbringer' })
  await expect(card).toContainText('Chance on hit')
  await expect(card.getByRole('link', { name: 'Open on Wowhead' })).toHaveAttribute('href', 'https://www.wowhead.com/forever/item=17068')
  expect(context.pages()).toHaveLength(1)
  await context.close()
})

test('members import characters and pick one to sign up', async ({ browser }) => {
  const dave = await signedInContext(browser, 'dave')
  const { page } = dave
  await page.goto('/characters')
  await page.getByRole('link', { name: 'Import from Battle.net' }).click()
  await expect(page.getByText('Imported 3 characters')).toBeVisible()
  const elowen = page.getByTestId('character').filter({ hasText: 'Elowen Dawnsong' })
  await expect(elowen).toContainText('Level 60 · Night Elf')
  await expect(elowen.getByRole('heading')).toContainText('Druid')
  const dialog = page.getByRole('dialog')
  const mainSpec = dialog.getByRole('radiogroup', { name: 'Main spec' }).or(dialog.getByRole('group', { name: 'Main spec' }))
  const offSpec = dialog.getByRole('radiogroup', { name: 'Off spec' }).or(dialog.getByRole('group', { name: 'Off spec' }))
  await expect(elowen).toContainText('No spec chosen yet')
  await elowen.getByRole('button', { name: 'Edit Elowen Dawnsong' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog.getByText('Choose a spec.')).toBeVisible()
  await expect(mainSpec.getByRole('radio')).toHaveText(['Balance DPS', 'Feral DPS', 'Feral Tank', 'Restoration Healer'])
  await mainSpec.getByRole('radio', { name: 'Restoration' }).click()
  await expect(offSpec.getByRole('radio')).toHaveText(['None', 'Balance DPS', 'Feral DPS', 'Feral Tank'])
  await offSpec.getByRole('radio', { name: 'Feral Tank' }).click()
  await dialog.getByRole('checkbox', { name: /Drakefire Amulet/ }).click()
  // Nothing changes until it is saved.
  await expect(elowen).toContainText('No spec chosen yet')
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog).toHaveCount(0)
  await expect(elowen.getByRole('heading')).toHaveText(/^Elowen DawnsongDruid/)
  await expect(elowen).toContainText('Restoration')
  await expect(elowen).toContainText('Feral (Tank)')
  await expect(elowen).toContainText("Drakefire Amulet · Onyxia's Lair")
  await expect(page.getByRole('checkbox')).toHaveCount(0)

  const borin = page.getByTestId('character').filter({ hasText: 'Borin Emberforge' })
  await borin.getByRole('button', { name: 'Edit Borin Emberforge' }).click()
  await mainSpec.getByRole('radio', { name: 'Arms' }).click()
  await dialog.getByRole('checkbox', { name: 'Make this my main character' }).click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(borin.getByText('Main', { exact: true })).toBeVisible()

  // Signing up offers them, main first.
  const bob = await signedInContext(browser, 'bob')
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Dragon'),
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    start: nyTime(1),
    end: nyTime(120),
    timeZone: 'America/New_York',
  })
  await page.goto(`/?event=${ev.id}&tab=roster`)
  const panel = page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByLabel('Character').locator('option:checked')).toHaveText('Borin Emberforge (Warrior)')
  await panel.getByLabel('Character').selectOption({ label: 'Elowen Dawnsong (Druid)' })
  // The main spec comes first.
  await expect(panel.getByRole('radio', { name: /Restoration|Feral/ })).toHaveText([/^Restoration/, /^Feral/])
  await panel.getByRole('button', { name: 'Sign up' }).click()
  const row = panel.getByRole('region', { name: /Healers/ }).getByTestId('signup-row')
  await expect(row).toContainText('Elowen Dawnsong')
  await expect(row).toContainText('Has the Drakefire Amulet')
  await expect(row.getByTestId('spec-kind')).toHaveText('· Main spec')

  // The Battle.net account is Dave's now, and so are its characters.
  await bob.page.goto('/characters')
  await bob.page.getByRole('link', { name: 'Import from Battle.net' }).click()
  await expect(bob.page.getByText('already linked to another member')).toBeVisible()
  await bob.context.close()
  await dave.context.close()
})

test('defeated bosses save the roster, and show up when planning', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const title = uniqueTitle('Deeps')
  const ev = await runningRaid(bob.page, title)
  const put = (p: Page, characterName: string) =>
    api(p, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName, class: 'mage', spec: 'frost', status: 'going', note: '' })
  await put(bob.page, 'Khadgar Stone')
  await put(carol.page, 'Jaina Stone')

  await carol.page.goto(`/?event=${ev.id}&tab=roster`)
  const panel = carol.page.getByRole('complementary', { name: title })
  await expect(panel.getByTestId('signup-row').filter({ hasText: 'Jaina' })).toBeVisible()
  await expect(panel.getByText('Bosses defeated')).toHaveCount(0)
  await expect(panel.getByRole('checkbox')).toHaveCount(0)
  await panel.getByRole('tab', { name: 'Bosses' }).click()
  await expect(panel.getByText('0/8')).toBeVisible()

  await bob.page.goto(`/?event=${ev.id}&tab=bosses`)
  const leader = bob.page.getByRole('complementary', { name: title })
  await leader.getByRole('checkbox', { name: 'Chillhowl' }).click()
  await expect(leader.getByRole('checkbox', { name: 'Chillhowl' })).toBeChecked()
  // Carol sees it live, but can't change it.
  await expect(panel.getByText('1/8')).toBeVisible()
  await expect(panel.getByRole('checkbox')).toHaveCount(0)

  // Ticked by mistake: undo it, or just untick it.
  const amethrax = leader.getByRole('checkbox', { name: 'Amethrax' })
  await amethrax.click()
  await expect(amethrax).toBeChecked()
  await bob.page.getByRole('button', { name: 'Undo' }).last().click()
  await expect(amethrax).not.toBeChecked()
  await expect(leader.getByRole('checkbox', { name: 'Chillhowl' })).toBeChecked()

  await panel.getByRole('tab', { name: 'Roster' }).click()
  await leader.getByRole('tab', { name: 'Roster' }).click()

  // The run only closes when its leader says so, and reopens the same way.
  await expect(panel.getByRole('button', { name: 'Close run', exact: true })).toHaveCount(0)
  await leader.getByRole('button', { name: 'Close run', exact: true }).click()
  await expect(leader.getByRole('button', { name: 'Reopen run' })).toBeVisible()
  await expect(panel.getByText('This run is closed')).toBeVisible()
  await expect(panel.getByRole('button', { name: 'Change your sign-up' })).toHaveCount(0)
  await leader.getByRole('button', { name: 'Reopen run' }).click()
  await expect(panel.getByRole('button', { name: 'Change your sign-up' })).toBeVisible()

  // Bob didn't come after all.
  const row = leader.getByTestId('signup-row').filter({ hasText: 'Khadgar' })
  await row.getByRole('button', { name: /^Manage/ }).click()
  await bob.page.getByRole('menuitem', { name: 'Mark as no-show' }).click()
  await expect(row).toContainText('No-show')

  await bob.page.goto('/raids?raid=barrow-deeps')
  const card = bob.page.getByRole('article', { name: /Barrow Deeps/ })
  await expect(card.getByRole('link', { name: title })).toBeVisible()
  await expect(card.getByText('Jaina')).toBeVisible()
  await expect(card.getByText('Khadgar')).toHaveCount(0)

  // Planning another run there says so.
  await card.getByRole('link', { name: 'Plan a run to Barrow Deeps' }).click()
  await expect(bob.page.getByLabel('Destination')).toHaveValue('barrow-deeps')
  await expect(bob.page.getByLabel('Run type', { exact: true })).toHaveValue('raid-10')
  const now = nyTime(60)
  await bob.page.getByLabel('Starts').fill(now.slice(0, 10))
  await bob.page.getByLabel('Start time').fill(now.slice(11, 16))
  const hint = bob.page.getByTestId('instance-hint')
  await expect(hint).toContainText('Lockout:')
  await expect(hint).toContainText(title)
  await expect(hint).toContainText('Already saved: Jaina')
  await bob.page.getByRole('button', { name: 'Cancel' }).click()
  await expect(bob.page).not.toHaveURL(/plan=/)
  await bob.context.close()
  await carol.context.close()
})

test('a character added by hand needs a spec, and can be removed again', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const { page } = alice
  await page.goto('/characters')
  await page.getByRole('button', { name: 'Add by hand' }).click()
  const dialog = page.getByRole('dialog', { name: 'Add a character' })
  await dialog.getByLabel('First name').fill('Rex')
  await dialog.getByLabel('Class', { exact: true }).selectOption({ label: 'Hunter' })
  await dialog.getByRole('button', { name: 'Save' }).click()
  await expect(dialog.getByText('Choose a spec.')).toBeVisible()
  await expect(dialog.getByText('Enter a last name.')).toBeVisible()
  await dialog.getByLabel('Last name').fill('Hand')
  await dialog
    .getByRole('group', { name: 'Main spec' })
    .or(dialog.getByRole('radiogroup', { name: 'Main spec' }))
    .getByRole('radio', { name: 'Survival' })
    .click()
  await dialog.getByRole('button', { name: 'Save' }).click()
  const card = page.getByTestId('character').filter({ hasText: 'Rex Hand' })
  await expect(card).toContainText('Survival')
  await expect(card).not.toContainText('Attunements and keys')
  await expect(card).not.toContainText('Professions')
  await expect(card.getByRole('heading')).toHaveText(/^Rex HandHunter/)

  // Two professions with a specialization, and the name can still be corrected.
  await card.getByRole('button', { name: 'Edit Rex Hand' }).click()
  const edit = page.getByRole('dialog', { name: 'Rex Hand' })
  for (const p of ['Skinning', 'Leatherworking']) await edit.getByRole('checkbox', { name: p }).click()
  await expect(edit.getByRole('checkbox', { name: 'Mining' })).toBeDisabled()
  await edit.getByLabel('Leatherworking specialization').selectOption({ label: 'Tribal' })
  await edit.getByLabel('Last name').fill('Hound')
  await edit.getByRole('button', { name: 'Save' }).click()
  const renamed = page.getByTestId('character').filter({ hasText: 'Rex Hound' })
  await expect(renamed).toContainText('Professions')
  await expect(renamed.getByRole('definition')).toHaveText(['Leatherworking · TribalSkinning'])

  await renamed.getByRole('button', { name: 'Edit Rex Hound' }).click()
  await page.getByRole('dialog', { name: 'Rex Hound' }).getByRole('button', { name: 'Remove' }).click()
  await page.getByRole('alertdialog').getByRole('button', { name: 'Remove' }).click()
  await expect(renamed).toHaveCount(0)
  await expect(page.getByRole('dialog')).toHaveCount(0)
  await alice.context.close()
})
