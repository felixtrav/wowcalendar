import { ToggleGroup } from 'radix-ui'
import { useTranslation } from 'react-i18next'
import type { CharacterClass, RaidRole } from '@/api/types'
import { ROLE_ICONS } from '@/lib/game'
import { CLASS_SPECS, specOf } from '@/lib/specs'
import { cn } from '@/lib/utils'

export function SpecIcon({ cls, spec, className }: { cls: CharacterClass; spec: string; className?: string }) {
  const info = specOf(cls, spec)
  return info ? <GameIcon path={info.icon} className={className} /> : null
}

/** An icon from lib/specs or lib/professions. */
export function GameIcon({ path, className }: { path: string; className?: string }) {
  return (
    <svg viewBox="0 0 512 512" fill="currentColor" className={cn('size-4 shrink-0', className)} aria-hidden>
      <path d={path} />
    </svg>
  )
}

/** "Restoration"; with the role for specs that share a name, as in "Feral (Tank)". */
export function useSpecName() {
  const { t } = useTranslation()
  return (cls: CharacterClass, spec: string) => {
    const info = specOf(cls, spec)
    if (!info) return ''
    const name = t(`game.specs.${info.name}`)
    return CLASS_SPECS[cls].some((s) => s.name === info.name && s !== info) ? `${name} (${t(`game.roles.${info.role}`)})` : name
  }
}

/** The role someone plays, to put next to a character's name. */
export function RoleIcon({ role, className }: { role: RaidRole; className?: string }) {
  const { t } = useTranslation()
  const Icon = ROLE_ICONS[role]
  const label = t(`game.roles.${role}`)
  return (
    <span title={label} className="inline-flex shrink-0">
      <Icon className={cn('size-4 text-primary', className)} role="img" aria-label={label} />
    </span>
  )
}

/** The specs of a class, each with the role it plays. */
export function SpecPicker({
  cls,
  value,
  onChange,
  label,
  except,
  only,
  main,
  optional,
  invalid,
}: {
  cls: CharacterClass
  value: string
  onChange: (spec: string) => void
  label: string
  /** A spec that is already used for something else. */
  except?: string
  /** Offers just these. */
  only?: string[]
  /** The one to point out as the character's main spec. */
  main?: string
  /** Offers "None", as ''. */
  optional?: boolean
  invalid?: boolean
}) {
  const { t } = useTranslation()
  const item =
    'flex items-center gap-2.5 rounded-md border border-border bg-background px-3 py-2 text-start text-sm text-muted-foreground transition-colors outline-none hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 data-[state=on]:border-primary data-[state=on]:bg-primary/15 data-[state=on]:text-foreground'
  return (
    <ToggleGroup.Root
      type="single"
      // Radix treats '' as nothing chosen.
      value={value || (optional ? 'none' : '')}
      onValueChange={(v) => v && onChange(v === 'none' ? '' : v)}
      aria-label={label}
      className={cn('grid grid-cols-2 gap-2', invalid && 'rounded-md ring-1 ring-destructive ring-offset-4 ring-offset-card')}
    >
      {optional ? (
        <ToggleGroup.Item value="none" className={item}>
          {t('characters.none')}
        </ToggleGroup.Item>
      ) : null}
      {CLASS_SPECS[cls]
        .filter((s) => s.id !== except && (!only || only.includes(s.id)))
        .map((s) => (
          <ToggleGroup.Item key={s.id} value={s.id} className={item}>
            <SpecIcon cls={cls} spec={s.id} className="size-6 text-primary" />
            <span className="min-w-0">
              <span className="block truncate font-medium">{t(`game.specs.${s.name}`)}</span>{' '}
              <span className="block text-xs text-muted-foreground">
                {t(`game.roles.${s.role}`)}
                {s.id === main ? <span className="font-medium text-primary"> · {t('characters.mainSpec')}</span> : null}
              </span>
            </span>
          </ToggleGroup.Item>
        ))}
    </ToggleGroup.Root>
  )
}
