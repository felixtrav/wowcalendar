import { getRouteApi, Link } from '@tanstack/react-router'
import { ArrowLeftIcon, ChevronDownIcon, LayoutGridIcon, UsersIcon } from 'lucide-react'
import { useEffect, useId, useMemo, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { isApiError } from '@/api/client'
import { useCatalog, useEventDetail, useInfo, useMe, useMeData } from '@/api/queries'
import { isCancelled, type CalEvent, type EventDetail, type RunItem } from '@/api/types'
import { Attachments } from '@/components/event/Attachments'
import { BossProgress } from '@/components/event/BossProgress'
import { CancelledNote } from '@/components/event/CancelledNote'
import { CommentsTab } from '@/components/event/CommentsTab'
import { EventForm } from '@/components/event/EventForm'
import { SheetLink } from '@/components/event/EventView'
import { HistoryTab } from '@/components/event/HistoryTab'
import { OwnerField } from '@/components/event/OwnerField'
import { PlannedBosses, usePlannedRaid } from '@/components/event/PlannedBosses'
import { PresenceAvatars } from '@/components/event/PresenceAvatars'
import { CompGroups } from '@/components/event/RaidComp'
import { describeRRule } from '@/components/event/recurrenceText'
import { MySignup, RosterGroups, Strength } from '@/components/event/RosterTab'
import { RunActions } from '@/components/event/RunActions'
import { RunClosing } from '@/components/event/RunClosing'
import { RunBadges, RunWhen, RunWhere } from '@/components/event/RunSummary'
import { useScopePrompt } from '@/components/event/ScopeDialog'
import { StartRun } from '@/components/event/StartRun'
import { TagChips } from '@/components/event/TagChips'
import { usePresence } from '@/components/event/usePresence'
import { useNextNight, useRosterState, type RosterState } from '@/components/event/useRosterState'
import { useVisitorRun } from '@/components/event/useVisitorRun'
import { LazyMarkdown } from '@/components/LazyMarkdown'
import { LoadError, Page } from '@/components/layout/PageHeader'
import { SignInCard } from '@/components/layout/SignIn'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Linkified } from '@/lib/linkify'
import { nightOf } from '@/lib/occurrence'
import { useStore } from '@/lib/store'
import { dateInZone, type FormatOptions } from '@/lib/time'
import { useViewer } from '@/lib/useViewer'
import { cn } from '@/lib/utils'
import { deletedEventsStore } from '@/realtime/stores'

const route = getRouteApi('/events/$eventId')

/** A run as a page of its own: everything the calendar's side panel has, side by side. */
export function RunPage() {
  const { eventId } = route.useParams()
  const { occurrence } = route.useSearch()
  const { data: me } = useMe()
  const { fmt } = useViewer()
  const View = me ? MemberRun : VisitorRun
  return (
    <Page wide>
      <View key={`${eventId}|${occurrence ?? ''}`} id={eventId} occurrence={occurrence ?? null} fmt={fmt} />
    </Page>
  )
}

type ViewProps = { id: string; occurrence: string | null; fmt: FormatOptions }

function VisitorRun({ id, occurrence, fmt }: ViewProps) {
  const { t } = useTranslation()
  const { run, missing, isError, refetch } = useVisitorRun(id, occurrence)
  if (missing) return <Notice title={t('event.notFoundTitle')} body={t('event.notFoundBody')} />
  if (isError) return <LoadError onRetry={() => void refetch()} />
  if (!run) return <Loading />
  return (
    <>
      <Header run={run} occurrence={occurrence} fmt={fmt} />
      {isCancelled(run) ? <CancelledNote className="mb-8" /> : null}
      <Facts>
        <RunFacts run={run} fmt={fmt} />
        <Repeats run={run} />
      </Facts>
      <div className="mt-8 max-w-md">
        <SignInCard icon={<UsersIcon aria-hidden />} title={t('auth.rosterTitle')} body={t('auth.rosterBody')} />
      </div>
    </>
  )
}

function MemberRun({ id, occurrence, fmt }: ViewProps) {
  const { t } = useTranslation()
  const detail = useEventDetail(id)
  const deleted = useStore(deletedEventsStore).has(id)
  const series = detail.data
  // A series is shown by its next night: every night has a roster of its own.
  const needsNight = !!series?.rrule && !occurrence
  const next = useNextNight(id, needsNight)
  const night = occurrence ?? next.data?.occurrence ?? null
  const run = useMemo(() => (series && night ? nightOf(series, night) : series), [series, night])

  if (deleted) return <Notice title={series?.title ?? t('event.deletedTitle')} body={t('event.deletedRemotely')} />
  if (detail.isError) {
    if (isApiError(detail.error) && [403, 404].includes(detail.error.status)) return <Notice title={t('event.notFoundTitle')} body={t('event.notFoundBody')} />
    return <LoadError onRetry={() => void detail.refetch()} />
  }
  if (next.isError) return <LoadError onRetry={() => void next.refetch()} />
  if (!series || (needsNight && next.isPending)) return <Loading />
  if (!run) return <NightGone series={series} />
  return <Run series={series} run={run} occurrence={night} fmt={fmt} />
}

