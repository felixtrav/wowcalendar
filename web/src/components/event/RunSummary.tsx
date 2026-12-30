import { ClockIcon, KeyRoundIcon, MapPinnedIcon, RepeatIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { RunItem } from '@/api/types'
import { Badge } from '@/components/ui/badge'
import { eventTimes } from '@/lib/eventText'
import { RunIcon, runColor } from '@/lib/game'
import { dateInZone, formatDateMedium, formatWeekday, sameClock, type FormatOptions } from '@/lib/time'
import { useViewer } from '@/lib/useViewer'
import { describeRRule } from './recurrenceText'

export function Row({ icon, label, children }: { icon: ReactNode; label: string; children: ReactNode }) {
  return (
    <div className="flex gap-3">
      <span className="mt-0.5 text-primary [&_svg]:size-4" aria-hidden>
        {icon}
      </span>
      <div className="min-w-0 flex-1">
        <span className="sr-only">{label}: </span>
        {children}
      </div>
    </div>
  )
}

/** The kind of run in its quality color, plus whether it is certain. */
export function RunBadges({ run }: { run: RunItem }) {
  const { t } = useTranslation()
  const type = useCatalog().runType(run.runType)
  return (
    <div className="flex flex-wrap items-center gap-2">
      <span
        className="inline-flex items-center gap-1.5 rounded-md border px-2 py-0.5 text-xs font-semibold text-foreground"
        style={{ borderColor: runColor(run.runType), background: `color-mix(in oklab, ${runColor(run.runType)} 22%, var(--card))` }}
      >
        <RunIcon kind={type?.kind} className="size-3.5" style={{ color: runColor(run.runType) }} />
        {type?.name ?? run.runType}
      </span>
      {run.status === 'tentative' ? <Badge variant="outline">{t('event.status.tentative')}</Badge> : null}
    </div>
  )
}

/** The date and times on the server's clock, then the times on the viewer's own if that differs. */
export function RunWhen({ run, fmt }: { run: RunItem; fmt: FormatOptions }) {
  const { t } = useTranslation()
  const { serverTimeZone, localTimeZone } = useViewer()
  const start = Date.parse(run.startUtc)
  const server = { ...fmt, timeZone: serverTimeZone }
  const local = { ...fmt, timeZone: localTimeZone }
  const otherDay = dateInZone(start, serverTimeZone) !== dateInZone(start, localTimeZone)
  return (
    <div className="tabular-nums">
      <p>{formatDateMedium(start, server)}</p>
      <p className="font-semibold">
        {eventTimes(run, server, t)} {t('calendar.serverTime')}
      </p>
      {sameClock(serverTimeZone, localTimeZone, start) ? null : (
        <p className="text-muted-foreground">
          {otherDay ? `${formatWeekday(start, local)} ` : ''}
          {eventTimes(run, local, t)} {t('event.localTime')}
        </p>
      )}
    </div>
  )
}

export function RunWhere({ run }: { run: RunItem }) {
  const { t } = useTranslation()
  const instance = useCatalog().instance(run.instanceId)
  if (!instance) return <p className="text-muted-foreground">{t('event.instanceUndecided')}</p>
  // Visitors aren't told.
  const entrance = 'entrance' in run ? instance.entrances.find((e) => e.id === run.entrance) : undefined
  return (
    <>
      <p className="font-semibold">{instance.name}</p>
      <p className="text-muted-foreground">
        {instance.zone} ·{' '}
        {instance.minLevel === instance.maxLevel
          ? t('game.level', { level: instance.maxLevel })
          : t('game.levels', { min: instance.minLevel, max: instance.maxLevel })}
      </p>
      {entrance ? <p>{t('event.enterFrom', { name: entrance.name })}</p> : null}
      {instance.attunement ? (
        <p className="mt-1 flex items-start gap-1.5 text-xs text-muted-foreground">
          <KeyRoundIcon className="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden />
          {instance.attunement}
        </p>
      ) : null}
    </>
  )
}

/** Where, when and how often: the part of a run everyone may see. */
export function RunSummary({ run, fmt }: { run: RunItem; fmt: FormatOptions }) {
  const { t } = useTranslation()
  return (
    <>
      <Row icon={<ClockIcon />} label={t('event.fields.when')}>
        <RunWhen run={run} fmt={fmt} />
      </Row>
      <Row icon={<MapPinnedIcon />} label={t('event.fields.instanceId')}>
        <RunWhere run={run} />
      </Row>
      {run.rrule ? (
        <Row icon={<RepeatIcon />} label={t('event.fields.recurrence')}>
          <p>{describeRRule(run.rrule, run.start.slice(0, 10), t)}</p>
        </Row>
      ) : null}
    </>
  )
}
