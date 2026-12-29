import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { keys } from '@/api/keys'
import type { Roster } from '@/api/types'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'

/**
 * Runs a roster change, shows the roster the server answers with, and refreshes
 * the calendar's numbers. `undo` puts a button on the confirmation.
 * Resolves to whether it worked.
 */
export function useOwnRosterWrite(eventId: string, occurrence: string | null) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [busy, setBusy] = useState(false)
  const run = async (job: () => Promise<Roster>, done: string, failed: string, undo?: () => void): Promise<boolean> => {
    setBusy(true)
    try {
      qc.setQueryData<Roster>(keys.roster(eventId, occurrence), await job())
      toast({ title: done, variant: 'success', action: undo && { label: t('common.undo'), onClick: undo } })
      void qc.invalidateQueries({ queryKey: keys.eventsAll })
      return true
    } catch (err) {
      toast.error(failed, errorMessage(err, t))
      // Someone may have changed the roster meanwhile; show how it really is.
      void qc.invalidateQueries({ queryKey: keys.rosters(eventId) })
      return false
    } finally {
      setBusy(false)
    }
  }
  return { busy, run }
}
