import { LockIcon, LockOpenIcon, PlayIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { Button } from '@/components/ui/button'
import type { RosterState } from './useRosterState'
import { useOwnRosterWrite } from './useOwnRosterWrite'

/**
 * Where a run stands. Its raid leader starts it, which locks the roster for
 * members, and closes it when it's over; either can be taken back.
 */
export function RunClosing({ state }: { state: RosterState }) {
  const { t } = useTranslation()
  const { roster, occurrence, manage } = state
  const { busy, run } = useOwnRosterWrite(roster.eventId, occurrence)
  const start = (started: boolean, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setStarted(roster.eventId, occurrence, started),
      t(started ? 'roster.runStarted' : 'roster.runUnlocked'),
      t('roster.closeFailed'),
      undoable ? () => void start(!started, false) : undefined,
    )
  const close = (closed: boolean, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setClosed(roster.eventId, occurrence, closed),
      t(closed ? 'roster.runClosed' : 'roster.runReopened'),
      t('roster.closeFailed'),
      undoable ? () => void close(!closed, false) : undefined,
    )
  if (!manage) {
    if (roster.open && !roster.started) return null
    return <p className="text-sm text-muted-foreground">{t(roster.open ? 'roster.locked' : 'roster.closed')}</p>
  }
  const hint = !roster.open ? 'reopenHint' : roster.started ? 'lockedHint' : state.started ? 'closeHint' : 'startHint'
  return (
    <div className="flex flex-wrap items-center gap-3 text-sm text-muted-foreground">
      <p className="min-w-48 flex-1">{t(`roster.${hint}`)}</p>
      <div className="flex flex-wrap gap-2">
        {roster.open ? (
          <Button size="sm" variant="outline" disabled={busy} onClick={() => void start(!roster.started)}>
            {roster.started ? <LockOpenIcon aria-hidden /> : <PlayIcon aria-hidden />}
            {t(roster.started ? 'roster.unlock' : 'roster.startRun')}
          </Button>
        ) : null}
        {state.started ? (
          <Button size="sm" variant="outline" disabled={busy} onClick={() => void close(roster.open)}>
            {roster.open ? <LockIcon aria-hidden /> : <LockOpenIcon aria-hidden />}
            {t(roster.open ? 'roster.closeRun' : 'roster.reopenRun')}
          </Button>
        ) : null}
      </div>
    </div>
  )
}
