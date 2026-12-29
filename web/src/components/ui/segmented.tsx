import { ToggleGroup } from 'radix-ui'
import { cn } from '@/lib/utils'

type SegmentOption<T extends string> = { value: T; label: string; shortcut?: string }

/** A single-choice segmented control (radio-group semantics via Radix ToggleGroup). */
export function Segmented<T extends string>({
  value,
  onChange,
  options,
  label,
  boxed,
  className,
}: {
  value: T
  onChange: (v: T) => void
  options: SegmentOption<T>[]
  label: string
  /** Draws it as a bordered box, like the calendar's filters. */
  boxed?: boolean
  className?: string
}) {
  return (
    <ToggleGroup.Root
      type="single"
      value={value}
      onValueChange={(v) => v && onChange(v as T)}
      aria-label={label}
      className={cn(
        'inline-flex shrink-0 items-center text-muted-foreground',
        boxed ? 'h-8 overflow-hidden rounded-md border border-border bg-card' : 'h-9 rounded-lg bg-muted p-[3px]',
        className,
      )}
    >
      {options.map((o) => (
        <ToggleGroup.Item
          key={o.value}
          value={o.value}
          aria-keyshortcuts={o.shortcut}
          className={cn(
            'inline-flex h-full items-center px-3 font-medium whitespace-nowrap transition-[color,box-shadow] outline-none hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 data-[state=on]:text-foreground',
            boxed
              ? 'border-border text-xs not-first:border-s hover:bg-accent focus-visible:ring-inset data-[state=on]:bg-primary/15 data-[state=on]:font-semibold data-[state=on]:shadow-[inset_0_-3px_0_0_var(--primary)]'
              : 'rounded-md text-sm data-[state=on]:bg-background data-[state=on]:shadow-sm',
          )}
        >
          {o.label}
        </ToggleGroup.Item>
      ))}
    </ToggleGroup.Root>
  )
}