function Run({ series, run, occurrence, fmt }: { series: EventDetail; run: EventDetail; occurrence: string | null; fmt: FormatOptions }) {
  const { t } = useTranslation()
  const me = useMeData()
  const navigate = route.useNavigate()
  const scopePrompt = useScopePrompt()
  const [editing, setEditing] = useState(false)
  const [dirty, setDirty] = useState(false)
  usePresence(run.id, dirty)
  const { state, isError, error, refetch } = useRosterState(run, occurrence)
  const raid = usePlannedRaid(run)
  const isRaid = useCatalog().runType(run.runType)?.kind === 'raid'
  const undated = !!run.rrule && !occurrence

  if (!undated && occurrence && isApiError(error) && error.status === 422) return <NightGone series={series} />

  const saved = (updated?: CalEvent) => {
    setDirty(false)
    setEditing(false)
    // Changing the series can move or split off its nights, so this address may no longer be one.
    if (updated && (updated.id !== series.id || updated.startUtc !== series.startUtc || updated.rrule !== series.rrule))
      void navigate({ params: { eventId: updated.id }, search: {}, replace: true })
  }

  return (
    <>
      <Header run={run} occurrence={occurrence} fmt={fmt}>
        <PresenceAvatars eventId={run.id} className="me-2" />
        {editing ? null : (
          <RunActions
            event={run}
            occurrence={occurrence}
            scopePrompt={scopePrompt.ask}
            start={
              <>
                <StartRun event={run} occurrence={occurrence} />
                {isRaid && run.permissions.edit && state?.roster.open ? <CompLink id={run.id} occurrence={occurrence} /> : null}
              </>
            }
            onEdit={() => setEditing(true)}
            onDeleted={() => void navigate({ to: '/', search: {} })}
          />
        )}
      </Header>
      {scopePrompt.element}
      {state?.roster.cancellation ? <CancelledNote reason={state.roster.cancellation.reason} className="mb-8" /> : null}
      {editing ? (
        <div className="wc-frame max-w-2xl rounded-lg bg-card px-5 pt-5">
          <EventForm mode={{ kind: 'edit', event: run, occurrence }} fmt={fmt} scopePrompt={scopePrompt.ask} onDirtyChange={setDirty} onDone={saved} />
        </div>
      ) : (
        <>
          <Facts>
            <RunFacts run={run} fmt={fmt} />
            <MemberFacts run={run} canChangeOwner={me.permissions.admin} />
          </Facts>
          {/* On narrow screens both columns dissolve into one, in the order that matters there. */}
          <div className="mt-8 grid items-start gap-6 lg:grid-cols-[minmax(0,1fr)_22rem]">
            <div className="grid gap-6 max-lg:contents">
              {run.description ? (
                <Card title={t('event.fields.description')} className="max-lg:order-1">
                  <LazyMarkdown source={run.description} className="text-sm" />
                </Card>
              ) : null}
              {state && !undated ? (
                <RosterCards state={state} />
              ) : (
                <Card title={t('event.tabs.roster')} className="max-lg:order-3">
                  {undated ? (
                    <p className="text-sm text-muted-foreground">{t('roster.pickNight')}</p>
                  ) : isError ? (
                    <LoadError onRetry={() => void refetch()} />
                  ) : (
                    <Skeleton className="h-40 w-full" />
                  )}
                </Card>
              )}
              <Card title={t('event.tabs.comments')} className="max-lg:order-6">
                <CommentsTab event={run} fmt={fmt} inPage />
              </Card>
            </div>
            <div className="grid gap-6 max-lg:contents">
              {state && !state.roster.cancellation && (state.unlocked || state.mine) ? (
                <Card className="max-lg:order-2">
                  <MySignup state={state} />
                </Card>
              ) : null}
              {raid ? (
                <Card title={t('event.fields.plannedBosses')} className="max-lg:order-2">
                  <PlannedBosses instance={raid} planned={run.plannedBosses} />
                </Card>
              ) : null}
              {state?.raid && state.started && (state.manage || state.roster.defeated.length) ? (
                <Card className="max-lg:order-4">
                  <BossProgress eventId={run.id} occurrence={occurrence} roster={state.roster} instance={state.raid} manage={state.manage} />
                </Card>
              ) : null}
              {run.permissions.attach || run.attachments.length ? (
                <Card className="max-lg:order-5">
                  <Attachments event={run} roomy />
                </Card>
              ) : null}
              <Card title={t('event.tabs.history')} className="max-lg:order-7">
                <HistoryTab eventId={run.id} fmt={fmt} limit={5} />
              </Card>
            </div>
          </div>
        </>
      )}
    </>
  )
}

