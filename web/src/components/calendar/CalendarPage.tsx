import {
  type CalendarRef,
  type DateSelectInfo,
  type DatesSetInfo,
  type EventClickInfo,
  type EventDropInfo,
  type EventResizeDoneInfo,
  useCalendarController,
} from '@fullcalendar/react'
import dayGridPlugin from '@fullcalendar/react/daygrid'
import interactionPlugin from '@fullcalendar/react/interaction'
import listPlugin from '@fullcalendar/react/list'
import timeGridPlugin from '@fullcalendar/react/timegrid'
import { useQueryClient } from '@tanstack/react-query'
import { getRouteApi } from '@tanstack/react-router'
import { XIcon } from 'lucide-react'
import { lazy, Suspense, useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useSwipe } from '@/lib/useSwipe'
import { useTranslation } from 'react-i18next'
import { isApiError } from '@/api/client'
import { patchEventInCache, restoreSnapshot, snapshotEvent, storeEvent } from '@/api/eventCache'
import { endpoints, type RangeParams } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog, useGuildDays, useInfo, useRuns, type GameCatalog } from '@/api/queries'
import { isMemberRun, type CalendarView, type CalEvent, type EditScope, type EventWrite, type Me, type RunTypeId } from '@/api/types'
import type { PanelMode } from '@/components/event/EventPanel'
import { useScopePrompt } from '@/components/event/ScopeDialog'
import { Button } from '@/components/ui/button'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'
import { eventWhen } from '@/lib/eventText'
import { specialDays, type DayKind, type SpecialDay } from '@/lib/days'
import { useHotkeys } from '@/lib/hotkeys'
import { readLocal, STORAGE_KEYS, writeLocal } from '@/lib/storage'
import { useStore } from '@/lib/store'
import { dateInZone, fromWall, parseWallIso, toUtcString, toWall, wallToIso } from '@/lib/time'
import { useIsMobile } from '@/lib/useMediaQuery'
import { useNow } from '@/lib/useNow'
import { useViewer } from '@/lib/useViewer'
import { clearOwnWrite, glowStore, markOwnWrite } from '@/realtime/stores'
import { CalendarSkeleton } from './CalendarSkeleton'
import { CalendarToolbar, type Filters } from './CalendarToolbar'
import { EventCalendarViews } from './event-calendar-views'
import { DayToggles } from './DayToggles'
import { EVENT_ORDER, renderEventContent, toDayInput, toEventInput, type ChipProps, type DayProps } from './eventInput'
import type { QuickRun, Slot } from './QuickCreatePopover'
import { TimeZoneToggle } from './TimeZoneToggle'
import { TypeLegend } from './TypeLegend'

const route = getRouteApi('/')

// The side panels load on first open; the members' one brings forms, Zod, comments and more.
const PublicRunPanel = lazy(() => import('@/components/event/PublicRunPanel').then((m) => ({ default: m.PublicRunPanel })))
const QuickCreatePopover = lazy(() => import('./QuickCreatePopover').then((m) => ({ default: m.QuickCreatePopover })))
const DayDialog = lazy(() => import('./DayDialog').then((m) => ({ default: m.DayDialog })))
const EventPanel = lazy(() => import('@/components/event/EventPanel').then((m) => ({ default: m.EventPanel })))

const FC_VIEW: Record<CalendarView, string> = {
  month: 'dayGridMonth',
  week: 'timeGridWeek',
  day: 'timeGridDay',
  agenda: 'agenda',
}
const fromFcView = (type: string): CalendarView => (Object.entries(FC_VIEW).find(([, v]) => v === type)?.[0] as CalendarView | undefined) ?? 'month'

const plugins = [dayGridPlugin, timeGridPlugin, listPlugin, interactionPlugin]

/** When runs start unless someone picks a time: 7 PM server time. */
const DEFAULT_START_HOUR = 19
const MINUTE = 60_000

