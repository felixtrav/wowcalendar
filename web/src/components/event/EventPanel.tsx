import { AlertCircleIcon, Trash2Icon } from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { isApiError } from '@/api/client'
import { useCatalog, useEventDetail } from '@/api/queries'
import type { CalEvent, EventDetail } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import type { PanelTab } from '@/lib/search'
import { nightOf } from '@/lib/occurrence'
import { useStore } from '@/lib/store'
import type { FormatOptions } from '@/lib/time'
import { deletedEventsStore } from '@/realtime/stores'
import { NightCancelled } from './CancelledNote'
import { CommentsTab } from './CommentsTab'
import { DetailsTab } from './DetailsTab'
import type { Draft } from './formModel'
import { HistoryTab } from './HistoryTab'
import { PresenceAvatars } from './PresenceAvatars'
import { PanelFrame, PanelHeader } from './PanelHeader'
import { BossesTab, RosterTab } from './RosterTab'
import { RunBadges } from './RunSummary'
import { usePresence } from './usePresence'
import { StartRun } from './StartRun'
import type { ScopeAsk } from './ScopeDialog'
import { EventForm } from './EventForm'

export type PanelMode = { kind: 'view'; id: string; occurrence: string | null } | { kind: 'create'; draft: Draft }

const TAB =
  '-mb-px h-auto flex-none rounded-none border-b-2 border-transparent px-0 pt-1 pb-2.5 data-[state=active]:border-primary data-[state=active]:bg-transparent data-[state=active]:shadow-none'

type Props = {
  mode: PanelMode
  tab: PanelTab
  onTab: (tab: PanelTab) => void
  onClose: () => void
  onCreated: (ev: CalEvent) => void
  fmt: FormatOptions
  scopePrompt: ScopeAsk
}

/** A run in full, or the form for a new one. Members only. */
export function EventPanel(props: Props) {
  const { t } = useTranslation()
  return (
    <PanelFrame>
      {props.mode.kind === 'create' ? (
        <>
          <PanelHeader title={t('event.newTitle')} onClose={props.onClose} />
          <div className="min-h-0 flex-1 overflow-y-auto px-5">
            <EventForm mode={{ kind: 'create', draft: props.mode.draft }} onDone={(ev) => (ev ? props.onCreated(ev) : props.onClose())} fmt={props.fmt} />
          </div>
        </>
      ) : (
        <ViewPanel {...props} mode={props.mode} />
      )}
    </PanelFrame>
  )
}

