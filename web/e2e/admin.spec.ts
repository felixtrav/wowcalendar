import { expect, test } from '@playwright/test'
import { api, createEvent, midWeekDate, signedInContext, uniqueTitle } from './helpers'

const NOT_FOUND = 'Page not found'

test('admins manage tags and settings, and changes reach everyone', async ({ browser }) => {
  const alice = await signedInContext(browser, 'alice')
  const tag = uniqueTitle('Family')
  await alice.page.goto('/admin/tags')
  await alice.page.getByLabel('Tag name').fill(tag)
  await alice.page.getByRole('button', { name: 'Add tag' }).click()
  await expect(alice.page.getByText(`Tag “${tag}” created`).first()).toBeVisible()
  await expect(alice.page.getByRole('list', { name: 'Tags in display order' }).getByLabel(`Name of tag ${tag}`)).toHaveValue(tag)

  // Writers can use the new tag immediately.
  const bob = await signedInContext(browser, 'bob')
  const tags = await api<{ tags: { name: string }[] }>(bob.page, 'GET', '/api/tags')
  expect(tags.tags.map((t) => t.name)).toContain(tag)

  const name = uniqueTitle('Our calendar')
  await alice.page.goto('/admin/settings')
  const quota = alice.page.getByLabel('Total storage (MB)')
  await expect(quota).toHaveValue('2048')
  await expect(alice.page.getByText('of 2,048 MB')).toBeVisible()
  await quota.fill('750')
  await alice.page.getByLabel('Guild calendar name').fill(name)
  await alice.page.getByRole('button', { name: 'Save' }).first().click()
  await expect(alice.page.getByText('Settings saved').first()).toBeVisible()
  await alice.page.reload()
  await expect(quota).toHaveValue('750')
  await bob.page.reload()
  await expect(bob.page.getByRole('navigation', { name: 'Main navigation' }).first().getByRole('link', { name })).toBeAttached()

  // The audit log records both changes.
  await alice.page.goto('/activity')
  await expect(alice.page.getByText('created a tag').first()).toBeVisible()
  await expect(alice.page.getByText('updated settings').first()).toBeVisible()

  await alice.context.close()
  await bob.context.close()
})

test('an admin sets which Discord server may sign in', async ({ browser }) => {
  const { context, page } = await signedInContext(browser, 'alice')
  await page.goto('/admin/settings')
  const field = page.getByLabel('Discord server ID')
  await expect(field).toHaveValue('100000000000000001')
  const save = page.getByRole('button', { name: 'Save' }).first()

  // Moving to another server could lock everyone out, so it asks first.
  await field.fill('Our guild')
  await save.click()
  const dialog = page.getByRole('alertdialog', { name: 'Change the Discord server?' })
  await dialog.getByRole('button', { name: 'Change server' }).click()
  await expect(page.getByText(/must be the server's numeric ID/).first()).toBeVisible()
  await field.fill('100000000000000002')
  await save.click()
  await dialog.getByRole('button', { name: 'Cancel' }).click()
  await page.reload()
  await expect(field).toHaveValue('100000000000000001')
  await context.close()
})

test('non-admins cannot reach admin pages', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  for (const path of ['/admin/people', '/admin/tags', '/admin/settings', '/admin/trash']) {
    await bob.page.goto(path)
    await expect(bob.page.getByRole('heading', { level: 1 })).toHaveText(NOT_FOUND)
  }
  // Their activity page only lists their own changes.
  await bob.page.goto('/activity')
  await expect(bob.page.getByRole('heading', { name: 'My activity' })).toBeVisible()
  await bob.context.close()
})

test('an admin changes an event’s owner from the panel', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const ev = await createEvent(bob.page, uniqueTitle('Car pool'))
  const alice = await signedInContext(browser, 'alice')
  await alice.page.goto(`/?event=${ev.id}`)
  const panel = alice.page.getByRole('complementary', { name: ev.title })
  await expect(panel.getByText('led by Bob Leader')).toBeVisible()
  await panel.getByRole('button', { name: `Change the raid leader of ${ev.title}` }).click()
  await panel.getByLabel('New raid leader').selectOption({ label: 'Alice Officer' })
  await panel.getByRole('button', { name: 'Save' }).click()
  await expect(alice.page.getByText('Alice Officer now leads this run').first()).toBeVisible()
  await expect(panel.getByText('led by Alice Officer')).toBeVisible()

  // Bob no longer leads it, so there is nothing left to change.
  await bob.page.goto(`/?event=${ev.id}`)
  const bobPanel = bob.page.getByRole('complementary', { name: ev.title })
  await expect(bobPanel.getByText('led by Alice Officer')).toBeVisible()
  await expect(bobPanel.getByRole('button', { name: 'Edit' })).toHaveCount(0)
  await expect(bobPanel.getByRole('button', { name: `Change the raid leader of ${ev.title}` })).toHaveCount(0)

  await alice.context.close()
  await bob.context.close()
})

