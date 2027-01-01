import { expect, test, type Page } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle, type ApiEvent } from './helpers'

const signUp = (page: Page, ev: ApiEvent, characterName: string, cls: string, spec: string, status = 'going') =>
  api(page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName, class: cls, spec, status })

test('a raid leader plans the raid groups, and members see them', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const dave = await signedInContext(browser, 'dave')
  const ev = await createEvent(bob.page, uniqueTitle('Comp'), midWeekDate(1))
  await signUp(bob.page, ev, 'Bobtank Stone', 'warrior', 'protection')
  await signUp(carol.page, ev, 'Carolheal Stone', 'priest', 'holy')
  await signUp(dave.page, ev, 'Davemage Stone', 'mage', 'frost', 'tentative')

  // Without a comp, the page is as ever.
  await carol.page.goto(`/events/${ev.id}`)
  const roster = carol.page.getByRole('region', { name: 'Roster' })
  await expect(roster.getByText('Bobtank Stone')).toBeVisible()
  await expect(carol.page.getByText('Raid comp')).toHaveCount(0)
  await carol.page.goto(`/events/${ev.id}/comp`)
  await expect(carol.page).toHaveURL(new RegExp(`/events/${ev.id}$`))

  const page = bob.page
  await page.goto(`/events/${ev.id}`)
  await page.getByRole('link', { name: 'Raid comp' }).click()
  const players = page.getByRole('region', { name: 'Players' })
  const group = (n: number) => page.getByRole('region', { name: `Group ${n}`, exact: true })
  await expect(page.getByRole('region', { name: /^Group \d+$/ })).toHaveCount(8)
  await expect(players.getByRole('region')).toHaveCount(3)
  await expect(players.getByRole('button', { name: 'Davemage Stone' })).toContainText('Maybe')
  await expect(page.getByRole('button', { name: 'Save' })).toBeDisabled()

  // By clicking, and by dragging: onto a slot, a group, someone else, and back out.
  await players.getByRole('button', { name: 'Bobtank Stone' }).click()
  await group(1).getByRole('button', { name: 'Free' }).first().click()
  await players.getByRole('button', { name: 'Carolheal Stone' }).dragTo(group(2).getByRole('button', { name: 'Free' }).nth(2))
  await players.getByRole('button', { name: 'Davemage Stone' }).dragTo(group(1).getByRole('heading'))
  await expect(group(1).getByRole('listitem').nth(1)).toContainText('Davemage Stone')
  await expect(players.getByRole('button', { name: 'Carolheal Stone' })).toContainText('Group 2')
  await group(1).getByRole('button', { name: 'Bobtank Stone', exact: false }).first().dragTo(group(2).getByRole('listitem').nth(2))
  await expect(group(2).getByRole('listitem').nth(2)).toContainText('Bobtank Stone')
  await expect(group(1).getByRole('listitem').first()).toContainText('Carolheal Stone')
  await group(1).getByRole('listitem').nth(1).getByRole('button').first().dragTo(players.getByRole('region').first())
  await expect(page.getByText('Davemage Stone')).toHaveCount(1)

  // Nothing is lost by accident, and nobody sees it until it is saved.
  await page.getByRole('link', { name: 'Back to run' }).click()
  await page.getByRole('button', { name: 'Keep planning' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Raid comp saved', { exact: true })).toBeVisible()
  await expect(page.getByRole('button', { name: 'Save' })).toBeDisabled()
  await page.getByRole('link', { name: 'Back to run' }).click()
  await expect(page).toHaveURL(new RegExp(`/events/${ev.id}$`))

  await carol.page.goto(`/events/${ev.id}`)
  const fold = carol.page.getByRole('button', { name: /^Roster/ })
  await expect(fold).toHaveAttribute('aria-expanded', 'true')
  await expect(roster.getByText('Bobtank Stone')).toBeVisible()
  await fold.click()
  await expect(roster.getByText('Bobtank Stone')).toHaveCount(0)
  await expect(carol.page.getByRole('region', { name: 'Your sign-up' })).toContainText('Holy Priest')
  const comp = carol.page.getByRole('region', { name: 'Raid comp' })
  await expect(comp.getByText('Bobtank Stone')).toHaveCount(0)
  await comp.getByRole('button', { name: /^Raid comp/ }).click()
  await expect(comp.getByRole('region', { name: 'Group 2', exact: true })).toContainText('Bobtank Stone')
  await expect(comp.getByRole('region', { name: 'Group 1', exact: true })).toContainText('Carolheal Stone(you)')
  await expect(carol.page.getByRole('link', { name: 'Raid comp' })).toHaveCount(0)

  // The comp's own page, which Discord links to, is only to look at for her.
  await carol.page.goto(`/events/${ev.id}/comp`)
  const main = carol.page.getByRole('main')
  await expect(main.getByRole('region', { name: 'Group 1', exact: true })).toContainText('Carolheal Stone(you)')
  await expect(main.getByRole('region', { name: 'Players' })).toHaveCount(0)
  await expect(main.getByRole('button')).toHaveCount(0)
  await main.getByRole('link', { name: 'Back to run' }).click()
  await comp.getByRole('button', { name: /^Raid comp/ }).click()

  // Dropping out frees the slot for everyone and tells the raid leader.
  await signUp(carol.page, ev, 'Carolheal Stone', 'priest', 'holy', 'absent')
  await expect(comp).not.toContainText('Carolheal Stone')
  await page.getByRole('link', { name: 'Raid comp' }).click()
  const notice = page.getByRole('status').filter({ hasText: 'no longer coming' })
  await expect(notice).toContainText('Carolheal Stone Group 1')
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(notice).toHaveCount(0)

  // An empty plan is none.
  await page.getByRole('button', { name: 'Clear' }).click()
  await page.getByRole('button', { name: 'Save' }).click()
  await expect(page.getByText('Raid comp removed', { exact: true })).toBeVisible()
  await expect(comp).toHaveCount(0)
})