function ViewPanel({ mode, tab, onTab, onClose, fmt, scopePrompt }: Props & { mode: Extract<PanelMode, { kind: 'view' }> }) {
  const { t } = useTranslation()
  const detailQ = useEventDetail(mode.id)
  const deleted = useStore(deletedEventsStore).has(mode.id)
  const [dirty, setDirty] = useState(false)
  const catalog = useCatalog()
  usePresence(deleted ? null : mode.id, dirty)

  const event: EventDetail | undefined = useMemo(() => {
    const d = detailQ.data
    if (!d) return undefined
    if (!mode.occurrence) return d
    return nightOf(d, mode.occurrence) ?? d
  }, [detailQ.data, mode.occurrence])

  if (deleted) {
    return (
      <>
        <PanelHeader title={detailQ.data?.title ?? t('event.deletedTitle')} onClose={onClose} />
        <div className="m-5 flex items-start gap-3 rounded-lg border border-border bg-muted p-4 text-sm" role="status">
          <Trash2Icon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
          {t('event.deletedRemotely')}
        </div>
      </>
    )
  }

  if (detailQ.isError) {
    const notFound = isApiError(detailQ.error) && (detailQ.error.status === 404 || detailQ.error.status === 403)
    return (
      <>
        <PanelHeader title={notFound ? t('event.notFoundTitle') : t('errors.loadFailed')} onClose={onClose} />
        <div className="m-5 flex items-start gap-3 rounded-lg border border-border bg-muted p-4 text-sm" role="alert">
          <AlertCircleIcon className="mt-0.5 size-4 shrink-0 text-muted-foreground" aria-hidden />
          <div className="grid gap-3">
            <p>{notFound ? t('event.notFoundBody') : t('errors.generic')}</p>
            {!notFound ? (
              <Button size="sm" variant="outline" className="w-fit" onClick={() => void detailQ.refetch()}>
                {t('common.retry')}
              </Button>
            ) : null}
          </div>
        </div>
      </>
    )
  }

  if (!event) {
    return (
      <>
        <PanelHeader title={t('common.loading')} onClose={onClose} />
        <div className="grid gap-3 px-5" aria-hidden>
          <Skeleton className="h-9 w-full" />
          <Skeleton className="h-5 w-2/3" />
          <Skeleton className="h-5 w-1/2" />
          <Skeleton className="h-32 w-full" />
        </div>
      </>
    )
  }

  const occurrence = mode.occurrence
  const raid = !!catalog.instance(event.instanceId)?.bosses.length

  return (
    <>
      <PanelHeader
        title={event.title || t('event.untitled')}
        onClose={onClose}
        above={<RunBadges run={event} />}
        below={<PresenceAvatars eventId={event.id} className="mt-2" />}
        actions={<StartRun event={event} occurrence={occurrence} />}
        page={{ id: event.id, occurrence }}
        tabbed
      />
      {event.rrule && !occurrence ? null : <NightCancelled eventId={event.id} occurrence={occurrence} className="mx-5 mb-4" />}
      <Tabs value={tab === 'bosses' && !raid ? 'details' : tab} onValueChange={(v) => onTab(v as PanelTab)} className="flex min-h-0 flex-1 flex-col">
        <div className="px-5">
          <TabsList className="h-auto w-full justify-start gap-x-4 sm:gap-x-6 rounded-none border-b border-border bg-transparent p-0">
            <TabsTrigger className={TAB} value="details">
              {t('event.tabs.details')}
            </TabsTrigger>
            <TabsTrigger className={TAB} value="roster">
              {t('event.tabs.roster')}
            </TabsTrigger>
            {raid ? (
              <TabsTrigger className={TAB} value="bosses">
                {t('event.tabs.bosses')}
              </TabsTrigger>
            ) : null}
            <TabsTrigger className={TAB} value="comments">
              {t('event.tabs.comments')}
              {event.counts.comments ? <Count n={event.counts.comments} /> : null}
            </TabsTrigger>
            <TabsTrigger className={TAB} value="history">
              {t('event.tabs.history')}
            </TabsTrigger>
          </TabsList>
        </div>
        <div className="min-h-0 flex-1 overflow-y-auto">
          <TabsContent value="details" className="h-full">
            <DetailsTab
              event={event}
              occurrence={occurrence}
              fmt={fmt}
              onDirtyChange={setDirty}
              onDeleted={onClose}
              scopePrompt={scopePrompt}
              onOpenRoster={() => onTab('roster')}
            />
          </TabsContent>
          <TabsContent value="roster" className="px-5 pt-6 pb-8">
            <RosterTab event={event} occurrence={occurrence} fmt={fmt} />
          </TabsContent>
          {raid ? (
            <TabsContent value="bosses" className="px-5 pt-6 pb-8">
              <BossesTab event={event} occurrence={occurrence} fmt={fmt} />
            </TabsContent>
          ) : null}
          <TabsContent value="comments" className="h-full">
            <CommentsTab event={event} fmt={fmt} />
          </TabsContent>
          <TabsContent value="history" className="px-5 pt-6 pb-8">
            <HistoryTab eventId={event.id} fmt={fmt} />
          </TabsContent>
        </div>
      </Tabs>
    </>
  )
}

function Count({ n }: { n: number }) {
  return <span className="rounded-full bg-muted-foreground/15 px-1.5 text-[0.6875rem] leading-4 font-semibold text-foreground tabular-nums">{n}</span>
}
