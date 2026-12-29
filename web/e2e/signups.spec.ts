import { expect, test, type Locator } from '@playwright/test'
import { api, createEvent, eventChip, gotoWeek, midWeekDate, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

async function signUp(panel: Locator, name: string, cls: string, spec: string) {
  // People who kept characters pick from a list first.
  const list = panel.getByLabel('Character', { exact: true })
  if (await list.count()) await list.selectOption({ label: 'Another character…' })
  const [first = '', last = ''] = name.split(' ')
  await panel.getByLabel('First name').fill(first)
  await panel.getByLabel('Last name').fill(last)
  await panel.getByLabel('Class', { exact: true }).selectOption({ label: cls })
  await panel.getByRole('radio', { name: spec }).click()
  await panel.getByRole('button', { name: 'Sign up' }).click()
}

test('a member signs up, the raid leader sees it live and benches them', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const ev = await createEvent(bob.page, uniqueTitle('Onyxia'), midWeekDate(1), 18, 3)
  await bob.page.goto(`/?event=${ev.id}&tab=roster`)
  const leader = bob.page.getByRole('complementary', { name: ev.title })
  await expect(leader.getByText('Nobody has signed up yet')).toBeVisible()

  await carol.page.goto(`/?event=${ev.id}`)
  const panel = carol.page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByText('0 of 40 spots filled')).toBeVisible()
  await panel.getByRole('button', { name: 'Sign up' }).click()

  // A character needs a proper name and a class.
  await expect(
    panel
      .getByLabel('Class', { exact: true })
      .or(panel.getByLabel('Character', { exact: true }))
      .first(),
  ).toBeVisible()
  const list = panel.getByLabel('Character', { exact: true })
  if (await list.count()) await list.selectOption({ label: 'Another character…' })
  await panel.getByLabel('First name').fill('L33t')
  await panel.getByRole('button', { name: 'Sign up' }).click()
  await expect(panel.getByText('Enter a first name.')).toBeVisible()
  await expect(panel.getByText('Enter a last name.')).toBeVisible()
  await expect(panel.getByText('Choose a class.')).toBeVisible()
  await signUp(panel, 'Luna Moonfire', 'Druid', 'Restoration')
  await expect(panel.getByText('Your answer: Going')).toBeVisible()
  await expect(panel.getByRole('region', { name: /Healers/ }).getByText('Luna Moonfire')).toBeVisible()
  await expect(panel.getByRole('button', { name: /^Manage/ })).toHaveCount(0)

  const row = leader.getByTestId('signup-row').filter({ hasText: 'Luna Moonfire' })
  await expect(row).toBeVisible()
  await row.getByRole('button', { name: "Manage Luna Moonfire's sign-up" }).click()
  await bob.page.getByRole('menuitem', { name: 'Benched' }).click()
  await expect(leader.getByRole('region', { name: /Benched/ }).getByText('Luna Moonfire')).toBeVisible()

  // Carol hears about it, and may still withdraw.
  await expect(panel.getByText(/raid leader benched you/)).toBeVisible()
  await panel.getByRole('button', { name: 'Change your sign-up' }).click()
  await panel.getByRole('button', { name: 'Withdraw' }).click()
  await expect(leader.getByText('Nobody has signed up yet')).toBeVisible()
  await carol.page.goto('/inbox')
  await expect(carol.page.getByRole('button', { name: new RegExp(`changed your sign-up for “${ev.title}”`) })).toBeVisible()

  // The character is remembered for the next run.
  const next = await createEvent(bob.page, uniqueTitle('Again'), midWeekDate(1), 12, 2)
  await carol.page.goto(`/?event=${next.id}&tab=roster`)
  await expect(carol.page.getByLabel('Character', { exact: true }).locator('option', { hasText: 'Luna Moonfire (Druid)' })).toHaveCount(1)

  await bob.context.close()
  await carol.context.close()
})

test('answers move people between the groups of a roster', async ({ browser }) => {
  const [alice, bob, carol] = [await signedInContext(browser, 'alice'), await signedInContext(browser, 'bob'), await signedInContext(browser, 'carol')]
  const date = midWeekDate(1)
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Scholo'),
    runType: 'dungeon-5',
    instanceId: 'scholomance',
    start: `${date}T09:00:00`,
    end: `${date}T11:00:00`,
    timeZone: 'America/New_York',
  })
  const put = (p: typeof bob, characterName: string, status: string) =>
    api(p.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName, class: 'warrior', spec: 'protection', status, note: '' })
  await put(alice, 'Alyssa Stone', 'going')
  await put(bob, 'Dagna Ironbraid', 'tentative')
  await carol.page.goto(`/?event=${ev.id}&tab=roster`)
  const panel = carol.page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByRole('region', { name: /Tanks/ }).getByTestId('signup-row')).toHaveCount(1)
  await expect(panel.getByRole('region', { name: /Maybe/ }).getByText('Dagna Ironbraid')).toBeVisible()
  await put(bob, 'Dagna Ironbraid', 'late')
  await expect(panel.getByRole('region', { name: /Tanks/ }).getByTestId('signup-row')).toHaveCount(2)
  for (const c of [alice, bob, carol]) await c.context.close()
})

test('every night of a weekly raid has its own roster', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const title = uniqueTitle('Weekly')
  const first = midWeekDate(1)
  await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title,
    runType: 'raid-20',
    instanceId: 'hyjal-summit',
    start: `${first}T19:00:00`,
    end: `${first}T22:00:00`,
    timeZone: 'America/New_York',
    rrule: 'FREQ=WEEKLY;COUNT=3',
  })
  await gotoWeek(bob.page, midWeekDate(2))
  await eventChip(bob.page, title).click()
  const panel = bob.page.getByRole('complementary', { name: title })
  await panel.getByRole('button', { name: 'Sign up' }).click()
  await expect(
    panel
      .getByLabel('Class', { exact: true })
      .or(panel.getByLabel('Character', { exact: true }))
      .first(),
  ).toBeVisible()
  await signUp(panel, 'Dagna Ironbraid', 'Warrior', 'Protection')
  await expect(eventChip(bob.page, title)).toContainText('1/20')
  await gotoWeek(bob.page, midWeekDate(3))
  await expect(eventChip(bob.page, title)).toContainText('0/20')
  await bob.context.close()
})
