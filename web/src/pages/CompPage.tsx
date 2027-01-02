import { getRouteApi, Link, Navigate, useBlocker } from '@tanstack/react-router'
import { ArrowLeftIcon, SaveIcon, XIcon } from 'lucide-react'
import { useEffect, useMemo, useState, type DragEvent, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { useCatalog, useEventDetail } from '@/api/queries'
import { ROLES, type EventDetail, type Roster, type Signup } from '@/api/types'
import { COMP_GRID, CompGroups, GroupTitle, Raider } from '@/components/event/RaidComp'
import { RunWhen } from '@/components/event/RunSummary'
import { useOwnRosterWrite } from '@/components/event/useOwnRosterWrite'
import { useRosterState } from '@/components/event/useRosterState'
import { RoleIcon } from '@/components/game/Spec'
import { LoadError, Page } from '@/components/layout/PageHeader'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { compGroups, fitSlots, groupOf, mayCome, place, placeInGroup, unplace } from '@/lib/comp'
import { nightOf } from '@/lib/occurrence'
import { useViewer } from '@/lib/useViewer'
import { cn } from '@/lib/utils'

const route = getRouteApi('/events/$eventId/comp')

/** Who goes in which raid group: its raid leader plans it here, and everyone else can look at it once it is saved. */
export function CompPage() {
  const { eventId } = route.useParams()
  const { occurrence } = route.useSearch()
  const detail = useEventDetail(eventId)
  const series = detail.data
  const run = useMemo(() => (series && occurrence ? nightOf(series, occurrence) : series), [series, occurrence])
  // The run's page says what is wrong with an address, and picks the night of a repeating run.
  const back = <Navigate to="/events/$eventId" params={{ eventId }} search={{ occurrence }} replace />
  if (detail.isError) return back
  if (!series) return <Loading />
  if (!run || (run.rrule && !occurrence)) return back
  return <Night key={`${eventId}|${occurrence ?? ''}`} run={run} occurrence={occurrence ?? null} />
}

function Night({ run, occurrence }: { run: EventDetail; occurrence: string | null }) {
  const { state, isError, refetch } = useRosterState(run, occurrence)
  const isRaid = useCatalog().runType(run.runType)?.kind === 'raid'
  if (isError)
    return (
      <Page wide>
        <LoadError onRetry={() => void refetch()} />
      </Page>
    )
  if (!state) return <Loading />
  const { roster } = state
  const plans = state.manage && roster.open
  if (!isRaid || (!plans && !roster.comp))
    return <Navigate to="/events/$eventId" params={{ eventId: run.id }} search={{ occurrence: occurrence ?? undefined }} replace />
  if (plans) return <Planner run={run} occurrence={occurrence} roster={roster} />
  return (
    <Page wide>
      <Header run={run} occurrence={occurrence} />
      <CompGroups roster={roster} slots={roster.comp?.slots ?? []} myId={state.myId} />
    </Page>
  )
}

function Header({ run, occurrence, children }: { run: EventDetail; occurrence: string | null; children?: ReactNode }) {
  const { t } = useTranslation()
  const { fmt } = useViewer()
  return (
    <header className="mb-6">
      <Link
        to="/events/$eventId"
        params={{ eventId: run.id }}
        search={{ occurrence: occurrence ?? undefined }}
        className="inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground"
      >
        <ArrowLeftIcon className="size-4 rtl:rotate-180" aria-hidden />
        {t('comp.back')}
      </Link>
      <div className="mt-5 flex flex-wrap items-end justify-between gap-x-6 gap-y-4">
        <div className="min-w-0">
          <h1 className="text-3xl leading-tight font-bold break-words text-primary">{t('comp.titleOf', { title: run.title || t('event.untitled') })}</h1>
          <div className="mt-1 text-sm text-muted-foreground">
            <RunWhen run={run} fmt={fmt} />
          </div>
        </div>
        {children ? <div className="flex items-center gap-1.5">{children}</div> : null}
      </div>
      <hr className="wc-rule mt-4" />
    </header>
  )
}

const same = (a: string[], b: string[]) => a.every((id, i) => id === b[i])

function Planner({ run, occurrence, roster }: { run: EventDetail; occurrence: string | null; roster: Roster }) {
  const { t } = useTranslation()
  const { busy, run: write } = useOwnRosterWrite(run.id, occurrence)
  const [draft, setDraft] = useState<string[] | null>(null)
  /** Who is being dragged, or was clicked and goes where the next click is. */
  const [held, setHeld] = useState<string | null>(null)

  const saved = fitSlots(roster.comp?.slots ?? [], roster.size, roster.signups)
  // People can drop out while the groups are being planned.
  const slots = draft ? fitSlots(draft, roster.size, roster.signups) : saved
  const dirty = !same(slots, saved)
  const dropped = roster.comp?.dropped ?? []
  const people = roster.signups.filter(mayCome)
  const holding = people.find((s) => s.id === held)

  const blocker = useBlocker({ shouldBlockFn: () => dirty, enableBeforeUnload: () => dirty, withResolver: true })

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setHeld(null)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [])

  const change = (next: string[]) => {
    setDraft(next)
    setHeld(null)
  }
  const pick = (id: string) => setHeld(held === id ? null : id)

  const save = async () => {
    const ok = await write(() => endpoints.setComp(run.id, occurrence, slots), t(slots.some(Boolean) ? 'comp.saved' : 'comp.removed'), t('comp.saveFailed'))
    if (ok) setDraft(null)
  }

  const drag = (s: Signup) => ({
    draggable: true,
    onDragStart: (e: DragEvent) => {
      e.dataTransfer.effectAllowed = 'move'
      e.dataTransfer.setData('text/plain', s.characterName)
      setHeld(s.id)
    },
    onDragEnd: () => setHeld(null),
  })
  const drop = (onDrop: (id: string) => void) => ({
    onDragOver: (e: DragEvent) => {
      if (holding) e.preventDefault()
    },
    onDrop: (e: DragEvent) => {
      if (!holding) return
      e.preventDefault()
      e.stopPropagation()
      onDrop(holding.id)
    },
  })

  return (
    <Page wide>
      <Header run={run} occurrence={occurrence}>
        <Button size="sm" variant="ghost" disabled={busy || !slots.some(Boolean)} onClick={() => change(slots.map(() => ''))}>
          {t('comp.clear')}
        </Button>
        <Button size="sm" disabled={busy || (!dirty && !dropped.length)} onClick={() => void save()}>
          <SaveIcon aria-hidden />
          {t('common.save')}
        </Button>
      </Header>

      {dropped.length ? (
        <div role="status" className="mb-6 rounded-md border border-primary/50 bg-muted px-4 py-3 text-sm">
          <p className="font-semibold">{t('comp.dropped')}</p>
          <ul className="mt-1 flex flex-wrap gap-x-4 gap-y-1">
            {dropped.map((d) => (
              <li key={`${d.group}-${d.characterName}`}>
                <span className="font-semibold" style={{ color: `var(--class-${d.class})` }}>
                  {d.characterName}
                </span>{' '}
                <span className="text-muted-foreground">{t('comp.group', { n: d.group })}</span>
              </li>
            ))}
          </ul>
        </div>
      ) : null}

      <div className="grid items-start gap-6 lg:grid-cols-[19rem_minmax(0,1fr)]">
        <section
          aria-label={t('comp.players')}
          className="sticky top-0 z-10 max-h-[40vh] overflow-y-auto rounded-lg border border-border bg-card p-4 max-lg:shadow-lg lg:top-4 lg:max-h-[calc(100dvh-8rem)]"
          {...drop((id) => change(unplace(slots, id)))}
        >
          {people.length ? (
            <div className="grid grid-cols-1 gap-5">
              <p className="text-xs text-muted-foreground">{t('comp.hint')}</p>
              {ROLES.map((role) => {
                const list = people.filter((s) => s.role === role)
                return list.length ? (
                  <section key={role} aria-labelledby={`comp-${role}`}>
                    <h2 id={`comp-${role}`} className="mb-1.5 flex items-center gap-2 text-sm font-semibold text-muted-foreground">
                      <span className="contents" aria-hidden>
                        <RoleIcon role={role} />
                      </span>
                      {t(`roster.groups.${role}`)}
                      <span className="font-normal tabular-nums">{list.length}</span>
                    </h2>
                    <ul className="grid grid-cols-1 gap-1">
                      {list.map((s) => {
                        const group = groupOf(slots, s.id)
                        return (
                          <li key={s.id}>
                            <button
                              type="button"
                              aria-pressed={held === s.id}
                              onClick={() => pick(s.id)}
                              {...drag(s)}
                              className={cn(
                                'flex h-9 w-full cursor-grab items-center gap-2 rounded-sm bg-background px-2.5 text-start text-sm',
                                held === s.id ? 'ring-2 ring-primary' : 'hover:bg-accent',
                                group && 'opacity-50',
                              )}
                            >
                              <Raider signup={s} showRole={false} />
                              {group ? <span className="shrink-0 text-xs text-muted-foreground">{t('comp.group', { n: group })}</span> : null}
                            </button>
                          </li>
                        )
                      })}
                    </ul>
                  </section>
                ) : null
              })}
            </div>
          ) : (
            <p className="text-sm text-muted-foreground">{t('comp.nobody')}</p>
          )}
        </section>

        <div className={COMP_GRID}>
          {compGroups(slots).map((g, i) => (
            <section
              key={g.start}
              aria-label={t('comp.group', { n: i + 1 })}
              className="rounded-lg border border-border bg-card p-3"
              {...drop((id) => change(placeInGroup(slots, id, g.start)))}
            >
              <GroupTitle n={i + 1} slots={g.slots} />
              <ol className="grid grid-cols-1 gap-1">
                {g.slots.map((id, k) => {
                  const at = g.start + k
                  const s = people.find((x) => x.id === id)
                  const target = drop((who) => change(place(slots, who, at)))
                  if (!s)
                    return (
                      <li key={at}>
                        <button
                          type="button"
                          disabled={!holding}
                          onClick={() => holding && change(place(slots, holding.id, at))}
                          {...target}
                          className={cn(
                            'flex h-9 w-full items-center rounded-sm border border-dashed px-2.5 text-start text-sm text-muted-foreground',
                            holding ? 'border-primary/70 hover:bg-accent' : 'border-border',
                          )}
                        >
                          {t('comp.free')}
                        </button>
                      </li>
                    )
                  return (
                    <li key={at} className={cn('flex h-9 items-center rounded-sm bg-background', held === id && 'ring-2 ring-primary')} {...target}>
                      <button
                        type="button"
                        aria-pressed={held === id}
                        onClick={() => (holding && held !== id ? change(place(slots, holding.id, at)) : pick(id))}
                        {...drag(s)}
                        className="flex h-full min-w-0 flex-1 cursor-grab items-center rounded-sm px-2.5 text-start text-sm hover:bg-accent"
                      >
                        <Raider signup={s} />
                      </button>
                      <Button
                        size="icon-xs"
                        variant="ghost"
                        className="me-1 text-muted-foreground"
                        aria-label={t('comp.takeOut', { name: s.characterName })}
                        onClick={() => change(unplace(slots, id))}
                      >
                        <XIcon aria-hidden />
                      </Button>
                    </li>
                  )
                })}
              </ol>
            </section>
          ))}
        </div>
      </div>
      <ConfirmDialog
        open={blocker.status === 'blocked'}
        onOpenChange={(open) => {
          if (!open) blocker.reset?.()
        }}
        title={t('comp.leaveTitle')}
        description={t('comp.leaveBody')}
        confirmLabel={t('comp.leave')}
        cancelLabel={t('comp.stay')}
        destructive
        onConfirm={() => blocker.proceed?.()}
      />
    </Page>
  )
}

function Loading() {
  return (
    <Page wide>
      <Skeleton className="h-10 w-64" />
      <Skeleton className="mt-8 h-96 w-full" />
    </Page>
  )
}
