import { Link } from '@tanstack/react-router'
import { LogOutIcon, PinIcon, PinOffIcon } from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useInfo, useMe } from '@/api/queries'
import { UserAvatar } from '@/components/ui/avatar'
import { Tooltip } from '@/components/ui/tooltip'
import { readLocal, STORAGE_KEYS, writeLocal } from '@/lib/storage'
import { cn } from '@/lib/utils'
import { InboxBadge, RequestsBadge, useUnreadCount } from './InboxBadge'
import { Emblem } from './Emblem'
import { GuildTags } from './GuildTags'
import { DiscordButton } from './SignIn'
import { ADMIN_NAV, CATALOG_NAV, CHARACTERS_NAV, MAIN_NAV, MEMBERS_NAV, MY_ACTIVITY_NAV, PUBLIC_NAV, RAIDS_NAV, type NavItem } from './navItems'
import { signOut } from './signOut'

export function useRailPinned() {
  const [pinned, setPinned] = useState(() => readLocal<boolean>(STORAGE_KEYS.railPinned, false))
  const toggle = () =>
    setPinned((p) => {
      writeLocal(STORAGE_KEYS.railPinned, !p)
      return !p
    })
  return [pinned, toggle] as const
}

function RailLink({ item, expanded }: { item: NavItem; expanded: boolean }) {
  const { t } = useTranslation()
  const label = t(item.labelKey)
  const unread = useUnreadCount()
  const Icon = item.icon
  return (
    <li>
      <Tooltip content={label} side="right" disabled={expanded}>
        <Link
          to={item.to}
          activeOptions={{ exact: item.to === '/', includeSearch: false }}
          aria-label={expanded ? undefined : label}
          className={cn(
            'group relative flex h-10 items-center gap-3 rounded-lg px-2.5 text-sm font-medium text-muted-foreground transition-colors outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50',
            'data-[status=active]:bg-accent data-[status=active]:text-primary data-[status=active]:shadow-[inset_3px_0_0_0_var(--primary)] rtl:data-[status=active]:shadow-[inset_-3px_0_0_0_var(--primary)]',
          )}
        >
          <Icon className="size-5 shrink-0" aria-hidden />
          <span className={cn('truncate transition-opacity duration-150', expanded ? 'opacity-100' : 'pointer-events-none w-0 opacity-0')}>{label}</span>
          {item.badge === 'inbox' && unread > 0 ? <InboxBadge className={cn('absolute', expanded ? 'end-2' : 'end-0.5 top-0.5')} /> : null}
          {item.badge === 'requests' ? <RequestsBadge className={cn('absolute', expanded ? 'end-2' : 'end-0.5 top-0.5')} /> : null}
        </Link>
      </Tooltip>
    </li>
  )
}

/**
 * 56 px icon rail that expands to 240 px on hover, focus or pin. It can expand
 * between press and release, so whatever is under the pointer must neither be
 * replaced nor move, or the click is lost.
 */
