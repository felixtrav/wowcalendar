import { expect, test } from '@playwright/test'
import { api, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

const day = (n: number) => new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10)

test('a raid says which bosses it goes for and how to get in', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Deeps'),
    runType: 'raid-10',
    instanceId: 'barrow-deeps',
    start: `${day(3)}T20:00:00`,
    end: `${day(3)}T23:00:00`,
    timeZone: 'UTC',
  })
  await bob.page.goto(`/?event=${ev.id}`)
  const leader = bob.page.getByRole('complementary', { name: ev.title })
  await leader.getByRole('button', { name: 'Edit' }).click()
  await leader.getByLabel('Entrance').selectOption({ label: 'Winterspring' })
  const plan = leader.getByRole('group', { name: 'Planned bosses' })
  await expect(plan.getByRole('checkbox')).toHaveCount(9)
  // Ticked out of order, shown in the raid's.
  for (const name of [/Umbrinoth/, /Chillhowl/, /Amethrax/]) await plan.getByRole('checkbox', { name }).click()
  await leader.getByRole('button', { name: 'Save' }).click()

  await carol.page.goto(`/?event=${ev.id}`)
  const panel = carol.page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByText('Enter from Winterspring')).toBeVisible()
  await expect(panel.getByTestId('planned-bosses').getByRole('listitem')).toHaveText([/Chillhowl/, /Amethrax/, /Umbrinoth/])
  await expect(panel.getByRole('checkbox')).toHaveCount(0)
  await expect(panel.getByText('Khalith the Dreadspinner')).toBeHidden()
  await panel.getByText('Not planned (6)').click()
  await expect(panel.getByText('Khalith the Dreadspinner')).toBeVisible()

  await bob.page.goto(`/events/${ev.id}`)
  await expect(bob.page.getByRole('region', { name: 'Planned bosses' }).getByTestId('planned-bosses')).toBeVisible()
  await bob.context.close()
  await carol.context.close()
})

test('a raid with a single boss has none to plan', async ({ browser }) => {
  const { page, context } = await signedInContext(browser, 'bob')
  const ev = await api<ApiEvent>(page, 'POST', '/api/events', {
    title: uniqueTitle('Dragon'),
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    start: `${day(3)}T20:00:00`,
    end: `${day(3)}T23:00:00`,
    timeZone: 'UTC',
    plannedBosses: ['onyxia'],
  })
  await page.goto(`/?event=${ev.id}`)
  const panel = page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByRole('tab', { name: 'Bosses' })).toBeVisible()
  await expect(panel.getByText('Planned bosses')).toHaveCount(0)
  await panel.getByRole('button', { name: 'Edit' }).click()
  await expect(panel.getByLabel('Loot system')).toBeVisible()
  await expect(panel.getByRole('group', { name: 'Planned bosses' })).toHaveCount(0)
  await context.close()
})

test('the roster tells what matters about each sign-up', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Deeps'),
    runType: 'raid-10',
    instanceId: 'barrow-deeps',
    start: `${day(3)}T20:00:00`,
    end: `${day(3)}T23:00:00`,
    timeZone: 'UTC',
  })
  const leader = bob.page.getByRole('complementary', { name: ev.title })
  const name = `Keya ${'abcdefghij'[Date.now() % 10]}${'klmnopqrst'[Math.floor(Date.now() / 10) % 10]}bearer`
  await api(carol.page, 'POST', '/api/me/characters', { name, class: 'druid', spec: 'restoration', access: ['barrow-deeps'] })
  await api(carol.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: name, class: 'druid', spec: 'restoration', status: 'late' })
  await api(bob.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: 'Bobbin Keyless', class: 'warrior', spec: 'protection', status: 'going' })

  // Signing up offers the character's own specs, not all of its class.
  const panel = carol.page.getByRole('complementary', { name: ev.title })
  await api(carol.page, 'POST', '/api/me/characters', { name: `Off ${name.split(' ')[1]}`, class: 'druid', spec: 'restoration', offSpec: 'balance' })
  await carol.page.goto(`/?event=${ev.id}&tab=roster`)
  await panel.getByRole('button', { name: 'Change your sign-up' }).click()
  const specs = panel
    .getByRole('group', { name: 'Spec' })
    .or(panel.getByRole('radiogroup', { name: 'Spec' }))
    .getByRole('radio')
  await expect(specs).toHaveText(['Restoration Healer · Main spec'])
  await panel.getByLabel('Character').selectOption({ label: `Off ${name.split(' ')[1]} (Druid)` })
  await expect(specs).toHaveText(['Restoration Healer · Main spec', 'Balance DPS'])
  await panel.getByLabel('Character').selectOption('')
  await panel.getByLabel('Class').selectOption('druid')
  await expect(specs).toHaveCount(4)

  await bob.page.goto(`/?event=${ev.id}&tab=roster`)
  const row = (who: string) => leader.getByTestId('signup-row').filter({ hasText: who })
  await expect(row(name).getByTestId('access')).toHaveText(/^Has the /)
  await expect(row('Bobbin Keyless').getByTestId('access')).toHaveCount(0)
  await expect(row(name).getByTestId('spec-kind')).toHaveText('· Main spec')
  await expect(row(name).getByTestId('answer')).toHaveText('Late')
  await expect(row('Bobbin Keyless').getByTestId('answer')).toHaveText('Going')
  for (const [status, label] of [
    ['tentative', 'Maybe'],
    ['absent', "Can't"],
  ] as const) {
    await api(bob.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: 'Bobbin Keyless', class: 'warrior', spec: 'protection', status })
    await expect(row('Bobbin Keyless').getByTestId('answer')).toHaveText(label)
  }

  // The raid hasn't started, so there is nothing to tick off yet.
  await leader.getByRole('tab', { name: 'Bosses' }).click()
  await expect(leader.getByText("This raid hasn't started yet.")).toBeVisible()
  await expect(leader.getByRole('checkbox')).toHaveCount(0)
  await bob.context.close()
  await carol.context.close()
})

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
