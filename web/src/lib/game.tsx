import { CastleIcon, HeartPulseIcon, ShieldIcon, SwordIcon, SwordsIcon, type LucideIcon } from 'lucide-react'
import type { RaidRole, RunKind, RunTypeId } from '@/api/types'

/** The item-quality color of a run type (see index.css). */
export const runColor = (id: RunTypeId) => `var(--run-${id})`

export const ROLE_ICONS: Record<RaidRole, LucideIcon> = { tank: ShieldIcon, healer: HeartPulseIcon, dps: SwordIcon }

/** Crossed swords for raids, a keep for dungeons. */
export function RunIcon({ kind, className, style }: { kind: RunKind | undefined; className?: string; style?: React.CSSProperties }) {
  const Icon = kind === 'raid' ? SwordsIcon : CastleIcon
  return <Icon className={className} style={style} aria-hidden />
}
