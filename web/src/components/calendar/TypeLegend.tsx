import { ListFilterIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { RunKind, RunTypeId } from '@/api/types'
import { RunIcon, runColor } from '@/lib/game'
import { cn } from '@/lib/utils'

const segment =
  'inline-flex h-full shrink-0 items-center gap-1.5 px-2.5 text-xs font-medium transition-colors outline-none focus-visible:z-10 focus-visible:ring-[3px] focus-visible:ring-ring/50'

/**
 * Filters by run type, one box per category, which double as the color key.
 * A category's name picks all its sizes. Nothing selected shows everything.
 */
export function TypeLegend({ selected, onChange, children }: { selected: string[]; onChange: (types: RunTypeId[]) => void; children?: ReactNode }) {
  const { t } = useTranslation()
  const { runTypes } = useCatalog()
  const set = (ids: RunTypeId[], on: boolean) => onChange(runTypes.map((x) => x.id).filter((id) => (ids.includes(id) ? on : selected.includes(id))))
  const kinds: RunKind[] = ['dungeon', 'raid']
  const all = selected.length === 0
  return (
    <div className="flex items-center gap-x-6 gap-y-3 overflow-x-auto px-4 pb-5 [scrollbar-width:none] sm:flex-wrap sm:px-6">
      <div role="group" aria-label={t('calendar.filterTypes')} className="flex shrink-0 items-center gap-3 sm:shrink sm:flex-wrap">
        <button
          type="button"
          aria-pressed={all}
          onClick={() => onChange([])}
          className={cn(segment, 'h-8 rounded-md border', all ? 'border-primary bg-primary/15' : 'border-border bg-card text-muted-foreground hover:bg-accent')}
        >
          <ListFilterIcon className="size-3.5" aria-hidden />
          {t('calendar.allRuns')}
        </button>
        {kinds.map((kind) => {
          const types = runTypes.filter((rt) => rt.kind === kind)
          const ids = types.map((rt) => rt.id)
          const whole = ids.every((id) => selected.includes(id))
          return (
            <div key={kind} className="flex h-8 shrink-0 overflow-hidden rounded-md border border-border bg-card">
              <button
                type="button"
                aria-pressed={whole}
                onClick={() => set(ids, !whole)}
                className={cn(segment, 'bg-muted text-muted-foreground hover:text-foreground', whole && 'text-foreground')}
              >
                <RunIcon kind={kind} className="size-3.5" />
                {t(`game.kinds.${kind}`)}
              </button>
              {types.map((rt) => {
                const on = selected.includes(rt.id)
                return (
                  <button
                    key={rt.id}
                    type="button"
                    aria-pressed={on}
                    aria-label={t('calendar.playerRuns', { size: rt.size, kind: t(`game.kinds.${kind}`) })}
                    onClick={() => set([rt.id], !on)}
                    className={cn(
                      segment,
                      'border-s border-border px-3 tabular-nums',
                      on ? 'font-semibold' : all ? 'hover:bg-accent' : 'text-muted-foreground hover:bg-accent',
                    )}
                    style={
                      on
                        ? { background: `color-mix(in oklab, ${runColor(rt.id)} 30%, var(--card))`, boxShadow: `inset 0 -3px 0 0 ${runColor(rt.id)}` }
                        : undefined
                    }
                  >
                    <span className="size-2.5 shrink-0 rounded-[3px]" style={{ background: runColor(rt.id) }} aria-hidden />
                    {rt.size}
                  </button>
                )
              })}
            </div>
          )
        })}
      </div>
      {children}
    </div>
  )
}
