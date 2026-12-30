import { CrownIcon } from 'lucide-react'
import { ToggleGroup } from 'radix-ui'
import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/queries'
import type { CharacterClass, RaidRole, SignupStatus } from '@/api/types'
import { ROLE_ICONS } from '@/lib/game'
import { CLASS_SPECS, specOf } from '@/lib/specs'
import { cn } from '@/lib/utils'

/** The game's pictures need more room than simple icons to be told apart. */
const SIZES = { sm: ['size-3.5', 'size-4.5'], md: ['size-4', 'size-5'], lg: ['size-6', 'size-7'] } as const
type IconSize = keyof typeof SIZES

/** Whether someone prefers the game's pictures. */
const useGameIcons = () => useMe().data?.preferences.gameIcons ?? false

const Picture = ({ path, size, alt = '' }: { path: string; size: IconSize; alt?: string }) => (
  <img src={`/icons/${path}`} alt={alt} className={cn('shrink-0 rounded-sm object-contain', SIZES[size][1])} />
)

export function SpecIcon({ cls, spec, size = 'md', className }: { cls: CharacterClass; spec: string; size?: IconSize; className?: string }) {
  const info = specOf(cls, spec)
  return info ? <GameIcon path={info.icon} picture={`${cls}/${spec}`} size={size} className={className} /> : null
}

/** The game's picture of a class. There is no simple one, so others see none. */
export function ClassIcon({ cls, size = 'md' }: { cls: CharacterClass; size?: IconSize }) {
  return useGameIcons() ? <Picture path={cls} size={size} /> : null
}

/** An icon from lib/specs or lib/professions, or the game's picture for those who prefer them. */
export function GameIcon({ path, picture, size = 'md', className }: { path: string; picture: string; size?: IconSize; className?: string }) {
  if (useGameIcons()) return <Picture path={picture} size={size} />
  return (
    <svg viewBox="0 0 512 512" fill="currentColor" className={cn('shrink-0', SIZES[size][0], className)} aria-hidden>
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
export function RoleIcon({ role, size = 'md' }: { role: RaidRole; size?: IconSize }) {
  const { t } = useTranslation()
  const game = useGameIcons()
  const Icon = ROLE_ICONS[role]
  const label = t(`game.roles.${role}`)
  return (
    <span title={label} className="inline-flex shrink-0">
      {game ? (
        <Picture path={`roles/${role}`} size={size} alt={label} />
      ) : (
        <Icon className={cn('text-primary', SIZES[size][0])} role="img" aria-label={label} />
      )}
    </span>
  )
}

/** The game's flag for whoever leads, or else a crown. */
export function LeaderIcon() {
  return useGameIcons() ? <Picture path="roles/leader" size="md" /> : <CrownIcon />
}

const ANSWER_PICTURES: Partial<Record<SignupStatus, string>> = { going: 'check', late: 'check', tentative: 'question', absent: 'cross' }

/** The game's mark for an answer. There is no simple one, so others see none. */
export function AnswerIcon({ status }: { status: SignupStatus }) {
  const game = useGameIcons()
  const picture = ANSWER_PICTURES[status]
  return game && picture ? <Picture path={`ui/${picture}`} size="sm" /> : null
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
  /** Offers just these, in this order. */
  only?: string[]
  /** The one to point out as the character's main spec. */
  main?: string
  /** Offers "None", as ''. */
  optional?: boolean
  invalid?: boolean
}) {
  const { t } = useTranslation()
  const all = CLASS_SPECS[cls]
  const offered = only ? [...new Set(only)].flatMap((id) => all.filter((s) => s.id === id)) : all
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
      {offered
        .filter((s) => s.id !== except)
        .map((s) => (
          <ToggleGroup.Item key={s.id} value={s.id} className={item}>
            <SpecIcon cls={cls} spec={s.id} size="lg" className="text-primary" />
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
