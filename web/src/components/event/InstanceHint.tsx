import { useTranslation } from 'react-i18next'
import { useInfo, useLockouts } from '@/api/queries'
import type { Instance } from '@/api/types'
import { lockoutAt, requiredBosses, savedCharacters } from '@/lib/lockout'
import { formatDateTime, toUtcString, type FormatOptions } from '@/lib/time'

/** What to know about a destination while planning: how to get in, its bosses, and who can't join that week. */
export function InstanceHint({ instance, start, eventId, fmt }: { instance: Instance; start: number | null; eventId?: string; fmt: FormatOptions }) {
  const { t } = useTranslation()
  const raid = instance.bosses.length > 0
  const week = lockoutAt(useInfo().raidReset, start ?? 0)
  const { data } = useLockouts(toUtcString(week.start), raid && start !== null)
  if (!raid && !instance.attunement) return null
  const others = data?.runs.filter((r) => r.instanceId === instance.id && r.eventId !== eventId) ?? []
  const locked = instance.bosses.filter((b) => b.key)
  const saved = savedCharacters(data, instance.id)
  return (
    <div className="grid gap-1.5 rounded-md border border-border bg-muted px-3 py-2 text-xs text-muted-foreground" data-testid="instance-hint">
      {instance.attunement ? <p className="font-medium text-foreground">{instance.attunement}</p> : null}
      {raid ? (
        <>
          <p>
            {t('raids.bossCount', { count: requiredBosses(instance).length })}: {instance.bosses.map((b) => b.name).join(', ')}
          </p>
          {locked.length ? <p>{t('raids.keyNeededFor', { key: locked[0]?.key, bosses: locked.map((b) => b.name).join(', ') })}</p> : null}
          {start !== null ? <p>{t('raids.lockoutSpan', { start: formatDateTime(week.start, fmt), end: formatDateTime(week.end, fmt) })}</p> : null}
          {others.length ? (
            <p className="text-foreground">
              {t('raids.alsoPlanned', { runs: others.map((r) => `${r.title} (${formatDateTime(Date.parse(r.startUtc), fmt)})`).join(', ') })}
            </p>
          ) : null}
          {saved.length ? <p className="text-foreground">{t('raids.alreadySaved', { names: saved.map((c) => c.name).join(', ') })}</p> : null}
        </>
      ) : null}
    </div>
  )
}
