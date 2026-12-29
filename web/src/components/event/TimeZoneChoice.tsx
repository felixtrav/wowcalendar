import { useTranslation } from 'react-i18next'
import { Checkbox } from '@/components/ui/checkbox'
import { formatDateTime, timeZoneLabel, type FormatOptions } from '@/lib/time'
import { useViewer } from '@/lib/useViewer'

/** Which clock the times above are on: the server's, unless the creator prefers their own. */
export function TimeZoneChoice({
  value,
  start,
  fmt,
  onChange,
}: {
  value: string
  start: number | null
  fmt: FormatOptions
  onChange: (timeZone: string) => void
}) {
  const { t } = useTranslation()
  const { serverTimeZone, localTimeZone: local } = useViewer()
  const at = start ?? undefined
  const server = value === serverTimeZone
  return (
    <div className="grid gap-2">
      {local !== serverTimeZone ? (
        <div className="flex items-start gap-2 text-sm">
          <Checkbox
            id="ev-local-time"
            className="mt-0.5"
            checked={value === local}
            onCheckedChange={(v) => onChange(v === true ? local : serverTimeZone)}
            aria-describedby="ev-tz-note"
          />
          <label htmlFor="ev-local-time">{t('event.useLocalTime', { zone: timeZoneLabel(local, at) })}</label>
        </div>
      ) : null}
      <p id="ev-tz-note" className="text-xs text-muted-foreground tabular-nums" data-testid="time-zone-note">
        {server
          ? t('event.inServerTime')
          : // The checkbox already names the local zone.
            value !== local && t('event.inOtherTime', { zone: timeZoneLabel(value, at) })}{' '}
        {!server && start !== null ? t('event.serverStart', { when: formatDateTime(start, { ...fmt, timeZone: serverTimeZone }) }) : null}
      </p>
    </div>
  )
}