export function CalendarPage() {
  const { t } = useTranslation()
  const search = route.useSearch()
  const navigate = route.useNavigate()
  const { me, preferences: prefs, fmt, serverTimeZone } = useViewer()
  const canCreate = !!me?.permissions.createEvent
  const catalog = useCatalog()
  const { defaultLootSystem } = useInfo().instance
  const now = useNow()
  const qc = useQueryClient()
  const isMobile = useIsMobile()
  const tz = fmt.timeZone
  const view: CalendarView = search.view ?? (isMobile ? 'agenda' : prefs.defaultView)

  const calRef = useRef<CalendarRef>(null)
  const swipeRef = useRef<HTMLDivElement>(null)
  const searchRef = useRef<HTMLInputElement>(null)
  const controller = useCalendarController()
  const scopePrompt = useScopePrompt()

  const [range, setRange] = useState<{ from: string; to: string } | null>(null)
  const [slot, setSlot] = useState<Slot | null>(null)
  const [draft, setDraft] = useState<PanelMode | null>(null)
  const [creating, setCreating] = useState(false)

  const filters: Filters = useMemo(() => ({ tags: search.tags ?? [], owners: search.owners ?? [] }), [search.tags, search.owners])
  const types = search.types ?? []
  const params: RangeParams | null = range
    ? {
        from: range.from,
        to: range.to,
        ...(filters.tags.length ? { tag: filters.tags } : {}),
        ...(types.length ? { type: types } : {}),
        ...(filters.owners.length ? { owner: filters.owners } : {}),
        ...(search.q ? { q: search.q } : {}),
      }
    : null
  const eventsQ = useRuns(params, !!me)
  const glowing = useStore(glowStore)

  const events = useMemo(
    () => (eventsQ.data?.events ?? []).map((run) => toEventInput(run, { catalog, glowing, fmt, t, now })),
    [eventsQ.data, catalog, glowing, fmt, t, now],
  )

  const guildDays = useGuildDays().data?.guildDays
  const [hiddenDays, setHiddenDays] = useState(() => readLocal<DayKind[]>(STORAGE_KEYS.hiddenDays, []))
  const [openDay, setOpenDay] = useState<SpecialDay | null>(null)
  const days = useMemo(() => {
    if (!range) return []
    const from = dateInZone(Date.parse(range.from), tz)
    const to = dateInZone(Date.parse(range.to) - 1, tz)
    return specialDays(catalog.worldEvents, guildDays ?? [], from, to)
      .filter((d) => !hiddenDays.includes(d.kind))
      .map((d) => toDayInput(d, t, view === 'agenda' ? from : undefined))
  }, [range, tz, catalog, guildDays, hiddenDays, view, t])
  const allEvents = useMemo(() => [...days, ...events], [days, events])

  const api = () => calRef.current?.getApi()
  useSwipe(swipeRef, (dir) => (dir > 0 ? api()?.next() : api()?.prev()), document.documentElement.dir === 'rtl')

  // --- URL ⇄ calendar --------------------------------------------------------

  const onDatesSet = useCallback(
    (info: DatesSetInfo) => {
      setRange({ from: toUtcString(info.view.activeStart), to: toUtcString(info.view.activeEnd) })
      const a = calRef.current?.getApi()
      // The first report can arrive before the calendar's ref is set; keep a deep-linked date until it is.
      const date = a ? dateInZone(a.getDate().getTime(), tz) : search.date
      const v = fromFcView(info.view.type)
      if (v !== search.view || date !== search.date) {
        void navigate({ search: (prev) => ({ ...prev, view: v, date }), replace: true })
      }
    },
    [navigate, search.view, search.date, tz],
  )

  // Apply URL changes (back/forward, deep links) to the calendar.
  useEffect(() => {
    const a = api()
    if (!a) return
    const wantType = FC_VIEW[view]
    const currentDate = dateInZone(a.getDate().getTime(), tz)
    if (a.view.type !== wantType) a.changeView(wantType, search.date ?? undefined)
    else if (search.date && search.date !== currentDate) a.gotoDate(search.date)
  }, [view, search.date, tz])

  const changeView = (v: CalendarView) => {
    api()?.changeView(FC_VIEW[v])
    if (me && v !== prefs.defaultView && !(isMobile && v === 'agenda')) void savePreferredView(qc, me, v)
  }

  // --- Panel -----------------------------------------------------------------

  // "Plan a run" on the dungeons and raids page links here with ?plan=<id>.
  const target = search.plan && canCreate ? catalog.instance(search.plan) : undefined
  const planned = target
    ? newRun(
        { instanceId: target.id, runType: catalog.runTypes.find((r) => r.kind === target.kind && target.sizes.includes(r.size))?.id },
        catalog,
        serverTimeZone,
        defaultLootSystem,
        search.date,
      )
    : null
  const panel: PanelMode | null = search.event ? { kind: 'view', id: search.event, occurrence: search.occurrence ?? null } : (planned ?? draft)

  const closePanel = () => {
    setDraft(null)
    if (search.event || search.plan) {
      void navigate({ search: (prev) => ({ ...prev, plan: undefined, event: undefined, occurrence: undefined, tab: undefined }) })
    }
  }

  /** Open the full form. Times are instants; the form works in server time, which repeating runs follow. */
  const openNew = (init?: Partial<{ start: number; end: number | null } & QuickRun>) => {
    void navigate({ search: (prev) => ({ ...prev, plan: undefined, event: undefined, occurrence: undefined, tab: undefined }) })
    setDraft(newRun(init, catalog, serverTimeZone, defaultLootSystem, search.date))
  }

  // --- Keyboard --------------------------------------------------------------

  useHotkeys({
    t: () => api()?.today(),
    ArrowLeft: () => api()?.prev(),
    ArrowRight: () => api()?.next(),
    m: () => changeView('month'),
    w: () => changeView('week'),
    d: () => changeView('day'),
    a: () => changeView('agenda'),
    n: () => canCreate && openNew(),
    '/': () => searchRef.current?.focus(),
    Escape: () => {
      if (slot) setSlot(null)
      else if (panel) closePanel()
    },
  })

  // --- Interactions ----------------------------------------------------------

  const onEventClick = (info: EventClickInfo) => {
    info.jsEvent.preventDefault()
    const { run, day } = info.event.extendedProps as Partial<ChipProps & DayProps>
    if (day) setOpenDay(day)
    if (!run) return
    setDraft(null)
    void navigate({ search: (prev) => ({ ...prev, event: run.id, occurrence: run.occurrence ?? undefined, tab: undefined }) })
  }

  const onSelect = (info: DateSelectInfo) => {
    if (!canCreate) return
    const js = info.jsEvent
    const at = { x: js?.clientX ?? window.innerWidth / 2, y: js?.clientY ?? window.innerHeight / 3 }
    // A day in month view names a date, not a time. A single half-hour cell names only a start.
    if (info.allDay) setSlot({ ...at, start: defaultStart(serverTimeZone, info.startStr.slice(0, 10)), end: null })
    else {
      const start = info.start.getTime()
      const end = info.end.getTime()
      setSlot({ ...at, start, end: end - start > 30 * MINUTE ? end : null })
    }
  }

  const closeSlot = () => {
    setSlot(null)
    api()?.unselect()
  }

  const slotEnd = (s: Slot, run: QuickRun) => s.end ?? s.start + (catalog.runType(run.runType)?.durationMinutes ?? 60) * MINUTE

  const quickCreate = async (run: QuickRun) => {
    if (!slot) return
    setCreating(true)
    try {
      const created = await endpoints.createEvent({
        ...run,
        title: '',
        start: wallToIso(toWall(slot.start, serverTimeZone)),
        end: wallToIso(toWall(slotEnd(slot, run), serverTimeZone)),
        timeZone: serverTimeZone,
      })
      markOwnWrite(created.id, created.version)
      storeEvent(qc, created)
      closeSlot()
      toast({
        title: t('calendar.created', { title: created.title }),
        action: {
          label: t('common.open'),
          onClick: () => void navigate({ search: (prev) => ({ ...prev, event: created.id, occurrence: undefined }) }),
        },
      })
    } catch (err) {
      toast.error(t('calendar.createFailed'), errorMessage(err, t))
    } finally {
      setCreating(false)
    }
  }

  const onTimesChanged = async (info: EventDropInfo | EventResizeDoneInfo) => {
    const { run: ev } = info.event.extendedProps as Partial<ChipProps>
    if (!ev || !isMemberRun(ev) || !ev.permissions.edit || !info.event.start || info.event.allDay) {
      info.revert()
      return
    }
    const start = toUtcString(info.event.start)
    const end = toUtcString(info.event.end ?? new Date(info.event.start.getTime() + 60 * MINUTE))
    const body: Partial<EventWrite> = { start, end }
    const recurring = !!(ev.rrule || ev.occurrence)

    let scope: EditScope | undefined
    if (recurring) {
      const chosen = await scopePrompt.ask('edit')
      if (!chosen) {
        info.revert()
        return
      }
      scope = chosen
    }

    const snap = snapshotEvent(qc, ev.id)
    patchEventInCache(qc, ev.id, recurring ? ev.occurrence : null, { startUtc: start, endUtc: end })
    markOwnWrite(ev.id)
    try {
      const updated = await endpoints.updateEvent(ev.id, ev.version, body, scope ? { scope, occurrence: ev.occurrence } : undefined)
      markOwnWrite(updated.id, updated.version)
      storeEvent(qc, updated)
      if (recurring) void qc.invalidateQueries({ queryKey: keys.eventsAll })
    } catch (err) {
      restoreSnapshot(qc, snap)
      info.revert()
      if (isApiError(err) && err.status === 409) {
        if (err.problem.current) storeEvent(qc, err.problem.current)
        else void qc.invalidateQueries({ queryKey: keys.eventsAll })
        toast.error(t('calendar.moveConflictTitle'), t('calendar.moveConflictBody'))
      } else {
        toast.error(t('calendar.moveFailed'), errorMessage(err, t))
      }
    } finally {
      clearOwnWrite(ev.id)
    }
  }

  const initialDate = search.date
  const showSkeleton = eventsQ.isPending && !eventsQ.data

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="@container shrink-0">
        <CalendarToolbar
          ref={searchRef}
          title={controller.view?.title ?? ''}
          view={view}
          onView={changeView}
          onToday={() => api()?.today()}
          onPrev={() => api()?.prev()}
          onNext={() => api()?.next()}
          date={search.date}
          timeZone={tz}
          weekStart={prefs.weekStart}
          onPickDate={(d) => api()?.gotoDate(d)}
          query={search.q ?? ''}
          onQuery={(q) => void navigate({ search: (prev) => ({ ...prev, q: q || undefined }), replace: true })}
          filters={filters}
          onFilters={(f) =>
            void navigate({
              search: (prev) => ({
                ...prev,
                tags: f.tags.length ? f.tags : undefined,
                owners: f.owners.length ? f.owners : undefined,
              }),
              replace: true,
            })
          }
          member={!!me}
          canCreate={canCreate}
          onNew={() => openNew()}
        />

        <TypeLegend
          selected={types}
          onChange={(next) => void navigate({ search: (prev) => ({ ...prev, types: next.length ? next : undefined }), replace: true })}
        >
          <DayToggles
            hidden={hiddenDays}
            onChange={(next) => {
              setHiddenDays(next)
              writeLocal(STORAGE_KEYS.hiddenDays, next)
            }}
          />
          <TimeZoneToggle className="max-sm:hidden @min-[72rem]:ms-auto" />
        </TypeLegend>
      </div>

      {me && (search.q || filters.tags.length || types.length || filters.owners.length) ? (
        <div className="flex items-center gap-2 px-4 pb-2 text-sm text-muted-foreground sm:px-6" role="status">
          {t('calendar.filteredResults', { count: eventsQ.data?.events.length ?? 0 })}
          <Button
            variant="ghost"
            size="xs"
            onClick={() =>
              void navigate({ search: (prev) => ({ ...prev, q: undefined, tags: undefined, types: undefined, owners: undefined }), replace: true })
            }
          >
            <XIcon aria-hidden />
            {t('calendar.clearAll')}
          </Button>
        </div>
      ) : null}

      {eventsQ.isError ? (
        <div
          role="alert"
          className="mx-4 mb-2 flex items-center justify-between gap-3 rounded-lg border border-destructive/40 bg-destructive/5 px-4 py-2 text-sm sm:mx-6"
        >
          <span>{t('calendar.loadFailed')}</span>
          <Button size="xs" variant="outline" onClick={() => void eventsQ.refetch()}>
            {t('common.retry')}
          </Button>
        </div>
      ) : null}

      <div className="relative min-h-0 flex-1 px-2 pb-2 sm:px-4 sm:pb-4">
        <div
          ref={swipeRef}
          className="wc-calendar relative h-full touch-pan-y overflow-hidden overscroll-x-contain wc-frame rounded-lg bg-background"
          aria-busy={showSkeleton}
        >
          <EventCalendarViews
            ref={calRef}
            controller={controller}
            plugins={plugins}
            initialView={FC_VIEW[view]}
            initialDate={initialDate}
            views={{
              agenda: { type: 'list', duration: { days: 30 }, titleFormat: { month: 'short', day: 'numeric', year: 'numeric' } },
              list: { listItemEventTimeClass: 'shrink-0 sm:w-40 whitespace-nowrap overflow-hidden text-ellipsis tabular-nums' },
            }}
            timeZone={tz}
            firstDay={prefs.weekStart}
            direction={document.documentElement.dir === 'rtl' ? 'rtl' : 'ltr'}
            height="100%"
            borderless
            nowIndicator
            navLinks
            dayMaxEvents
            allDaySlot={days.length > 0}
            allDayHeaderContent=""
            editable={canCreate}
            selectable={canCreate}
            selectMirror
            eventInteractive
            events={allEvents}
            eventOrder={EVENT_ORDER}
            eventContent={renderEventContent}
            eventDidMount={(info) => {
              const { run } = info.event.extendedProps as Partial<ChipProps>
              if (run) info.el.dataset.eventId = run.id
            }}
            eventTimeFormat={{ hour: 'numeric', minute: '2-digit', hour12: !prefs.clock24h, meridiem: 'short' }}
            slotHeaderFormat={{ hour: 'numeric', minute: '2-digit', omitZeroMinute: !prefs.clock24h, hour12: !prefs.clock24h }}
            slotMinHeight={40}
            scrollTime="12:00:00"
            datesSet={onDatesSet}
            eventClick={onEventClick}
            select={onSelect}
            eventDrop={(i) => void onTimesChanged(i)}
            eventResize={(i) => void onTimesChanged(i)}
            noEventsText={t('calendar.noEvents')}
            popoverCloseContent={() => <XIcon className="size-5 text-muted-foreground" />}
          />
          {showSkeleton ? <CalendarSkeleton view={view} /> : null}
        </div>
      </div>

      {slot ? (
        <Suspense fallback={null}>
          <QuickCreatePopover
            slot={slot}
            whenText={(run) => {
              if (!slot) return ''
              const [start, end] = [toUtcString(slot.start), toUtcString(slotEnd(slot, run))]
              return eventWhen({ start, end, startUtc: start, endUtc: end }, fmt, t)
            }}
            pending={creating}
            onClose={closeSlot}
            onCreate={(run) => void quickCreate(run)}
            onMore={(run) => {
              if (!slot) return
              const picked = { start: slot.start, end: slot.end, ...run }
              closeSlot()
              openNew(picked)
            }}
          />
        </Suspense>
      ) : null}

      {scopePrompt.element}

      {openDay ? (
        <Suspense fallback={null}>
          <DayDialog day={openDay} canEdit={!!me?.permissions.admin} onClose={() => setOpenDay(null)} />
        </Suspense>
      ) : null}

      {!me && search.event ? (
        <Suspense fallback={<PanelFallback />}>
          <PublicRunPanel
            key={`${search.event}|${search.occurrence ?? ''}`}
            id={search.event}
            occurrence={search.occurrence ?? null}
            fmt={fmt}
            onClose={closePanel}
          />
        </Suspense>
      ) : null}

      {me && panel ? (
        <Suspense fallback={<PanelFallback />}>
          <EventPanel
            key={panel.kind === 'view' ? `${panel.id}|${panel.occurrence ?? ''}` : 'new'}
            mode={panel}
            tab={search.tab ?? 'details'}
            onTab={(tab) => void navigate({ search: (prev) => ({ ...prev, tab: tab === 'details' ? undefined : tab }), replace: true })}
            onClose={closePanel}
            onCreated={(ev: CalEvent) => {
              setDraft(null)
              void navigate({ search: (prev) => ({ ...prev, plan: undefined, event: ev.id, occurrence: undefined, tab: undefined }) })
            }}
            fmt={fmt}
            scopePrompt={scopePrompt.ask}
          />
        </Suspense>
      ) : null}
    </div>
  )
}

