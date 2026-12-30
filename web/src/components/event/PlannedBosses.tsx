import { SquareCheckIcon, SquareIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { CalEvent, Instance } from '@/api/types'
import { BossKey, BossList } from '@/components/game/BossList'
import { Button } from '@/components/ui/button'

/** Ticks the bosses a run is going for, in the raid's own order. */
export function PlannedBossesField({ instance, value, onChange }: { instance: Instance; value: string[]; onChange: (bosses: string[]) => void }) {
  const { t } = useTranslation()
  const ids = instance.bosses.map((b) => b.id)
  const all = ids.every((id) => value.includes(id))
  return (
    <fieldset className="grid gap-2.5">
      <legend className="sr-only">{t('event.fields.plannedBosses')}</legend>
      <div className="flex items-center justify-between">
        <span className="text-sm font-medium" aria-hidden>
          {t('event.fields.plannedBosses')}
        </span>
        <Button type="button" variant="ghost" size="xs" onClick={() => onChange(all ? [] : ids)}>
          {t(all ? 'raids.selectNone' : 'raids.selectAll')}
        </Button>
      </div>
      <BossList
        className="sm:grid-cols-1"
        instance={instance}
        defeated={value}
        onToggle={(boss, on) => onChange(ids.filter((id) => (id === boss ? on : value.includes(id))))}
      />
    </fieldset>
  )
}

/** The raid of a run that has decided on its bosses. With a single boss there is nothing to decide. */
export function usePlannedRaid(run: CalEvent): Instance | undefined {
  const instance = useCatalog().instance(run.instanceId)
  return instance && instance.bosses.length > 1 && instance.bosses.some((b) => run.plannedBosses.includes(b.id)) ? instance : undefined
}

/** The bosses a run is going for, with the ones it leaves out folded away. */
export function PlannedBosses({ instance, planned }: { instance: Instance; planned: string[] }) {
  const { t } = useTranslation()
  const skipped = instance.bosses.filter((b) => !planned.includes(b.id))
  const list = (on: boolean) => (
    <ul className="grid gap-2 text-sm" data-testid={on ? 'planned-bosses' : 'skipped-bosses'}>
      {instance.bosses
        .filter((b) => planned.includes(b.id) === on)
        .map((b) => {
          const Icon = on ? SquareCheckIcon : SquareIcon
          return (
            <li key={b.id} className="flex items-center gap-2">
              <Icon className={on ? 'size-4 shrink-0 text-primary' : 'size-4 shrink-0'} aria-hidden />
              <span>
                {b.name}
                {b.key ? <BossKey name={b.key} /> : null}
              </span>
            </li>
          )
        })}
    </ul>
  )
  return (
    <div className="grid gap-3">
      {list(true)}
      {skipped.length ? (
        <details className="text-sm text-muted-foreground">
          <summary className="w-fit cursor-pointer hover:text-foreground">{t('raids.notPlanned', { count: skipped.length })}</summary>
          <div className="mt-2.5">{list(false)}</div>
        </details>
      ) : null}
    </div>
  )
}
