import { LockIcon, LockOpenIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import type { Roster } from '@/api/types'
import { Button } from '@/components/ui/button'
import { useOwnRosterWrite } from './useOwnRosterWrite'

/** Whether a run that has started is still going. Its raid leader closes it, and can always reopen it. */
export function RunClosing({ roster, occurrence, manage }: { roster: Roster; occurrence: string | null; manage: boolean }) {
  const { t } = useTranslation()
  const { busy, run } = useOwnRosterWrite(roster.eventId, occurrence)
  const set = (closed: boolean, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setClosed(roster.eventId, occurrence, closed),
      t(closed ? 'roster.runClosed' : 'roster.runReopened'),
      t('roster.closeFailed'),
      undoable ? () => void set(!closed, false) : undefined,
    )
  if (roster.open && !manage) return null
  return (
    <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
      <p className="min-w-48 flex-1">{t(roster.open ? 'roster.closeHint' : manage ? 'roster.reopenHint' : 'roster.closed')}</p>
      {manage ? (
        <Button size="sm" variant="outline" disabled={busy} onClick={() => void set(roster.open)}>
          {roster.open ? <LockIcon aria-hidden /> : <LockOpenIcon aria-hidden />}
          {t(roster.open ? 'roster.closeRun' : 'roster.reopenRun')}
        </Button>
      ) : null}
    </div>
  )
}
