import { useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { keys } from '@/api/keys'
import type { Characters } from '@/api/types'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'

/** Runs a change to the member's characters and shows the list the server answers with. */
export function useCharacterWrite() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [busy, setBusy] = useState(false)
  const run = async (job: () => Promise<Characters>) => {
    setBusy(true)
    try {
      qc.setQueryData<Characters>(keys.characters, await job())
      void qc.invalidateQueries({ queryKey: keys.members })
      return true
    } catch (err) {
      toast.error(t('characters.saveFailed'), errorMessage(err, t))
      return false
    } finally {
      setBusy(false)
    }
  }
  return { busy, run }
}
