import { useQueryClient } from '@tanstack/react-query'
import { useEffect, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useInfoQuery, useMe } from '@/api/queries'
import { clearMemberCache } from '@/api/session'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

/** Waits until we know the guild's settings and whether anyone is signed in. Visitors pass too. */
export function SessionGate({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const me = useMe()
  const info = useInfoQuery()
  const visitor = me.data === null

  // Whatever a member had loaded goes when their session does.
  useEffect(() => {
    if (visitor) clearMemberCache(qc)
  }, [visitor, qc])

  if (me.data !== undefined && info.data) return <>{children}</>

  const error = me.error ?? info.error
  if (!error) {
    return (
      <div className="wc-stone flex h-dvh" aria-busy="true">
        <span className="sr-only" role="status">
          {t('common.loading')}
        </span>
        <div className="hidden w-14 flex-col items-center gap-4 border-e border-border py-4 md:flex">
          {Array.from({ length: 6 }, (_, i) => (
            <Skeleton key={i} className="size-8" />
          ))}
        </div>
        <div className="flex flex-1 flex-col gap-4 p-6">
          <Skeleton className="h-9 w-72" />
          <Skeleton className="flex-1" />
        </div>
      </div>
    )
  }

  return (
    <div className="wc-stone flex h-dvh items-center justify-center p-6">
      <div className="max-w-sm text-center" role="alert">
        <h1 className="text-lg font-semibold">{t('errors.loadAppTitle')}</h1>
        <p className="mt-2 text-sm text-muted-foreground">{error instanceof Error ? error.message : t('errors.generic')}</p>
        <Button
          className="mt-4"
          onClick={() => {
            void me.refetch()
            void info.refetch()
          }}
        >
          {t('common.retry')}
        </Button>
      </div>
    </div>
  )
}
