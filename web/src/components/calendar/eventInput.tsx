import type { EventInput } from '@fullcalendar/react'
import type { TFunction } from 'i18next'
import { BanIcon, CheckIcon, CircleHelpIcon, HourglassIcon, RepeatIcon, XIcon, type LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import type { GameCatalog } from '@/api/queries'
import { isCancelled, isMemberRun, type RunItem, type RunKind, type SignupStatus } from '@/api/types'
import { eventAriaLabel } from '@/lib/eventText'
import { RunIcon, runColor } from '@/lib/game'
import type { FormatOptions } from '@/lib/time'
import { addDays, formatPlainDate } from '@/lib/time'
import { dayRange, type SpecialDay } from '@/lib/days'
import { cn } from '@/lib/utils'
import { ChipPresence } from './ChipPresence'
import { DayIcon } from './DayIcon'

export type ChipProps = {
  run: RunItem
  label: string
  /** Raids and dungeons have different icons, so color is never the only signal. */
  kind?: RunKind
  rank: number
}

/**
 * Where a day has room for only a few entries, runs come first, then the
 * guild's own days, then in-game events.
 */
export const EVENT_ORDER = 'rank,start,-duration,title'
const RANK = { run: 0, guild: 1, world: 2 }

export type DayProps = { day: SpecialDay; label: string; rank: number }

/**
 * Whether a run is over: when its raid leader closed it, or a day after its
 * scheduled end. Visitors aren't told, so for them it is the scheduled end.
 */
function isOver(run: RunItem, now: number) {
  const end = Date.parse(run.endUtc)
  if (!isMemberRun(run)) return end < now
  return Date.parse(run.startUtc) <= now && (run.signups?.closed ?? end + 86_400_000 <= now)
}

/** FullCalendar event IDs must be unique per occurrence. */
function fcId(run: Pick<RunItem, 'id' | 'occurrence'>) {
  return run.occurrence ? `${run.id}|${run.occurrence}` : run.id
}

const attending = (s: SignupStatus | undefined) => s === 'going' || s === 'late' || s === 'tentative'

export function toEventInput(
  run: RunItem,
  ctx: { catalog: GameCatalog; glowing: ReadonlySet<string>; fmt: FormatOptions; t: TFunction; now: number },
): EventInput {
  const type = ctx.catalog.runType(run.runType)
  const canMove = isMemberRun(run) && run.permissions.edit && !isCancelled(run)
  return {
    id: fcId(run),
    title: run.title,
    start: run.startUtc,
    end: run.endUtc,
    display: 'block',
    color: runColor(run.runType),
    contrastColor: 'var(--foreground)',
    startEditable: canMove,
    durationEditable: canMove,
    className: cn(
      'wc-run',
      run.status === 'tentative' && 'wc-tentative',
      isMemberRun(run) && attending(run.signups?.mine) && 'wc-mine',
      (isCancelled(run) || isOver(run, ctx.now)) && 'wc-past',
      ctx.glowing.has(run.id) && 'wc-glow',
    ),
    extendedProps: { run, label: eventAriaLabel(run, ctx.fmt, ctx.t, type?.name), kind: type?.kind, rank: RANK.run } satisfies ChipProps,
  }
}

/**
 * A bar across whole days. The agenda lists days one by one, so there it
 * appears once, on `onceFrom` or its first day after that, and says when it ends.
 */
export function toDayInput(day: SpecialDay, t: TFunction, onceFrom?: string): EventInput {
  const start = onceFrom && day.start < onceFrom ? onceFrom : day.start
  const until = onceFrom && day.end > start ? t('days.until', { date: formatPlainDate(day.end, { month: 'short', day: 'numeric' }) }) : ''
  return {
    id: `day|${day.key}`,
    title: until ? `${day.title} · ${until}` : day.title,
    start,
    end: addDays(onceFrom ? start : day.end, 1),
    allDay: true,
    editable: false,
    display: 'block',
    color: day.kind === 'world' ? 'var(--day-world)' : 'var(--primary)',
    className: `wc-day wc-day-${day.kind}`,
    extendedProps: { day, label: `${t(`days.kind.${day.kind}`)}: ${day.title}, ${dayRange(day)}`, rank: RANK[day.kind] } satisfies DayProps,
  }
}

const MINE_ICONS: Record<SignupStatus, LucideIcon> = {
  going: CheckIcon,
  late: CheckIcon,
  tentative: CircleHelpIcon,
  bench: HourglassIcon,
  absent: XIcon,
}

/** Custom content: same structure as FullCalendar's default, plus game icons, the roster and a full SR label. */
export function renderEventContent(info: {
  event: { title: string; extendedProps: Record<string, unknown> }
  timeText: string
  timeClass: string
  titleClass: string
}): ReactNode {
  const { day, label: dayLabel } = info.event.extendedProps as Partial<DayProps>
  if (day) {
    return (
      <>
        <span className="sr-only">{dayLabel}</span>
        <div aria-hidden className={cn(info.titleClass, 'flex min-w-0 flex-1 items-center gap-1 font-semibold')}>
          <DayIcon kind={day.kind} className="wc-day-icon size-3 shrink-0" />
          <span className="truncate">{info.event.title}</span>
        </div>
      </>
    )
  }
  const { run, label, kind } = info.event.extendedProps as Partial<ChipProps>
  const cancelled = !!run && isCancelled(run)
  const signups = run && !cancelled && isMemberRun(run) ? run.signups : undefined
  const MineIcon = signups?.mine ? MINE_ICONS[signups.mine] : null
  return (
    <>
      {label ? <span className="sr-only">{label}</span> : null}
      {info.timeText ? (
        <div aria-hidden className={cn(info.timeClass, 'tabular-nums')}>
          {info.timeText}
        </div>
      ) : null}
      <div aria-hidden className={cn(info.titleClass, 'inline-flex min-w-0 flex-1 items-center gap-1 font-semibold')}>
        {run ? <RunIcon kind={kind} className="wc-run-icon size-3.5 shrink-0" /> : null}
        <span className={cn('truncate', cancelled && 'line-through')}>{info.event.title || ' '}</span>
        {cancelled ? <BanIcon className="size-3 shrink-0" /> : null}
        {run?.status === 'tentative' ? <CircleHelpIcon className="size-3 shrink-0 opacity-80" /> : null}
        {run && (run.rrule || run.occurrence) ? <RepeatIcon className="size-3 shrink-0 opacity-60" /> : null}
        {signups ? (
          <span className="ms-auto inline-flex shrink-0 items-center gap-0.5 ps-1 pe-0.5 text-[0.6875rem] font-medium tabular-nums opacity-90">
            {MineIcon ? <MineIcon className="wc-run-icon size-3.5" strokeWidth={3} /> : null}
            {signups.filled}/{signups.size}
          </span>
        ) : null}
      </div>
      {run ? <ChipPresence eventId={run.id} /> : null}
    </>
  )
}
