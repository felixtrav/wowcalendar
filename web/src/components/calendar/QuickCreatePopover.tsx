import { CalendarClockIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { RunTypeId } from '@/api/types'
import { InstanceSelect, RunTypeSelect } from '@/components/event/RunPickers'
import { Button } from '@/components/ui/button'
import { Popover, PopoverAnchor, PopoverContent } from '@/components/ui/popover'

/** An empty stretch of the calendar someone picked. */
export type Slot = {
  start: number
  /** Null when only a start was picked: the run type decides the length. */
  end: number | null
  x: number
  y: number
}

export type QuickRun = { runType: RunTypeId; instanceId: string }

/** Run type and destination, asked right where someone clicked. Everything else has a sensible default. */
export function QuickCreatePopover({
  slot,
  whenText,
  onClose,
  onCreate,
  onMore,
  pending,
}: {
  slot: Slot | null
  whenText: (run: QuickRun) => string
  onClose: () => void
  onCreate: (run: QuickRun) => void
  onMore: (run: QuickRun) => void
  pending: boolean
}) {
  const { t } = useTranslation()
  const catalog = useCatalog()
  // Kept between uses: guilds plan the same kind of run several times in a row.
  const [run, setRun] = useState<QuickRun>({ runType: 'raid-40', instanceId: '' })

  return (
    <Popover open={!!slot} onOpenChange={(o) => !o && onClose()}>
      {slot ? (
        <PopoverAnchor asChild>
          <span className="pointer-events-none fixed size-px" style={{ left: slot.x, top: slot.y }} aria-hidden />
        </PopoverAnchor>
      ) : null}
      <PopoverContent
        className="w-80"
        aria-label={t('calendar.quickCreate')}
        onOpenAutoFocus={(e) => {
          e.preventDefault()
          ;(e.currentTarget as HTMLElement | null)?.querySelector('select')?.focus()
        }}
      >
        <form
          className="grid gap-3"
          onSubmit={(e) => {
            e.preventDefault()
            if (!pending) onCreate(run)
          }}
        >
          <h2 className="text-sm font-bold text-primary">{t('calendar.quickCreate')}</h2>
          <div className="grid gap-1.5">
            <label htmlFor="qc-type" className="text-xs font-medium text-muted-foreground">
              {t('event.fields.runType')}
            </label>
            <RunTypeSelect
              id="qc-type"
              value={run.runType}
              onChange={(runType) =>
                setRun((r) => ({ runType, instanceId: catalog.instancesFor(runType).some((i) => i.id === r.instanceId) ? r.instanceId : '' }))
              }
            />
          </div>
          <div className="grid gap-1.5">
            <label htmlFor="qc-instance" className="text-xs font-medium text-muted-foreground">
              {t('event.fields.instanceId')}
            </label>
            <InstanceSelect id="qc-instance" runType={run.runType} value={run.instanceId} onChange={(instanceId) => setRun((r) => ({ ...r, instanceId }))} />
          </div>
          <p className="flex items-center gap-2 text-sm text-muted-foreground tabular-nums">
            <CalendarClockIcon className="size-4 shrink-0" aria-hidden />
            {slot ? whenText(run) : ''}
          </p>
          <div className="flex items-center justify-between gap-2">
            <Button type="button" variant="ghost" size="sm" onClick={() => onMore(run)}>
              {t('calendar.moreOptions')}
            </Button>
            <Button type="submit" size="sm" disabled={pending}>
              {t('calendar.schedule')}
            </Button>
          </div>
        </form>
      </PopoverContent>
    </Popover>
  )
}
