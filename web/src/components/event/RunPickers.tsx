import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { Instance, RunTypeId } from '@/api/types'
import { NativeSelect } from '@/components/ui/input'

export function RunTypeSelect({ id, value, onChange }: { id: string; value: RunTypeId; onChange: (id: RunTypeId) => void }) {
  const { t } = useTranslation()
  const { runTypes } = useCatalog()
  return (
    <NativeSelect id={id} value={value} onChange={(e) => onChange(e.target.value as RunTypeId)}>
      {(['raid', 'dungeon'] as const).map((kind) => (
        <optgroup key={kind} label={t(`game.kinds.${kind}`)}>
          {runTypes
            .filter((rt) => rt.kind === kind)
            .map((rt) => (
              <option key={rt.id} value={rt.id}>
                {rt.name}
              </option>
            ))}
        </optgroup>
      ))}
    </NativeSelect>
  )
}

/** How loot is handed out, with a line on what the choice means. */
export function LootSelect({ id, value, onChange, invalid }: { id: string; value: string; onChange: (id: string) => void; invalid?: boolean }) {
  const { t } = useTranslation()
  const { lootSystems } = useCatalog()
  const hint = lootSystems.find((l) => l.id === value)?.hint
  return (
    <>
      <NativeSelect id={id} value={value} onChange={(e) => onChange(e.target.value)} aria-invalid={invalid} aria-describedby={hint ? `${id}-about` : undefined}>
        <option value="">{t('event.lootUndecided')}</option>
        {lootSystems.map((l) => (
          <option key={l.id} value={l.id}>
            {l.name}
          </option>
        ))}
      </NativeSelect>
      {hint ? (
        <p id={`${id}-about`} className="text-xs text-muted-foreground">
          {hint}
        </p>
      ) : null}
    </>
  )
}

/** Only the dungeons or raids that fit the run type, in level order. */
export function InstanceSelect({
  id,
  runType,
  value,
  onChange,
  ...rest
}: {
  id: string
  runType: RunTypeId
  value: string
  onChange: (id: string) => void
  'aria-invalid'?: boolean
}) {
  const { t } = useTranslation()
  const catalog = useCatalog()
  return (
    <NativeSelect id={id} value={value} onChange={(e) => onChange(e.target.value)} {...rest}>
      <option value="">{t('event.instanceUndecided')}</option>
      {catalog.instancesFor(runType).map((i) => (
        <option key={i.id} value={i.id}>
          {i.name}
        </option>
      ))}
    </NativeSelect>
  )
}

/** Which way in to take. */
export function EntranceSelect({ id, instance, value, onChange }: { id: string; instance: Instance; value: string; onChange: (id: string) => void }) {
  const { t } = useTranslation()
  return (
    <NativeSelect id={id} value={value} onChange={(e) => onChange(e.target.value)}>
      <option value="">{t('event.lootUndecided')}</option>
      {instance.entrances.map((e) => (
        <option key={e.id} value={e.id}>
          {e.name}
        </option>
      ))}
    </NativeSelect>
  )
}
