import { defineConfig, devices } from '@playwright/test'
import { resolve } from 'node:path'

/**
 * End-to-end tests run against the real Go server with a mock Discord.
 * Set E2E_BASE_URL to test an already-running instance (no servers are started then).
 * E2E_PORT and E2E_DISCORD_PORT move the servers this config starts, e.g. to run
 * the suite next to `make dev`, which already uses 8080 and 9999, or several
 * shards at once (--shard=1/3): each port gets its own data directory.
 */
const external = process.env.E2E_BASE_URL
const port = process.env.E2E_PORT ?? '8080'
const discordPort = process.env.E2E_DISCORD_PORT ?? '9999'
const discordURL = `http://localhost:${discordPort}`
process.env.E2E_DISCORD_URL ??= discordURL
const baseURL = external ?? `http://localhost:${port}`
const repoRoot = resolve(import.meta.dirname, '..')
const dataDir = resolve(import.meta.dirname, 'test-results', `e2e-data-${port}`)

// Tests plan raids around the current time and expect them in one lockout, so
// near the US reset (Tuesday 15:00 UTC) the server plays in Europe, which resets
// half a day later.
const now = new Date()
const nearUsReset = now.getUTCDay() === 2 && now.getUTCHours() >= 12 && now.getUTCHours() < 19

export default defineConfig({
  testDir: './e2e',
  globalSetup: './e2e/global-setup.ts',
  outputDir: `./test-results/artifacts-${port}`,
  fullyParallel: false,
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  timeout: 45_000,
  expect: { timeout: 10_000 },
  reporter: [['list'], ['html', { outputFolder: 'playwright-report', open: 'never' }]],
  use: {
    baseURL,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    locale: 'en-US',
    timezoneId: 'America/New_York',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } } }],
  webServer: external
    ? undefined
    : [
        {
          command: 'go run ./cmd/mockdiscord',
          cwd: repoRoot,
          url: `${discordURL}/healthz`,
          reuseExistingServer: !process.env.CI,
          timeout: 180_000,
          stdout: 'pipe',
          env: { MOCKDISCORD_ADDR: `127.0.0.1:${discordPort}`, MOCKDISCORD_INTERACTIONS_URL: `${baseURL}/api/discord/interactions` },
        },
        {
          // A fresh data directory per run keeps tests independent of local state.
          command: `rm -rf "${dataDir}" && mkdir -p "${dataDir}" && echo "correct horse battery" | go run ./cmd/wowcal admin raidboss && go run ./cmd/wowcal serve`,
          cwd: repoRoot,
          url: `${baseURL}/readyz`,
          reuseExistingServer: !process.env.CI,
          timeout: 180_000,
          stdout: 'pipe',
          env: {
            APP_URL: baseURL,
            LISTEN_ADDR: `:${port}`,
            DATA_DIR: dataDir,
            DB_DRIVER: 'sqlite',
            DB_DSN: resolve(dataDir, 'wowcal.db'),
            DISCORD_URL: discordURL,
            DISCORD_CLIENT_ID: 'wowcal',
            DISCORD_CLIENT_SECRET: 'wowcal-dev-secret',
            DISCORD_GUILD_ID: '100000000000000001',
            DISCORD_INVITE_URL: 'https://discord.gg/example',
            DISCORD_BOT_TOKEN: 'mock-bot',
            // Alice; e2e/global-setup.ts gives the others their roles.
            DISCORD_ADMIN_USERS: '300000000000000001',
            GAME_REGION: nearUsReset ? 'eu' : 'us',
            SERVER_TIME_ZONE: 'America/New_York',
            BLIZZARD_URL: `${discordURL}/bnet`,
            BLIZZARD_CLIENT_ID: 'wowcal',
            BLIZZARD_CLIENT_SECRET: 'wowcal-dev-secret',
            LOG_LEVEL: 'warn',
          },
        },
      ],
})
