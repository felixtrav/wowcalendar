import { useTranslation } from 'react-i18next'
import { useCatalog, useGuildDays } from '@/api/queries'
import { DayIcon } from '@/components/calendar/DayIcon'
import { specialDays } from '@/lib/days'
import { isDateString } from '@/lib/time'

/** Mentions in-game events and guild days on the date someone picks. It never stops them. */
export function DayNotice({ date }: { date: string }) {
  const { t } = useTranslation()
  const { worldEvents } = useCatalog()
  const { data } = useGuildDays()
  const days = isDateString(date) ? specialDays(worldEvents, data?.guildDays ?? [], date, date) : []
  return (
    <div role="status" className="grid gap-1.5 empty:hidden" data-testid="day-notice">
      {days.map((d) => (
        <p key={d.key} className="flex items-start gap-2 text-xs">
          <DayIcon kind={d.kind} className="mt-0.5 size-3.5 shrink-0 text-muted-foreground" />
          <span className="min-w-0 break-words">
            <span className="font-medium">{d.title}</span> <span className="text-muted-foreground">({t(`days.kind.${d.kind}`)})</span>
            {d.note ? <span className="text-muted-foreground"> {d.note}</span> : null}
          </span>
        </p>
      ))}
    </div>
  )
}
