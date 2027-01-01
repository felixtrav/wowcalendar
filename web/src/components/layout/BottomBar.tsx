import { Link, useNavigate } from '@tanstack/react-router'
import { LogOutIcon, MenuIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/queries'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { cn } from '@/lib/utils'
import { InboxBadge } from './InboxBadge'
import { ADMIN_NAV, CATALOG_NAV, CHARACTERS_NAV, MAIN_NAV, MEMBERS_NAV, MY_ACTIVITY_NAV, PUBLIC_NAV, RAIDS_NAV, type NavItem } from './navItems'
import { DiscordButton } from './SignIn'
import { signOut } from './signOut'

const itemClass =
  'relative flex flex-1 flex-col items-center justify-center gap-0.5 rounded-lg py-1.5 text-[0.6875rem] font-medium text-muted-foreground outline-none focus-visible:ring-[3px] focus-visible:ring-ring/50 data-[status=active]:text-primary'

/** Under 768 px the rail becomes this bottom bar. */
export function BottomBar() {
  const { t } = useTranslation()
  const { data: me } = useMe()
  const navigate = useNavigate()
  const barClass =
    'fixed inset-x-0 bottom-0 z-40 flex h-16 items-stretch gap-1 border-t border-border bg-card/95 px-2 pb-[env(safe-area-inset-bottom)] backdrop-blur md:hidden'

  const link = (item: NavItem) => {
    const Icon = item.icon
    return (
      <Link key={item.to} to={item.to} activeOptions={{ exact: item.to === '/', includeSearch: false }} className={itemClass}>
        <span className="relative">
          <Icon className="size-5" aria-hidden />
          {item.badge === 'inbox' ? <InboxBadge className="absolute -end-2.5 -top-1.5" /> : null}
        </span>
        <span>{t(item.shortLabel ?? item.labelKey)}</span>
      </Link>
    )
  }

  if (!me) {
    return (
      <nav aria-label={t('nav.main')} className={cn(barClass, 'items-center justify-center')}>
        {PUBLIC_NAV.map(link)}
        <DiscordButton className="flex-2" />
      </nav>
    )
  }
  const { admin, signUp } = me.permissions
  const more = [RAIDS_NAV, ...(signUp ? [CHARACTERS_NAV] : []), MEMBERS_NAV, ...(admin ? [] : [CATALOG_NAV, MY_ACTIVITY_NAV])]
  const entry = (item: NavItem) => {
    const Icon = item.icon
    return (
      <DropdownMenuItem key={item.to} onSelect={() => void navigate({ to: item.to })}>
        <Icon aria-hidden />
        {t(item.labelKey)}
      </DropdownMenuItem>
    )
  }

  return (
    <nav aria-label={t('nav.main')} className={barClass}>
      {MAIN_NAV.map(link)}
      <DropdownMenu>
        <DropdownMenuTrigger className={cn(itemClass)} aria-label={t('nav.more')}>
          <MenuIcon className="size-5" aria-hidden />
          <span aria-hidden>{t('nav.more')}</span>
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" side="top" className="w-56">
          <DropdownMenuLabel>{me.user.name}</DropdownMenuLabel>
          <DropdownMenuSeparator />
          {more.map(entry)}
          {admin ? (
            <>
              <DropdownMenuSeparator />
              <DropdownMenuLabel>{t('nav.admin')}</DropdownMenuLabel>
              {ADMIN_NAV.map(entry)}
            </>
          ) : null}
          <DropdownMenuSeparator />
          <DropdownMenuItem onSelect={() => void signOut()}>
            <LogOutIcon aria-hidden />
            {t('nav.signOut')}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </nav>
  )
}
