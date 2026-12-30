import type { TFunction } from 'i18next'
import { useTranslation } from 'react-i18next'
import { useCatalog, useInfo } from '@/api/queries'
import { zoneName } from '@/lib/eventText'
import { formatDateTime, formatPlainDate, type FormatOptions } from '@/lib/time'
import { describeRRule } from './recurrenceText'
import { DiscordChannelName } from './DiscordChannel'
import { TagChips } from './TagChips'

/** Format a date/time value as the API returns it: date, wall time, or instant. */
function formatTimeValue(v: string, fmt: FormatOptions): string {
  if (/^\d{4}-\d{2}-\d{2}$/.test(v)) return formatPlainDate(v)
  if (/(Z|[+-]\d{2}:?\d{2})$/.test(v)) return formatDateTime(Date.parse(v), fmt)
  // Wall-clock time: format its fields without shifting zones.
  const ms = Date.parse(`${v.slice(0, 19)}Z`)
  return Number.isNaN(ms) ? v : formatDateTime(ms, { ...fmt, timeZone: 'UTC' })
}

export function fieldLabel(field: string, t: TFunction) {
  return t(`event.fields.${field}`, { defaultValue: field })
}

/** Render one event field value for diffs (conflicts, history). */
export function FieldValue({ field, value, fmt, startDate }: { field: string; value: unknown; fmt: FormatOptions; startDate?: string }) {
  const { t } = useTranslation()
  if (value === null || value === undefined || value === '') {
    return <span className="text-muted-foreground italic">{t('common.empty')}</span>
  }
  switch (field) {
    case 'start':
    case 'end':
      return <span className="tabular-nums">{formatTimeValue(String(value), fmt)}</span>
    case 'status':
      return <span>{t(`event.status.${String(value)}`, { defaultValue: String(value) })}</span>
    case 'tags':
      return Array.isArray(value) && value.length ? (
        <TagChips ids={value as string[]} />
      ) : (
        <span className="text-muted-foreground italic">{t('common.none')}</span>
      )
    case 'plannedBosses':
      return <BossNames ids={value as string[]} />
    case 'rrule':
      return <span>{describeRRule(String(value), startDate ?? new Date().toISOString().slice(0, 10), t)}</span>
    case 'guildRun':
    case 'discordHidden':
      return <span>{t(value ? 'common.yes' : 'common.no')}</span>
    case 'discordChannelId':
      return <DiscordChannelName id={String(value)} />
    case 'timeZone':
      return <ZoneName timeZone={String(value)} />
    case 'runType':
    case 'instanceId':
    case 'lootSystem':
    case 'entrance':
      return <GameName id={String(value)} />
    case 'description':
      return <span className="line-clamp-6 break-words whitespace-pre-wrap">{String(value)}</span>
    default:
      return <span className="break-words whitespace-pre-wrap">{typeof value === 'string' ? value : JSON.stringify(value)}</span>
  }
}

function ZoneName({ timeZone }: { timeZone: string }) {
  const { t } = useTranslation()
  return <span>{zoneName(timeZone, useInfo().instance.defaultTimeZone, t)}</span>
}

function BossNames({ ids }: { ids: string[] }) {
  const { t } = useTranslation()
  const { instances } = useCatalog()
  const names = instances.flatMap((i) => i.bosses.filter((b) => ids.includes(b.id)).map((b) => b.name))
  return names.length ? <span>{names.join(', ')}</span> : <span className="text-muted-foreground italic">{t('common.none')}</span>
}

/** A run type, dungeon, raid, entrance or loot system by its ID. */
function GameName({ id }: { id: string }) {
  const catalog = useCatalog()
  const named = [...catalog.runTypes, ...catalog.instances, ...catalog.lootSystems, ...catalog.instances.flatMap((i) => i.entrances)]
  return <span>{named.find((x) => x.id === id)?.name ?? id}</span>
}
