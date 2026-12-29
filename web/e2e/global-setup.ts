import { chromium, type FullConfig } from '@playwright/test'
import { api, signedInContext } from './helpers'

/**
 * Everyone who signs in starts as a member. Alice is an officer through
 * DISCORD_ADMIN_USERS; she makes Bob and Dave raid leaders, as an officer
 * would on the Members page.
 */
export default async function globalSetup(config: FullConfig) {
  const browser = await chromium.launch()
  try {
    // Contexts made here don't get the config's `use` options.
    const { baseURL } = config.projects[0]?.use ?? {}
    const alice = await signedInContext(browser, 'alice', { baseURL })
    for (const user of ['bob', 'dave'] as const) {
      const { page, context } = await signedInContext(browser, user, { baseURL })
      const me = (await (await page.request.get('/api/me')).json()) as { user: { id: string } }
      await api(alice.page, 'PATCH', `/api/users/${me.user.id}`, { role: 'writer' })
      await context.close()
    }
    await alice.context.close()
  } finally {
    await browser.close()
  }
}