function PanelFallback() {
  return (
    <aside
      className="wc-panel-enter fixed inset-y-0 end-0 z-50 flex w-full flex-col gap-3 border-s border-border bg-card p-5 shadow-2xl md:w-(--panel-width)"
      aria-busy="true"
    >
      <div className="h-7 w-2/3 animate-pulse rounded-md bg-muted motion-reduce:animate-none" />
      <div className="h-9 w-full animate-pulse rounded-md bg-muted motion-reduce:animate-none" />
      <div className="h-40 w-full animate-pulse rounded-md bg-muted motion-reduce:animate-none" />
    </aside>
  )
}

/** An unsaved run for the form, which works in server time. */
function newRun(
  init: Partial<{ start: number; end: number | null } & QuickRun> | undefined,
  catalog: GameCatalog,
  serverTimeZone: string,
  lootSystem: string,
  date?: string,
): PanelMode {
  const runType: RunTypeId = init?.runType ?? 'raid-40'
  const start = init?.start ?? defaultStart(serverTimeZone, date)
  const end = init?.end ?? start + (catalog.runType(runType)?.durationMinutes ?? 60) * MINUTE
  const wall = (ms: number) => wallToIso(toWall(ms, serverTimeZone))
  return { kind: 'create', draft: { runType, instanceId: init?.instanceId ?? '', start: wall(start), end: wall(end), timeZone: serverTimeZone, lootSystem } }
}

/** This evening on `date` (default: today), or the next full hour when that has passed. */
function defaultStart(serverTimeZone: string, date?: string) {
  const now = Date.now()
  const day = date ?? dateInZone(now, serverTimeZone)
  const evening = fromWall({ ...parseWallIso(day), hour: DEFAULT_START_HOUR }, serverTimeZone)
  const hour = 60 * MINUTE
  return evening < now && day === dateInZone(now, serverTimeZone) ? Math.ceil(now / hour) * hour : evening
}

async function savePreferredView(qc: ReturnType<typeof useQueryClient>, me: Me, v: CalendarView) {
  const next = { ...me.preferences, defaultView: v }
  qc.setQueryData<Me>(keys.me, (prev) => (prev ? { ...prev, preferences: next } : prev))
  try {
    await endpoints.savePreferences(next)
  } catch {
    /* non-critical; the URL still carries the view */
  }
}