/** The roster, and below it the raid groups once they are planned. Both then start out folded. */
function RosterCards({ state }: { state: RosterState }) {
  const { t } = useTranslation()
  const { roster } = state
  const comp = roster.comp
  // As the page opened: a comp saved meanwhile doesn't fold the roster under someone's nose.
  const [planned] = useState(!!comp)
  const content = (
    <div className="grid gap-6">
      <Strength roster={roster} />
      <RunClosing state={state} />
      <RosterGroups state={state} className="grid-cols-[repeat(auto-fill,minmax(min(100%,17rem),1fr))]" />
    </div>
  )
  if (!comp)
    return (
      <Card title={t('event.tabs.roster')} className="max-lg:order-3">
        {content}
      </Card>
    )
  return (
    <>
      <FoldingCard title={t('event.tabs.roster')} count={`${roster.filled}/${roster.size}`} initiallyOpen={!planned} className="max-lg:order-3">
        {content}
      </FoldingCard>
      <FoldingCard title={t('comp.title')} count={`${comp.slots.filter(Boolean).length}/${comp.slots.length}`} className="max-lg:order-3">
        <CompGroups roster={roster} slots={comp.slots} myId={state.myId} />
      </FoldingCard>
    </>
  )
}

function CompLink({ id, occurrence }: { id: string; occurrence: string | null }) {
  const { t } = useTranslation()
  return (
    <Button asChild size="sm" variant="outline">
      <Link to="/events/$eventId/comp" params={{ eventId: id }} search={{ occurrence: occurrence ?? undefined }}>
        <LayoutGridIcon aria-hidden />
        {t('comp.title')}
      </Link>
    </Button>
  )
}

function Header({ run, occurrence, fmt, children }: { run: RunItem; occurrence: string | null; fmt: FormatOptions; children?: ReactNode }) {
  const { t } = useTranslation()
  const title = run.title || t('event.untitled')
  const name = useInfo().instance.calendarName || t('app.name')
  useEffect(() => {
    document.title = `${title} · ${name}`
    return () => {
      document.title = name
    }
  }, [title, name])
  return (
    <header className="mb-8">
      <BackLink search={{ date: dateInZone(Date.parse(run.startUtc), fmt.timeZone), event: run.id, occurrence: occurrence ?? undefined }} />
      <div className="mt-5 flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
        <div className="min-w-0">
          <RunBadges run={run} />
          <h1 className="mt-3 text-3xl leading-tight font-bold break-words text-primary">{title}</h1>
        </div>
        {children ? <div className="flex flex-wrap items-center gap-1.5">{children}</div> : null}
      </div>
      <hr className="wc-rule mt-4" />
    </header>
  )
}

function BackLink({ search = {} }: { search?: { date?: string; event?: string; occurrence?: string } }) {
  const { t } = useTranslation()
  return (
    <Link to="/" search={search} className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
      <ArrowLeftIcon className="size-4 rtl:rotate-180" aria-hidden />
      {t('event.backToCalendar')}
    </Link>
  )
}

/** When, where, who and the loot system share the first row on wide screens. */
function Facts({ children }: { children: ReactNode }) {
  return <dl className="grid gap-x-8 gap-y-6 text-sm sm:grid-cols-2 lg:grid-cols-4">{children}</dl>
}

function Fact({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="min-w-0">
      <dt className="mb-1 text-xs text-muted-foreground">{label}</dt>
      <dd>{children}</dd>
    </div>
  )
}

function RunFacts({ run, fmt }: { run: RunItem; fmt: FormatOptions }) {
  const { t } = useTranslation()
  return (
    <>
      <Fact label={t('event.fields.when')}>
        <RunWhen run={run} fmt={fmt} />
      </Fact>
      <Fact label={t('event.fields.instanceId')}>
        <RunWhere run={run} />
      </Fact>
    </>
  )
}

