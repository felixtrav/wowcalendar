import { BanIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useRoster } from '@/api/queries'
import { cn } from '@/lib/utils'

/** Says that a run was cancelled, and why. */
export function CancelledNote({ reason, className }: { reason?: string; className?: string }) {
  const { t } = useTranslation()
  return (
    <div role="status" className={cn('flex items-start gap-3 rounded-lg border border-destructive/60 bg-destructive/10 px-4 py-3 text-sm', className)}>
      <BanIcon className="mt-0.5 size-4 shrink-0 text-destructive" aria-hidden />
      <div className="min-w-0">
        <p className="font-semibold">{t('roster.cancelled')}</p>
        {reason ? <p className="mt-0.5 break-words text-muted-foreground">{reason}</p> : null}
      </div>
    </div>
  )
}

/** The same for a night whose roster members can read; nothing while it is on. */
export function NightCancelled({ eventId, occurrence, className }: { eventId: string; occurrence: string | null; className?: string }) {
  const { data } = useRoster(eventId, occurrence)
  return data?.cancellation ? <CancelledNote reason={data.cancellation.reason} className={className} /> : null
}
