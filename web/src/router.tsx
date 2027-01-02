import { createRootRoute, createRoute, createRouter, lazyRouteComponent, Outlet, type RouteComponent } from '@tanstack/react-router'
import { useMe } from '@/api/queries'
import { AppShell } from '@/components/layout/AppShell'
import { MembersOnly } from '@/components/layout/MembersOnly'
import { SessionGate } from '@/components/layout/SessionGate'
import { NotFound } from '@/components/layout/NotFound'
import { RouteError } from '@/components/layout/RouteError'
import { CalendarPage } from '@/components/calendar/CalendarPage'
import { validateCalendarSearch } from '@/lib/search'

/** Everything but the calendar, the raid guide and the admin sign-in needs a signed-in guild member. */
function membersOnly(Page: RouteComponent) {
  function Members() {
    return (
      <MembersOnly>
        <Page />
      </MembersOnly>
    )
  }
  // Lets the router still load the page's code when a link to it is hovered.
  return Object.assign(Members, { preload: Page.preload })
}

/** Officer pages show Not Found to other members (the API refuses them anyway). */
function adminOnly(Page: RouteComponent) {
  function AdminOnly() {
    return useMe().data?.permissions.admin ? <Page /> : <NotFound />
  }
  return membersOnly(Object.assign(AdminOnly, { preload: Page.preload }))
}

const rootRoute = createRootRoute({
  component: () => (
    <SessionGate>
      <AppShell>
        <Outlet />
      </AppShell>
    </SessionGate>
  ),
  notFoundComponent: NotFound,
})

const calendarRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/',
  validateSearch: validateCalendarSearch,
  component: CalendarPage,
})

/** Which night of a repeating run; without it, the next one. */
const nightSearch = (raw: Record<string, unknown>): { occurrence?: string } =>
  typeof raw.occurrence === 'string' && raw.occurrence.length < 50 ? { occurrence: raw.occurrence } : {}

/** A run on its own page. Visitors see its public side. */
const runRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/events/$eventId',
  validateSearch: nightSearch,
  component: lazyRouteComponent(() => import('@/pages/RunPage'), 'RunPage'),
})

/** The raid groups: its raid leader plans them here, everyone else can look at them. */
const compRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/events/$eventId/comp',
  validateSearch: nightSearch,
  component: membersOnly(lazyRouteComponent(() => import('@/pages/CompPage'), 'CompPage')),
})

const raidsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/raids',
  /** The raid that is open; the first when missing. */
  validateSearch: (raw: Record<string, unknown>): { raid?: string } => (typeof raw['raid'] === 'string' ? { raid: raw['raid'] } : {}),
  component: lazyRouteComponent(() => import('@/pages/RaidsPage'), 'RaidsPage'),
})

const raidRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/raids/$raidId',
  component: lazyRouteComponent(() => import('@/pages/RaidPage'), 'RaidPage'),
})

const charactersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/characters',
  /** How a Battle.net import ended: a number of characters or a reason. The router parses numbers. */
  validateSearch: (raw: Record<string, unknown>): { import?: string } => {
    const v = raw.import
    return typeof v === 'number' || typeof v === 'string' ? { import: String(v).slice(0, 20) } : {}
  },
  component: membersOnly(lazyRouteComponent(() => import('@/pages/CharactersPage'), 'CharactersPage')),
})

const membersRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/members',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/MembersPage'), 'MembersPage')),
})

const memberRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/members/$userId',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/MemberPage'), 'MemberPage')),
})

const adminLoginRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/login',
  component: lazyRouteComponent(() => import('@/pages/admin/AdminLoginPage'), 'AdminLoginPage'),
})

const inboxRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/inbox',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/InboxPage'), 'InboxPage')),
})

const preferencesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/preferences',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/PreferencesPage'), 'PreferencesPage')),
})

const activityRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/activity',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/ActivityPage'), 'ActivityPage')),
})

const catalogRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/catalog',
  component: membersOnly(lazyRouteComponent(() => import('@/pages/CatalogPage'), 'CatalogPage')),
})

const requestsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/requests',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/RequestsPage'), 'RequestsPage')),
})

const peopleRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/people',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/PeoplePage'), 'PeoplePage')),
})

const tagsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/tags',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/TagsPage'), 'TagsPage')),
})

const daysRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/days',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/GuildDaysPage'), 'GuildDaysPage')),
})

const settingsRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/settings',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/SettingsPage'), 'SettingsPage')),
})

const trashRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: '/admin/trash',
  component: adminOnly(lazyRouteComponent(() => import('@/pages/admin/TrashPage'), 'TrashPage')),
})

const routeTree = rootRoute.addChildren([
  calendarRoute,
  runRoute,
  compRoute,
  raidsRoute,
  raidRoute,
  charactersRoute,
  membersRoute,
  memberRoute,
  adminLoginRoute,
  inboxRoute,
  preferencesRoute,
  activityRoute,
  catalogRoute,
  peopleRoute,
  tagsRoute,
  daysRoute,
  requestsRoute,
  settingsRoute,
  trashRoute,
])

export const router = createRouter({ routeTree, defaultPreload: 'intent', scrollRestoration: true, defaultErrorComponent: RouteError })

declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}
