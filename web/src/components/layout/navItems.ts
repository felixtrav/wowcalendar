import {
  CalendarDaysIcon,
  CastleIcon,
  FlagIcon,
  HistoryIcon,
  InboxIcon,
  BookmarkIcon,
  MessageSquarePlusIcon,
  Settings2Icon,
  SlidersHorizontalIcon,
  SwordsIcon,
  TagsIcon,
  Trash2Icon,
  UserCogIcon,
  UsersIcon,
  type LucideIcon,
} from 'lucide-react'

export type NavItem = {
  to:
    | '/'
    | '/raids'
    | '/characters'
    | '/members'
    | '/inbox'
    | '/preferences'
    | '/activity'
    | '/catalog'
    | '/admin/requests'
    | '/admin/people'
    | '/admin/tags'
    | '/admin/days'
    | '/admin/settings'
    | '/admin/trash'
  labelKey: string
  /** For the bottom bar, where the full label doesn't fit. */
  shortLabel?: string
  icon: LucideIcon
  badge?: 'inbox' | 'requests'
}

const CALENDAR_NAV: NavItem = { to: '/', labelKey: 'nav.calendar', icon: CalendarDaysIcon }
export const RAIDS_NAV: NavItem = { to: '/raids', labelKey: 'nav.raids', shortLabel: 'nav.raidsShort', icon: CastleIcon }

/** All a visitor gets. */
export const PUBLIC_NAV: NavItem[] = [CALENDAR_NAV, RAIDS_NAV]

/** Shown to everyone who can sign up, so not to admin logins. */
export const CHARACTERS_NAV: NavItem = { to: '/characters', labelKey: 'nav.characters', icon: SwordsIcon }

/** Look up other members and their characters. */
export const MEMBERS_NAV: NavItem = { to: '/members', labelKey: 'nav.members', icon: UsersIcon }

export const MAIN_NAV: NavItem[] = [
  CALENDAR_NAV,
  { to: '/inbox', labelKey: 'nav.inbox', icon: InboxIcon, badge: 'inbox' },
  { to: '/preferences', labelKey: 'nav.preferences', icon: SlidersHorizontalIcon },
]

/** Shown to members (their own activity); officers get it in the admin group. */
export const MY_ACTIVITY_NAV: NavItem = { to: '/activity', labelKey: 'nav.myActivity', icon: HistoryIcon }

/** Shown to members: browse tags and suggest new ones. */
export const CATALOG_NAV: NavItem = { to: '/catalog', labelKey: 'nav.catalog', icon: BookmarkIcon }

export const ADMIN_NAV: NavItem[] = [
  { to: '/admin/people', labelKey: 'nav.people', icon: UserCogIcon },
  { to: '/admin/tags', labelKey: 'nav.tags', icon: TagsIcon },
  { to: '/admin/days', labelKey: 'nav.days', icon: FlagIcon },
  { to: '/admin/requests', labelKey: 'nav.requests', icon: MessageSquarePlusIcon, badge: 'requests' },
  { to: '/activity', labelKey: 'nav.activity', icon: HistoryIcon },
  { to: '/admin/settings', labelKey: 'nav.settings', icon: Settings2Icon },
  { to: '/admin/trash', labelKey: 'nav.trash', icon: Trash2Icon },
]
