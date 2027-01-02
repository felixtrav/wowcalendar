import { expect, test } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle } from './helpers'

test('members look each other up, and can hide characters', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const carol = await signedInContext(browser, 'carol')
  // Names are letters only, and new for every run.
  const last = Array.from(crypto.getRandomValues(new Uint8Array(6)), (n) => 'abcdefghijklmnopqrstuvwxyz'[n % 26]).join('')
  const shown = `Openly L${last}`
  const hidden = `Secretly L${last}`
  const add = (name: string) => api(carol.page, 'POST', '/api/me/characters', { name, class: 'druid', spec: 'restoration', offSpec: 'balance' })
  await add(shown)
  await add(hidden)
  const ev = await createEvent(bob.page, uniqueTitle('Lookup'), midWeekDate(1))
  await api(carol.page, 'PUT', `/api/events/${ev.id}/signups/me`, { characterName: hidden, class: 'druid', spec: 'restoration', status: 'going' })

  // One character is hidden where it is set up.
  await carol.page.goto('/characters')
  const own = carol.page.getByTestId('character').filter({ hasText: hidden })
  const hide = own.getByRole('button', { name: `Hide ${hidden} from the Members page` })
  await expect(hide).toHaveAttribute('aria-pressed', 'false')
  await hide.click()
  await expect(hide).toHaveAttribute('aria-pressed', 'true')
  await expect(own.getByText('Hidden', { exact: true })).toBeVisible()
  await expect(carol.page.getByTestId('character').filter({ hasText: shown }).getByText('Hidden', { exact: true })).toHaveCount(0)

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
  const open = page.getByTestId('character').filter({ hasText: shown })
  await expect(open).toContainText('Restoration')
  const tooltip = (text: string) => page.getByRole('tooltip').filter({ hasText: text })
  await open.getByText('Restoration').hover()
  await expect(tooltip('Main spec')).toBeVisible()
  const off = (await open.getByText('Balance').boundingBox())!
  await page.mouse.move(off.x + off.width / 2, off.y + off.height / 2, { steps: 10 })
  await expect(tooltip('Off spec')).toBeVisible()
  await expect(page.getByText(hidden)).toHaveCount(0)
  await expect(page.getByRole('button', { name: /^Edit/ })).toHaveCount(0)

  // Rosters don't care.
  await page.goto(`/events/${ev.id}`)
  await expect(page.getByTestId('signup-row').filter({ hasText: hidden })).toBeVisible()
  await page.goto('/members/no-such-member')
  await expect(page.getByText('Member not found')).toBeVisible()
  await page.goto('/members')
  await page.getByRole('searchbox').fill('nobody-by-this-name')
  await expect(page.getByText('Nobody by that name')).toBeVisible()
})
