import { UsersIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { isCancelled } from '@/api/types'
import { SignInCard } from '@/components/layout/SignIn'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { FormatOptions } from '@/lib/time'
import { CancelledNote } from './CancelledNote'
import { PanelFrame, PanelHeader } from './PanelHeader'
import { RunBadges, RunSummary } from './RunSummary'
import { useVisitorRun } from './useVisitorRun'

/** What a visitor sees of a run: when and where, and how to join in. */
export function PublicRunPanel({ id, occurrence, fmt, onClose }: { id: string; occurrence: string | null; fmt: FormatOptions; onClose: () => void }) {
  const { t } = useTranslation()
  const q = useVisitorRun(id, occurrence)
  const { run, missing } = q
  const back = new URLSearchParams({ event: id, ...(occurrence ? { occurrence } : {}), tab: 'roster' })

  return (
    <PanelFrame>
      <PanelHeader
        title={missing ? t('event.notFoundTitle') : (run?.title ?? (q.isError ? t('errors.loadFailed') : t('common.loading')))}
        above={run && !missing ? <RunBadges run={run} /> : null}
        page={run && !missing ? { id, occurrence } : undefined}
        onClose={onClose}
      />
      <div className="grid content-start gap-6 overflow-y-auto px-5 pt-1 pb-8 text-sm">
        {missing ? (
          <p>{t('event.notFoundBody')}</p>
        ) : run ? (
          <>
            {isCancelled(run) ? <CancelledNote /> : null}
            <div className="grid gap-4">
              <RunSummary run={run} fmt={fmt} />
            </div>
            <SignInCard icon={<UsersIcon aria-hidden />} title={t('auth.rosterTitle')} body={t('auth.rosterBody')} returnTo={`/?${back}`} />
          </>
        ) : q.isError ? (
          <Button size="sm" variant="outline" className="w-fit" onClick={() => void q.refetch()}>
            {t('common.retry')}
          </Button>
        ) : (
          <Skeleton className="h-40 w-full" />
        )}
      </div>
    </PanelFrame>
  )
}
