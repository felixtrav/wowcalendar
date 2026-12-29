import { Link, useRouterState } from '@tanstack/react-router'
import { LockKeyholeIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { loginUrl } from '@/api/client'
import { useInfo } from '@/api/queries'
import { buttonVariants } from '@/components/ui/button'
import { cn } from '@/lib/utils'

export function DiscordMark({ className }: { className?: string }) {
  return (
    <svg viewBox="0 0 24 24" fill="currentColor" className={cn('size-4', className)} aria-hidden>
      <path d="M20.3 4.4A19.8 19.8 0 0 0 15.4 2.9l-.2.5c1.7.4 3.2 1.1 4.6 2-2.6-1.3-5.2-1.9-7.8-1.9s-5.2.6-7.8 1.9c1.4-.9 3-1.6 4.7-2l-.3-.5A19.7 19.7 0 0 0 3.7 4.4C.6 9-.2 13.5.2 17.9a19.9 19.9 0 0 0 6 3l1.3-2.1a12.8 12.8 0 0 1-2-1l.5-.4a14.2 14.2 0 0 0 12.1 0l.5.4a13 13 0 0 1-2 1l1.3 2.1a19.8 19.8 0 0 0 6-3c.5-5.1-.8-9.6-3.6-13.5ZM8 15.2c-1.2 0-2.1-1.1-2.1-2.4S6.8 10.4 8 10.4s2.2 1.1 2.1 2.4c0 1.3-.9 2.4-2.1 2.4Zm8 0c-1.2 0-2.1-1.1-2.1-2.4s.9-2.4 2.1-2.4 2.2 1.1 2.1 2.4c0 1.3-.9 2.4-2.1 2.4Z" />
    </svg>
  )
}

/** Starts the Discord sign-in and comes back to `returnTo` (default: this page). */
export function DiscordButton({ returnTo, className, compact }: { returnTo?: string; className?: string; compact?: boolean }) {
  const { t } = useTranslation()
  // Re-render on navigation so the link always returns to where the visitor is now.
  const here = useRouterState({ select: (s) => s.location.href })
  return (
    <a
      href={loginUrl(returnTo ?? here)}
      className={cn(buttonVariants({ variant: 'secondary', size: compact ? 'sm' : 'default' }), 'wc-discord wc-bevel hover:text-white', className)}
    >
      <DiscordMark />
      {t('auth.signIn')}
    </a>
  )
}

/** For the few with an admin login, which works without Discord. */
export function AdminSignInLink({ className }: { className?: string }) {
  const { t } = useTranslation()
  return (
    <Link to="/admin/login" className={cn('text-xs text-muted-foreground underline underline-offset-2 hover:text-foreground', className)}>
      {t('adminLogin.link')}
    </Link>
  )
}

/** What signing in gets you, with a way into the Discord for people who aren't in it yet. */
export function SignInCard({ title, body, returnTo, icon }: { title: string; body: string; returnTo?: string; icon?: ReactNode }) {
  const { t } = useTranslation()
  const { inviteUrl, instance } = useInfo()
  return (
    <section className="wc-frame grid justify-items-center gap-3 rounded-lg bg-card px-5 py-6 text-center" aria-label={title}>
      <span className="text-primary [&_svg]:size-7">{icon ?? <LockKeyholeIcon aria-hidden />}</span>
      <h2 className="text-base font-semibold">{title}</h2>
      <p className="max-w-sm text-sm text-muted-foreground">{body}</p>
      <DiscordButton returnTo={returnTo} />
      {inviteUrl ? (
        <p className="text-sm text-muted-foreground">
          {t('auth.notInDiscord')}{' '}
          <a href={inviteUrl} target="_blank" rel="noopener noreferrer" className="font-medium text-primary underline underline-offset-2">
            {t('auth.joinDiscord', { name: instance.calendarName })}
          </a>
        </p>
      ) : (
        <p className="text-xs text-muted-foreground">{t('auth.membersOnlyNote')}</p>
      )}
      <AdminSignInLink />
    </section>
  )
}
