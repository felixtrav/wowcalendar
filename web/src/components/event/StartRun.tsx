import { LockOpenIcon, PlayIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { useRoster } from '@/api/queries'
import type { CalEvent } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Tooltip } from '@/components/ui/tooltip'
import { useOwnRosterWrite } from './useOwnRosterWrite'
import { useNextNight } from './useRosterState'

/**
 * Starts a run, which locks its roster for members, or unlocks it again. For
 * its raid leader, until the run is closed. A series without a picked night
 * means its next one, like the roster does.
 */
export function StartRun({ event, occurrence }: { event: CalEvent; occurrence: string | null }) {
  const manage = event.permissions.edit
  const needsNight = event.rrule !== '' && !occurrence
  const next = useNextNight(event.id, manage && needsNight)
  const night = occurrence ?? next.data?.occurrence ?? null
  if (!manage || (needsNight && !night)) return null
  return <StartNight eventId={event.id} night={night} />
}

function StartNight({ eventId, night }: { eventId: string; night: string | null }) {
  const { t } = useTranslation()
  const { data: roster } = useRoster(eventId, night)
  const { busy, run } = useOwnRosterWrite(eventId, night)
  const start = (started: boolean, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setStarted(eventId, night, started),
      t(started ? 'roster.runStarted' : 'roster.runUnlocked'),
      t('roster.closeFailed'),
      undoable ? () => void start(!started, false) : undefined,
    )
  if (!roster?.open) return null
  const button = (
    <Button size="sm" variant="outline" disabled={busy} onClick={() => void start(!roster.started)}>
      {roster.started ? <LockOpenIcon aria-hidden /> : <PlayIcon aria-hidden />}
      {t(roster.started ? 'roster.unlock' : 'roster.startRun')}
    </Button>
  )
  return roster.started ? (
    button
  ) : (
    <Tooltip content={t('roster.startHint')} side="bottom">
      {button}
    </Tooltip>
  )
}
