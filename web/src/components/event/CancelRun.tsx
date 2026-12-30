import { BanIcon } from 'lucide-react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useRoster } from '@/api/queries'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { useSetCancelled } from './useSetCancelled'

/** Calls one night of a run off, with a reason if there is one to give. */
export function CancelRun({ eventId, occurrence, title }: { eventId: string; occurrence: string | null; title: string }) {
  const { t } = useTranslation()
  const id = useId()
  const { data: roster } = useRoster(eventId, occurrence)
  const { busy, set } = useSetCancelled(eventId, occurrence)
  const [asking, setAsking] = useState(false)
  const [reason, setReason] = useState('')
  if (!roster || roster.cancellation) return null
  return (
    <>
      <Button
        size="sm"
        variant="ghost"
        className="text-muted-foreground"
        disabled={busy}
        onClick={() => {
          setReason('')
          setAsking(true)
        }}
      >
        <BanIcon aria-hidden />
        {t('roster.cancelRun')}
      </Button>
      <ConfirmDialog
        open={asking}
        onOpenChange={setAsking}
        title={t('roster.cancelTitle', { title })}
        description={t('roster.cancelBody')}
        confirmLabel={t('roster.cancelRun')}
        cancelLabel={t('roster.keepRun')}
        destructive
        onConfirm={() => void set(true, reason)}
      >
        <Field id={id} label={t('roster.cancelReason')} requirement="optional">
          <Input id={id} value={reason} maxLength={200} placeholder={t('roster.cancelReasonPlaceholder')} onChange={(e) => setReason(e.target.value)} />
        </Field>
      </ConfirmDialog>
    </>
  )
}