test('an admin changes a role, then erases a user’s data', async ({ browser }) => {
  // dave signs in, owns an event and leaves a comment.
  const dave = await signedInContext(browser, 'dave')
  const ev = await createEvent(dave.page, uniqueTitle('Dave’s BBQ'), midWeekDate(1))
  await api(dave.page, 'PUT', `/api/events/${ev.id}/signups/me`, {
    characterName: 'Duskblade Stone',
    class: 'rogue',
    spec: 'combat',
    status: 'going',
    note: '',
  })
  await api(dave.page, 'POST', `/api/events/${ev.id}/comments`, { body: 'I will bring the grill' })

  const alice = await signedInContext(browser, 'alice')
  await alice.page.goto('/admin/people')
  const row = alice.page.getByRole('row').filter({ hasText: '@dave' })
  await row.getByRole('combobox', { name: /Role for Dave/ }).click()
  await alice.page.getByRole('option', { name: 'Member' }).click()
  await expect.poll(async () => (await api<{ user: { role: string } }>(dave.page, 'GET', '/api/me')).user.role).toBe('viewer')

  await row.getByRole('button', { name: /Erase Dave Leader's data/ }).click()
  const dialog = alice.page.getByRole('dialog', { name: /Erase Dave Leader's data/ })
  await dialog.getByLabel('Give their runs to').selectOption({ label: 'Bob Leader (bob)' })
  const erase = dialog.getByRole('button', { name: 'Erase data' })
  await expect(erase).toBeDisabled()
  await dialog.getByRole('checkbox').check()
  await erase.click()
  await expect(alice.page.getByText("Dave Leader's data was erased").first()).toBeVisible()

  // The row stays as an anonymous placeholder with no actions.
  const erased = alice.page.getByRole('row').filter({ hasText: 'Deleted user' })
  await expect(erased.getByText('Erased')).toBeVisible()
  await expect(erased.getByRole('button', { name: /Erase/ })).toHaveCount(0)

  // dave is signed out; the event lives on under bob; the comment is gone.
  const res = await dave.page.request.get('/api/me')
  expect(res.status()).toBe(401)
  const detail = await api<{ owner: { name: string } }>(alice.page, 'GET', `/api/events/${ev.id}`)
  expect(detail.owner.name).toBe('Bob Leader')
  const comments = await api<{ comments: { body: string }[] }>(alice.page, 'GET', `/api/events/${ev.id}/comments`)
  expect(comments.comments.map((c) => c.body)).not.toContain('I will bring the grill')

  const roster = await api<{ filled: number }>(alice.page, 'GET', `/api/events/${ev.id}/signups`)
  expect(roster.filled).toBe(0)

  await alice.page.goto('/activity')
  await expect(alice.page.getByText("erased a member's data").first()).toBeVisible()

  await alice.context.close()
  await dave.context.close()
})
