import { CheckIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { DayKind } from '@/lib/days'
import { cn } from '@/lib/utils'
import { DayIcon } from './DayIcon'

/** Shows or hides in-game events and guild days. Unlike the run filters next to them, both start out checked. */
export function DayToggles({ hidden, onChange }: { hidden: DayKind[]; onChange: (hidden: DayKind[]) => void }) {
  const { t } = useTranslation()
  return (
    <div role="group" aria-label={t('days.show')} className="-ms-2 flex shrink-0 items-center gap-2">
      {(['world', 'guild'] as const).map((kind) => {
        const on = !hidden.includes(kind)
        const color = kind === 'world' ? 'var(--day-world)' : 'var(--primary)'
        return (
          <button
            key={kind}
            type="button"
            role="checkbox"
            aria-checked={on}
            onClick={() => onChange(on ? [...hidden, kind] : hidden.filter((k) => k !== kind))}
            className={cn(
              'inline-flex h-8 shrink-0 items-center gap-1.5 rounded-md px-2 text-xs font-medium outline-none hover:bg-accent focus-visible:ring-[3px] focus-visible:ring-ring/50',
              !on && 'text-muted-foreground',
            )}
          >
            <span
              className="flex size-4 shrink-0 items-center justify-center rounded-[4px] border-2"
              style={{ borderColor: color, background: on ? color : undefined }}
              aria-hidden
            >
              {on ? <CheckIcon className={cn('size-3', kind === 'world' ? 'text-background' : 'text-primary-foreground')} strokeWidth={4} /> : null}
            </span>
            <DayIcon kind={kind} className="size-3.5" />
            {t(`days.kinds.${kind}`)}
          </button>
        )
      })}
    </div>
  )
}
