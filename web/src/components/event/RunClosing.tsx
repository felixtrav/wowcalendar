import { LockIcon, LockOpenIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { Button } from '@/components/ui/button'
import type { RosterState } from './useRosterState'
import { useOwnRosterWrite } from './useOwnRosterWrite'

/** Whether the roster is locked or the run closed. Its raid leader closes a run that has begun, and can always reopen it. */
export function RunClosing({ state }: { state: RosterState }) {
  const { t } = useTranslation()
  const { roster, occurrence, manage } = state
  const { busy, run } = useOwnRosterWrite(roster.eventId, occurrence)
  const close = (closed: boolean, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setClosed(roster.eventId, occurrence, closed),
      t(closed ? 'roster.runClosed' : 'roster.runReopened'),
      t('roster.closeFailed'),
      undoable ? () => void close(!closed, false) : undefined,
    )
  if (roster.cancellation || (state.unlocked && !(manage && state.started))) return null
  if (!manage) return <p className="text-sm text-muted-foreground">{t(roster.open ? 'roster.locked' : 'roster.closed')}</p>
  return (
    <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
      <p className="min-w-48 flex-1">{t(!roster.open ? 'roster.reopenHint' : roster.started ? 'roster.lockedHint' : 'roster.closeHint')}</p>
      {state.started ? (
        <Button size="sm" variant="outline" disabled={busy} onClick={() => void close(roster.open)}>
          {roster.open ? <LockIcon aria-hidden /> : <LockOpenIcon aria-hidden />}
          {t(roster.open ? 'roster.closeRun' : 'roster.reopenRun')}
        </Button>
      ) : null}
    </div>
  )
}
