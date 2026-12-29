import { expect, test } from '@playwright/test'
import { signedInContext, uniqueTitle } from './helpers'

test('a raid leader suggests tags, and an officer reviews them', async ({ browser }) => {
  const bob = await signedInContext(browser, 'bob')
  const tagName = uniqueTitle('Attunement')
  const otherName = uniqueTitle('Parsing')

  // Non-admins can browse what exists and suggest what's missing.
  await bob.page.goto('/catalog')
  await expect(bob.page.getByRole('heading', { name: 'Tags', level: 1 })).toBeVisible()
  await bob.page.getByLabel('Name', { exact: true }).fill(tagName)
  await bob.page.getByLabel('Other').fill('For the key runs')
  await bob.page.getByRole('button', { name: 'Send suggestion' }).click()
  await expect(bob.page.getByText(`Suggested “${tagName}”`).first()).toBeVisible()

  await bob.page.getByLabel('Name', { exact: true }).fill(otherName)
  await bob.page.getByRole('button', { name: 'Send suggestion' }).click()
  const mine = bob.page.getByRole('region', { name: 'Your suggestions' })
  await expect(mine.getByText(otherName)).toBeVisible()
  await expect(mine.getByText(tagName)).toBeVisible()
  await expect(mine.getByText('For the key runs')).toBeVisible()

  // Admins see them in the queue; approving the tag creates it for everyone.
  const alice = await signedInContext(browser, 'alice')
  await alice.page.goto('/admin/requests')
  const tagRow = alice.page.getByRole('listitem').filter({ hasText: tagName })
  await expect(tagRow).toContainText('Suggested by')
  await tagRow.getByRole('button', { name: `Approve ${tagName}` }).click()
  await expect(alice.page.getByText(`“${tagName}” created`).first()).toBeVisible()
  await expect(alice.page.getByRole('listitem').filter({ hasText: tagName })).toHaveCount(0)

  // Rejecting the other tells the requester why.
  const otherRow = alice.page.getByRole('listitem').filter({ hasText: otherName })
  await otherRow.getByRole('button', { name: `Reject ${otherName}` }).click()
  await otherRow.getByLabel('Note to the requester').fill('We already have enough tags')
  await otherRow.getByRole('button', { name: 'Reject request' }).click()
  await expect(alice.page.getByText(`“${otherName}” rejected`).first()).toBeVisible()

  await bob.page.reload()
  const after = bob.page.getByRole('region', { name: 'Your suggestions' })
  await expect(after.getByRole('listitem').filter({ hasText: tagName })).toContainText('Approved')
  await expect(after.getByRole('listitem').filter({ hasText: otherName })).toContainText('We already have enough tags')
  await expect(bob.page.getByRole('region', { name: 'Tags' }).getByText(tagName)).toBeVisible()

  // Admins create tags directly and have no suggestion form of their own.
  await alice.page.goto('/catalog')
  await expect(alice.page.getByRole('button', { name: 'Send suggestion' })).toHaveCount(0)
})

test('only officers reach the review page', async ({ browser }) => {
  const carol = await signedInContext(browser, 'carol')
  await carol.page.goto('/admin/requests')
  await expect(carol.page.getByRole('heading', { name: 'Requests' })).toHaveCount(0)
  await carol.page.goto('/catalog')
  await expect(carol.page.getByRole('button', { name: 'Send suggestion' })).toBeVisible()
})
