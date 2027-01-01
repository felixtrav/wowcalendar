import { expect, test } from '@playwright/test'
import { api, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

const day = (n: number) => new Date(Date.now() + n * 86_400_000).toISOString().slice(0, 10)
const CHANNELS = `${process.env.E2E_DISCORD_URL ?? 'http://localhost:9999'}/channels`

test('runs are posted to Discord, where members sign up', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  await alice.page.goto('/admin/settings')
  await alice.page.getByLabel('Channel', { exact: true }).selectOption({ label: '#raids' })
  await alice.page.getByRole('button', { name: 'Save' }).click()
  await expect(alice.page.getByText('Settings saved', { exact: true })).toBeVisible()

  const bob = await signedInContext(browser, 'bob')
  const ev = await api<ApiEvent>(bob.page, 'POST', '/api/events', {
    title: uniqueTitle('Onyxia'),
    runType: 'raid-40',
    instanceId: 'onyxias-lair',
    plannedBosses: ['onyxia'],
    lootSystem: 'soft-reserve',
    softReserveUrl: 'https://softres.it/raid/abc123',
    description: 'Bring **fire resistance**.\nInvites start at 19:45.',
    start: `${day(3)}T20:00:00`,
    end: `${day(3)}T23:00:00`,
    timeZone: 'UTC',
  })
  const carol = await signedInContext(browser, 'carol')
  const name = `Tanky ${uniqueTitle('Stone').replace(/[^A-Za-z]/g, '')}`
  await api(carol.page, 'POST', '/api/me/characters', { name, class: 'warrior', spec: 'protection', offSpec: 'fury' })

  const discord = await browser.newPage()
  await discord.goto(CHANNELS)
  const post = discord.locator('.post').filter({ has: discord.locator(`a[href$="/events/${ev.id}"]`) })
  await expect(post).toContainText('#raids')
  await expect(post).toContainText("(40) Onyxia's Lair")
  await expect(post).not.toContainText(ev.title)

  // Eve has never been on the calendar.
  await discord.locator('#user').selectOption('eve')
  await post.getByRole('button', { name: 'DPS' }).click()
  await expect(post.locator('.reply').getByRole('link', { name: 'Sign in to the calendar' })).toBeVisible()

  await discord.locator('#user').selectOption('carol')
  await post.getByRole('button', { name: 'Tank' }).click()
  const reply = post.locator('.reply')
  // The icon says which class a character is.
  await reply.getByRole('combobox').first().click()
  const option = reply.getByRole('option', { name, exact: true })
  await expect(option.locator('img')).toBeVisible()
  await option.click()
  await expect(reply.getByRole('combobox').last()).toHaveText('Protection')
  await expect(reply.getByRole('combobox').last().locator('img')).toBeVisible()
  await reply.getByRole('button', { name: 'Sign up' }).click()
  await expect(reply).toContainText("You're signed up for")
  await expect(post.locator('.embed').getByAltText(':ProtectionWarrior:')).toBeVisible()
  await expect(post.locator('.embed').getByAltText(':Tank:')).toBeVisible()
  await expect(post.locator('.embed')).toContainText('@Carol Member')
  await expect(post.locator('.embed')).not.toContainText(name)
  // Times are for each reader, and roles nobody plays are left out.
  await expect(post.locator('.embed time')).toHaveCount(4)
  await expect(post.locator('.embed time').last()).toHaveText(/^in \d+ (days|hours)$/)
  await expect(post.locator('.embed')).not.toContainText('Healers')

  await expect(post.locator('.embed')).toContainText('Bring fire resistance.')

  await expect(post.locator('.embed').getByAltText(':Loot:')).toBeVisible()
  await expect(post.locator('.embed').getByRole('link', { name: 'Soft reserve ⇗', exact: true })).toHaveAttribute('href', 'https://softres.it/raid/abc123')
  await expect(post.locator('.embed').getByRole('link', { name: 'Web View' })).toHaveAttribute('href', new RegExp(`/events/${ev.id}$`))
  await expect(post.locator('.embed').getByRole('link', { name: 'Drops' })).toHaveAttribute('href', /\/raids\/onyxias-lair$/)
  await expect(post.locator('.embed')).not.toContainText('softres.it')

  // Starting the run locks the roster, here and on the calendar, until it is unlocked.
  await bob.page.goto(`/?event=${ev.id}`)
  const panel = bob.page.getByRole('complementary', { name: ev.title })
  await panel.getByRole('tab', { name: 'Roster' }).click()
  await panel.getByRole('button', { name: 'Start run' }).click()
  await expect(panel.getByText("members can't join, change or leave")).toBeVisible()
  await expect(post.locator('.embed')).toContainText('🔒')
  await expect(post.getByRole('button', { name: 'Tank' })).toHaveCount(0)
  await carol.page.goto(`/?event=${ev.id}&tab=roster`)
  const carols = carol.page.getByRole('complementary', { name: ev.title })
  await expect(carols.getByText('the roster is locked')).toBeVisible()
  await expect(carols.getByRole('button', { name: 'Change your sign-up' })).toHaveCount(0)
  await expect(carols.getByRole('button', { name: /Start run|Unlock roster/ })).toHaveCount(0)
  // The run's own page has the button too.
  await bob.page.goto(`/events/${ev.id}`)
  await bob.page.getByRole('button', { name: 'Unlock roster' }).click()
  await expect(bob.page.getByRole('button', { name: 'Start run' })).toBeVisible()
  await expect(post.getByRole('button', { name: 'Tank' })).toBeVisible()
  await expect(carols.getByRole('button', { name: 'Change your sign-up' })).toBeVisible()

  // Cancelling says why, everywhere, and can be taken back.
  const actions = bob.page.getByRole('main').getByRole('button', { name: /^(Watch|Edit$|Start run|Delete$|Cancel run)/ })
  await expect(actions).toHaveText([/^Watch/, 'Edit', 'Start run', 'Cancel run', ''])
  await bob.page.getByRole('button', { name: 'Cancel run' }).click()
  const dialog = bob.page.getByRole('alertdialog')
  await dialog.getByLabel('Reason').fill('Not enough healers')
  await dialog.getByRole('button', { name: 'Cancel run' }).click()
  await expect(bob.page.getByRole('main').getByText('Not enough healers')).toBeVisible()
  await expect(post.locator('.embed')).toContainText('This run was cancelled.')
  await expect(post.locator('.embed')).toContainText('Not enough healers')
  await expect(post.locator('.embed')).not.toContainText('Bob Leader')
  await expect(carols.getByText('Not enough healers')).toBeVisible()
  await expect(carols.getByRole('button', { name: 'Change your sign-up' })).toHaveCount(0)
  await bob.page.getByRole('button', { name: 'Restore run' }).click()
  await expect(post.getByRole('button', { name: 'Tank' })).toBeVisible()
  await expect(carols.getByText('This run was cancelled')).toHaveCount(0)

  // The raid leader takes the run off Discord.
  await bob.page.goto(`/?event=${ev.id}`)
  await panel.getByRole('button', { name: 'Edit' }).click()
  await expect(panel.getByLabel('Discord channel')).toContainText('Usual channel (#raids)')
  await panel.getByLabel('Post on Discord').click()
  await expect(panel.getByLabel('Discord channel')).toBeHidden()
  await panel.getByRole('button', { name: 'Save' }).click()
  await expect(post).toHaveCount(0)

  for (const c of [alice, bob, carol]) await c.context.close()
  await discord.close()
})
