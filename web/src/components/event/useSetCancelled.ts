import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { useOwnRosterWrite } from './useOwnRosterWrite'

/** Cancels a night of a run or restores it, either with a way back. */
export function useSetCancelled(eventId: string, night: string | null) {
  const { t } = useTranslation()
  const { busy, run } = useOwnRosterWrite(eventId, night)
  const set = (cancelled: boolean, reason: string, undoable = true): Promise<boolean> =>
    run(
      () => endpoints.setCancelled(eventId, night, cancelled, reason),
      t(cancelled ? 'roster.runCancelled' : 'roster.runRestored'),
      t('roster.closeFailed'),
      undoable ? () => void set(!cancelled, reason, false) : undefined,
    )
  return { busy, set }
}
