import { PencilIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { UserAvatar } from '@/components/ui/avatar'
import { Tooltip } from '@/components/ui/tooltip'
import { cn } from '@/lib/utils'
import { presenceLabel, useEventViewers } from '@/realtime/presence'

/** "Dana is viewing" avatars on an open run. */
export function PresenceAvatars({ eventId, className }: { eventId: string; className?: string }) {
  const { t } = useTranslation()
  const viewers = useEventViewers(eventId)
  if (!viewers.length) return null
  const summary = viewers.map((v) => presenceLabel(t, v)).join(', ')
  return (
    <div className={cn('flex items-center gap-2', className)} role="status" aria-live="polite">
      <span className="sr-only">{summary}</span>
      <div className="flex -space-x-1.5 rtl:space-x-reverse" aria-hidden>
        {viewers.slice(0, 4).map((v) => (
          <Tooltip key={v.id} content={presenceLabel(t, v)}>
            <span className="relative inline-flex rounded-full ring-2 ring-card">
              <UserAvatar name={v.name} src={v.avatarUrl} className="size-6" />
              {v.state === 'editing' ? (
                <span className="absolute -end-1 -bottom-1 flex size-3.5 items-center justify-center rounded-full bg-primary text-primary-foreground ring-2 ring-card">
                  <PencilIcon className="size-2" />
                </span>
              ) : null}
            </span>
          </Tooltip>
        ))}
      </div>
      {viewers.length === 1 ? (
        <span className="hidden text-xs text-muted-foreground sm:inline" aria-hidden>
          {summary}
        </span>
      ) : null}
    </div>
  )
}