export function NavRail({ pinned, onTogglePin }: { pinned: boolean; onTogglePin: () => void }) {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const isAdmin = !!me?.permissions.admin
  const [hover, setHover] = useState(false)
  // Hover intent: expand only when the pointer rests on the rail, collapse at once on leave.
  const hoverTimer = useRef<ReturnType<typeof setTimeout> | undefined>(undefined)
  useEffect(() => () => clearTimeout(hoverTimer.current), [])
  const [focusWithin, setFocusWithin] = useState(false)
  const expanded = pinned || hover || focusWithin
  const name = useInfo().instance.calendarName || t('app.name')

  return (
    <nav
      aria-label={t('nav.main')}
      onMouseEnter={() => {
        clearTimeout(hoverTimer.current)
        hoverTimer.current = setTimeout(() => setHover(true), 200)
      }}
      onMouseLeave={() => {
        clearTimeout(hoverTimer.current)
        setHover(false)
      }}
      onFocus={() => setFocusWithin(true)}
      onBlur={(e) => {
        if (!e.currentTarget.contains(e.relatedTarget as Node | null)) setFocusWithin(false)
      }}
      className={cn(
        'fixed inset-y-0 start-0 z-40 hidden flex-col border-e border-border bg-card py-3 transition-[width,box-shadow] duration-150 md:flex',
        expanded ? 'w-(--rail-expanded)' : 'w-(--rail-collapsed)',
        expanded && !pinned && 'shadow-xl',
      )}
    >
      <div className="relative flex h-10 items-center gap-3 px-3">
        <Link
          to="/"
          className="flex min-w-0 items-center gap-3 rounded-lg outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50"
          aria-label={expanded ? undefined : name}
        >
          <Emblem />
          <span className={cn('grid min-w-0 gap-0.5 transition-opacity', expanded ? 'opacity-100' : 'w-0 opacity-0')}>
            <span className="truncate font-display text-[0.9375rem]/5 font-bold text-primary">{name}</span>
            {/* Holds the place of the tags, which aren't part of the link. */}
            {expanded ? <span className="h-4" /> : null}
          </span>
        </Link>
        {expanded ? <GuildTags className="pointer-events-none absolute start-0 bottom-0.5 ms-14" /> : null}
      </div>

      <div className="mt-4 flex flex-1 flex-col overflow-y-auto overflow-x-hidden px-2">
        <ul className="flex flex-col gap-1">
          {(me ? [...MAIN_NAV.slice(0, 1), RAIDS_NAV, ...(me.permissions.signUp ? [CHARACTERS_NAV] : []), MEMBERS_NAV, ...MAIN_NAV.slice(1)] : PUBLIC_NAV).map(
            (item) => (
              <RailLink key={item.to} item={item} expanded={expanded} />
            ),
          )}
          {me && !isAdmin ? <RailLink item={CATALOG_NAV} expanded={expanded} /> : null}
          {me && !isAdmin ? <RailLink item={MY_ACTIVITY_NAV} expanded={expanded} /> : null}
        </ul>
        {isAdmin ? (
          // At the bottom, away from everyone's links.
          <div className="mt-auto pt-10">
            <div className="mx-2 mb-3 h-px bg-border" role="separator" />
            {/* Keeps its height while hidden, or the links below would move from under the pointer. */}
            <p
              className={cn(
                'mb-1 px-2.5 text-[0.6875rem] font-semibold tracking-wide whitespace-nowrap text-muted-foreground uppercase transition-opacity duration-150',
                !expanded && 'opacity-0',
              )}
            >
              {t('nav.admin')}
            </p>
            <ul className="flex flex-col gap-1" aria-label={t('nav.admin')}>
              {ADMIN_NAV.map((item) => (
                <RailLink key={item.to} item={item} expanded={expanded} />
              ))}
            </ul>
          </div>
        ) : null}
      </div>

      <div className={cn('flex flex-col gap-1 px-2 pt-2', isAdmin && 'mt-3 border-t border-border')}>
        {me ? null : <DiscordButton iconOnly={!expanded} className={cn('mb-3 h-10 w-full', !expanded && 'px-0 [&_svg]:size-5')} />}
        <Tooltip content={pinned ? t('nav.unpin') : t('nav.pin')} side="right" disabled={expanded}>
          <button
            type="button"
            onClick={onTogglePin}
            aria-pressed={pinned}
            aria-label={pinned ? t('nav.unpin') : t('nav.pin')}
            className="flex h-10 items-center gap-3 rounded-lg px-2.5 text-sm text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50"
          >
            {pinned ? <PinOffIcon className="size-5 shrink-0" aria-hidden /> : <PinIcon className="size-5 shrink-0" aria-hidden />}
            <span className={cn('truncate', !expanded && 'w-0 opacity-0')} aria-hidden>
              {pinned ? t('nav.unpin') : t('nav.pin')}
            </span>
          </button>
        </Tooltip>
        {me ? (
          <div className="flex h-12 items-center gap-3 rounded-lg px-1.5">
            <UserAvatar name={me.user.name} src={me.user.avatarUrl} className="size-8" />
            <div className={cn('min-w-0 flex-1', !expanded && 'sr-only')}>
              <p className="truncate text-sm font-medium">{me.user.name}</p>
              <p className="truncate text-xs text-muted-foreground">{t(`roles.${me.user.role}`)}</p>
            </div>
            <Tooltip content={t('nav.signOut')} side="right" disabled={expanded}>
              <button
                type="button"
                onClick={() => void signOut()}
                aria-label={t('nav.signOut')}
                className={cn(
                  'flex size-8 shrink-0 items-center justify-center rounded-md text-muted-foreground outline-none hover:bg-accent hover:text-accent-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50',
                  !expanded && 'sr-only-focusable',
                )}
              >
                <LogOutIcon className="size-4" aria-hidden />
              </button>
            </Tooltip>
          </div>
        ) : null}
      </div>
    </nav>
  )
}
