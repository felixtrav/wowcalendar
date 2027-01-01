import { expect, test } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle } from './helpers'

test('members look each other up, and can hide characters', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  const add = (name: string) => api(carol.page, 'POST', '/api/me/characters', { name, class: 'druid', spec: 'restoration', offSpec: 'balance' })
  await add('Lookup Openly')
  await add('Lookup Secretly')
  const ev = await createEvent(bob.page, uniqueTitle('Lookup'), midWeekDate(1))
  await api(carol.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: 'Lookup Secretly', class: 'druid', spec: 'restoration', status: 'going' })

  // One character is hidden where it is set up.
  await carol.page.goto('/characters')
  const own = carol.page.getByTestId('character').filter({ hasText: 'Lookup Secretly' })
  const hide = own.getByRole('button', { name: 'Hide Lookup Secretly from the Members page' })
  await expect(hide).toHaveAttribute('aria-pressed', 'false')
  await hide.click()
  await expect(hide).toHaveAttribute('aria-pressed', 'true')
  await expect(own.getByText('Hidden', { exact: true })).toBeVisible()
  await expect(carol.page.getByTestId('character').filter({ hasText: 'Lookup Openly' }).getByText('Hidden', { exact: true })).toHaveCount(0)

  // Bob isn't an officer, and finds her by her Discord username.
  const page = bob.page
  await page.goto('/')
  await page.getByRole('link', { name: 'Members', exact: true }).click()
  const people = page.getByRole('main').getByRole('listitem')
  await expect(people.filter({ hasText: '@bob' })).toBeVisible()
  await page.getByRole('searchbox', { name: 'Search by Discord name' }).fill('@carol')
  await expect(people).toHaveCount(1)
  await people.getByRole('link').click()
  await expect(page.getByRole('heading', { level: 1, name: 'Carol Member' })).toBeVisible()
  const open = page.getByTestId('character').filter({ hasText: 'Lookup Openly' })
  await expect(open).toContainText('Restoration')
  await expect(page.getByText('Lookup Secretly')).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^Edit/ })).toHaveCount(0)

  // Rosters don't care.
  await page.goto(`/events/${ev.id}`)
  await expect(page.getByTestId('signup-row').filter({ hasText: 'Lookup Secretly' })).toBeVisible()
  await page.goto('/members/no-such-member')
  await expect(page.getByText('Member not found')).toBeVisible()
  await page.goto('/members')
  await page.getByRole('searchbox').fill('nobody-by-this-name')
  await expect(page.getByText('Nobody by that name')).toBeVisible()
})