function Repeats({ run }: { run: RunItem }) {
  const { t } = useTranslation()
  return run.rrule ? <Fact label={t('event.fields.recurrence')}>{describeRRule(run.rrule, run.start.slice(0, 10), t)}</Fact> : null
}

function MemberFacts({ run, canChangeOwner }: { run: CalEvent; canChangeOwner: boolean }) {
  const { t } = useTranslation()
  const loot = useCatalog().lootSystems.find((l) => l.id === run.lootSystem)
  return (
    <>
      <Fact label={t('event.fields.owner')}>
        <OwnerField event={run} canChange={canChangeOwner} />
      </Fact>
      {loot || run.softReserveUrl ? (
        <Fact label={t('event.fields.lootSystem')}>
          {loot ? (
            <>
              <p className="font-semibold">{loot.name}</p>
              <p className="text-muted-foreground">{loot.hint}</p>
            </>
          ) : null}
          {run.softReserveUrl ? (
            <div className="mt-1">
              <SheetLink url={run.softReserveUrl} />
            </div>
          ) : null}
        </Fact>
      ) : null}
      <Repeats run={run} />
      {run.location ? (
        <Fact label={t('event.fields.location')}>
          <p className="break-words whitespace-pre-wrap">
            <Linkified text={run.location} />
          </p>
        </Fact>
      ) : null}
      {run.guildRun ? <Fact label={t('event.fields.guildRun')}>{t('event.guildRunNote')}</Fact> : null}
      {run.overridden ? <Fact label={t('scope.this')}>{t('event.occurrenceModified')}</Fact> : null}
      {run.tags.length ? (
        <Fact label={t('event.fields.tags')}>
          <TagChips ids={run.tags} />
        </Fact>
      ) : null}
    </>
  )
}

function Card({ title, className, children }: { title?: string; className?: string; children: ReactNode }) {
  return (
    <section aria-label={title} className={cn('min-w-0 rounded-lg border border-border bg-card p-5 sm:p-6', className)}>
      {title ? (
        <>
          <h2 className="wc-card-title text-lg">{title}</h2>
          <hr className="wc-rule wc-rule-soft mt-2 mb-4" />
        </>
      ) : null}
      {children}
    </section>
  )
}

/** A card that shows only its title, and how full it is, until someone opens it. */
function FoldingCard({
  title,
  count,
  initiallyOpen = false,
  className,
  children,
}: {
  title: string
  count: string
  initiallyOpen?: boolean
  className?: string
  children: ReactNode
}) {
  const id = useId()
  const [open, setOpen] = useState(initiallyOpen)
  return (
    <section aria-label={title} className={cn('min-w-0 rounded-lg border border-border bg-card', className)}>
      <h2 className="wc-card-title text-lg">
        <button
          type="button"
          aria-expanded={open}
          aria-controls={id}
          onClick={() => setOpen(!open)}
          className="flex w-full items-center gap-3 rounded-lg p-5 text-start sm:px-6"
        >
          <span className="flex-1">{title}</span>
          <span className="text-sm font-normal text-muted-foreground tabular-nums">{count}</span>
          <ChevronDownIcon className={cn('size-5 shrink-0 text-muted-foreground transition-transform', open && 'rotate-180')} aria-hidden />
        </button>
      </h2>
      <div id={id} hidden={!open} className="px-5 pb-5 sm:px-6 sm:pb-6">
        {open ? (
          <>
            <hr className="wc-rule wc-rule-soft -mt-3 mb-4" />
            {children}
          </>
        ) : null}
      </div>
    </section>
  )
}

function Notice({ title, body, children }: { title: string; body: string; children?: ReactNode }) {
  return (
    <div role="status" className="grid justify-items-start gap-3">
      <BackLink />
      <h1 className="mt-4 text-2xl font-bold text-primary">{title}</h1>
      <p className="text-muted-foreground">{body}</p>
      {children}
    </div>
  )
}

/** The address names a night the series no longer has, for example because it was moved. */
function NightGone({ series }: { series: EventDetail }) {
  const { t } = useTranslation()
  return (
    <Notice title={series.title} body={t('event.nightGone')}>
      {series.rrule ? (
        <Button asChild variant="outline">
          <Link to="/events/$eventId" params={{ eventId: series.id }} search={{}}>
            {t('event.showNextNight')}
          </Link>
        </Button>
      ) : null}
    </Notice>
  )
}

function Loading() {
  return (
    <div className="grid gap-5" aria-busy="true">
      <Skeleton className="h-5 w-40" />
      <Skeleton className="h-10 w-2/3" />
      <Skeleton className="h-24 w-full" />
      <Skeleton className="h-64 w-full" />
    </div>
  )
}
