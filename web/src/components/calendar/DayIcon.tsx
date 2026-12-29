import { FlagIcon, SparklesIcon } from 'lucide-react'
import type { DayKind } from '@/lib/days'

/** Sparkles for in-game events, a flag for the guild's own days. */
export function DayIcon({ kind, className }: { kind: DayKind; className?: string }) {
  const Icon = kind === 'world' ? SparklesIcon : FlagIcon
  return <Icon className={className} aria-hidden />
}
