import { useTranslation } from 'react-i18next'
import { Segmented } from '@/components/ui/segmented'
import { sameClock } from '@/lib/time'
import { cn } from '@/lib/utils'
import { useViewer } from '@/lib/useViewer'

/** Server time (what guilds announce) or the viewer's own clock. */
export function TimeZoneToggle({ className }: { className?: string }) {
  const { t } = useTranslation()
  const { fmt, serverTimeZone, localTimeZone, setTimeZone } = useViewer()
  if (sameClock(localTimeZone, serverTimeZone)) {
    return <span className={cn('text-xs text-muted-foreground max-lg:hidden', className)}>{t('event.inServerTime')}</span>
  }
  return (
    <div className={className}>
      <Segmented<'server' | 'local'>
        value={fmt.timeZone === serverTimeZone ? 'server' : 'local'}
        onChange={(v) => setTimeZone(v === 'server' ? '' : localTimeZone)}
        label={t('calendar.timesShown')}
        boxed
        options={[
          { value: 'server', label: t('calendar.serverTime') },
          { value: 'local', label: t('calendar.localTime') },
        ]}
      />
    </div>
  )
}
