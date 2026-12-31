import { Link } from '@tanstack/react-router'
import { KeyRoundIcon, SkullIcon } from 'lucide-react'
import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import type { Instance } from '@/api/types'
import { Checkbox } from '@/components/ui/checkbox'
import { cn } from '@/lib/utils'

/** Marks a boss behind a locked door. */
export function BossKey({ name }: { name: string }) {
  const { t } = useTranslation()
  const text = t('raids.needsKey', { key: name })
  return (
    <span title={text} className="ms-1.5 inline-block align-[-2px]" data-testid="boss-key">
      <KeyRoundIcon className="size-3.5 text-primary" aria-hidden />
      <span className="sr-only">({text})</span>
    </span>
  )
}

/** What the keys in a boss list mean. */
export function BossKeyLegend({ instance }: { instance: Instance }) {
  const { t } = useTranslation()
  const keys = [...new Set(instance.bosses.map((b) => b.key).filter(Boolean))]
  return keys.map((key) => (
    <p key={key} className="mt-2 flex items-start gap-1.5 text-xs text-muted-foreground">
      <KeyRoundIcon className="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden />
      {t('raids.keyLegend', { key })}
    </p>
  ))
}

/**
 * A raid's bosses in order, with the defeated ones ticked. Pass `onToggle`
 * to make them tickable, or `linked` to lead to their drops.
 */
export function BossList({
  instance,
  defeated,
  disabled,
  onToggle,
  linked,
  className,
}: {
  instance: Instance
  defeated: string[]
  disabled?: boolean
  onToggle?: (boss: string, defeated: boolean) => void
  linked?: boolean
  className?: string
}) {
  const { t } = useTranslation()
  const uid = useId()
  return (
    <ul className={cn('grid gap-x-4 gap-y-1.5 text-sm sm:grid-cols-2', className)}>
      {instance.bosses.map((b) => {
        const down = defeated.includes(b.id)
        const id = `${uid}-${b.id}`
        const name = (
          <>
            {linked ? (
              <Link
                to="/raids/$raidId"
                params={{ raidId: instance.id }}
                hash={b.id}
                className="underline-offset-2 hover:text-primary hover:underline focus-visible:text-primary focus-visible:underline"
              >
                {b.name}
              </Link>
            ) : (
              b.name
            )}
            {b.optional ? <span className="text-xs text-muted-foreground"> {t('raids.secret')}</span> : null}
            {b.key ? <BossKey name={b.key} /> : null}
          </>
        )
        if (!onToggle) {
          return (
            <li key={b.id} className={cn('flex items-center gap-2', down && 'text-muted-foreground')}>
              <SkullIcon className={cn('size-3.5 shrink-0', down ? 'text-primary' : 'text-muted-foreground/50')} aria-hidden />
              <span className={cn(down && 'line-through')}>{name}</span>
              {down ? <span className="sr-only">{t('raids.defeated')}</span> : null}
            </li>
          )
        }
        return (
          <li key={b.id} className="flex items-center gap-2">
            <Checkbox id={id} checked={down} disabled={disabled} onCheckedChange={(v) => onToggle(b.id, v === true)} />
            <label htmlFor={id}>{name}</label>
          </li>
        )
      })}
    </ul>
  )
}
