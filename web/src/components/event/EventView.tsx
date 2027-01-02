import { CoinsIcon, MapPinIcon, PencilRulerIcon, ShieldIcon, TagIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { CalEvent } from '@/api/types'
import { LazyMarkdown } from '@/components/LazyMarkdown'
import { LeaderIcon } from '@/components/game/Spec'
import { ScrollText } from '@/components/ui/scroll-text'
import { Linkified } from '@/lib/linkify'
import type { FormatOptions } from '@/lib/time'
import { PlannedBosses, usePlannedRaid } from './PlannedBosses'
import { OwnerField } from './OwnerField'
import { Row, RunSummary } from './RunSummary'
import { TagChips } from './TagChips'

/** The soft reserve sheet's address, on one line. */
export function SheetLink({ url }: { url: string }) {
  return (
    <a href={url} target="_blank" rel="noopener noreferrer" className="scroll-row group block w-fit max-w-full text-primary">
      <ScrollText className="block">
        <span className="underline underline-offset-2 group-hover:no-underline">{url.replace(/^https?:\/\//, '')}</span>
      </ScrollText>
    </a>
  )
}

export function EventView({ event, fmt, canChangeOwner = false }: { event: CalEvent; fmt: FormatOptions; canChangeOwner?: boolean }) {
  const { t } = useTranslation()
  const loot = useCatalog().lootSystems.find((l) => l.id === event.lootSystem)
  const raid = usePlannedRaid(event)
  return (
    <div className="grid gap-5 text-sm">
      <RunSummary run={event} fmt={fmt} />
      {event.occurrence && event.overridden ? (
        <Row icon={<PencilRulerIcon />} label={t('event.fields.recurrence')}>
          <p className="text-muted-foreground">{t('event.occurrenceModified')}</p>
        </Row>
      ) : null}
      {event.guildRun ? (
        <Row icon={<ShieldIcon />} label={t('event.fields.guildRun')}>
          <p>{t('event.guildRunNote')}</p>
        </Row>
      ) : null}
      {loot || event.softReserveUrl ? (
        <Row icon={<CoinsIcon />} label={t('event.fields.lootSystem')}>
          {loot ? <p title={loot.hint}>{loot.name}</p> : null}
          {event.softReserveUrl ? <SheetLink url={event.softReserveUrl} /> : null}
        </Row>
      ) : null}
      {event.location ? (
        <Row icon={<MapPinIcon />} label={t('event.fields.location')}>
          <p className="break-words whitespace-pre-wrap">
            <Linkified text={event.location} />
          </p>
        </Row>
      ) : null}
      <Row icon={<LeaderIcon />} label={t('event.fields.owner')}>
        <OwnerField event={event} canChange={canChangeOwner} />
      </Row>
      {event.tags.length ? (
        <Row icon={<TagIcon />} label={t('event.fields.tags')}>
          <TagChips ids={event.tags} />
        </Row>
      ) : null}
      {raid ? (
        <section aria-labelledby="planned-bosses" className="mt-3">
          <h3 id="planned-bosses" className="mb-2 font-semibold">
            {t('event.fields.plannedBosses')}
          </h3>
          <PlannedBosses instance={raid} planned={event.plannedBosses} />
        </section>
      ) : null}
      {event.description ? (
        <div className="mt-3">
          <h3 className="mb-2 font-semibold">{t('event.fields.description')}</h3>
          <LazyMarkdown source={event.description} className="text-sm" />
        </div>
      ) : null}
    </div>
  )
}
