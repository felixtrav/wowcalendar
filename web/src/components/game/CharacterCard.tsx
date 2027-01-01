import { KeyRoundIcon, LockIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog } from '@/api/queries'
import type { PublicCharacter } from '@/api/types'
import { ClassIcon, GameIcon, SpecIcon, useSpecName } from '@/components/game/Spec'
import { Badge } from '@/components/ui/badge'
import { PROFESSIONS } from '@/lib/professions'
import { splitName } from '@/lib/roster'

/** What is known about a character. `own` adds what its player still has to fill in, and `children` go at the end. */
export function CharacterCard({
  character: c,
  own,
  badge,
  saved,
  children,
}: {
  character: PublicCharacter
  own?: boolean
  badge?: ReactNode
  /** The raids it is saved to, in words. */
  saved?: string
  children?: ReactNode
}) {
  const { t } = useTranslation()
  const { instances } = useCatalog()
  const specName = useSpecName()
  const access = instances.filter((i) => i.accessItem && c.access.includes(i.id))
  const about = [c.level ? t('game.level', { level: c.level }) : '', c.race].filter(Boolean).join(' · ')
  return (
    <li className="wc-frame flex gap-3 rounded-lg bg-card p-4" data-testid="character" style={{ boxShadow: `inset 3px 0 0 0 var(--class-${c.class})` }}>
      <div className="grid min-w-0 flex-1 gap-3">
        <div>
          <h2 className="flex flex-wrap items-center gap-x-2 gap-y-1 text-base font-bold" style={{ color: `var(--class-${c.class})` }}>
            {c.name}
            <span aria-hidden className="h-4 w-px shrink-0 bg-muted-foreground/50" />
            <ClassIcon cls={c.class} />
            <span className="font-sans text-sm font-medium">{t(`game.classes.${c.class}`)}</span>
            {c.main ? <Badge>{t('characters.main')}</Badge> : null}
            {badge}
          </h2>
          <div className="mt-1.5 flex flex-wrap items-center gap-x-8 gap-y-1 border-t border-border pt-1.5 text-sm">
            {about ? <p className="text-muted-foreground">{about}</p> : null}
            {c.spec ? (
              <p className="flex items-center gap-1.5 font-medium">
                <SpecIcon cls={c.class} spec={c.spec} className="text-primary" />
                <span className="sr-only">{t('characters.mainSpec')}: </span>
                {specName(c.class, c.spec)}
              </p>
            ) : own ? (
              <p className="text-primary">{t('characters.noSpec')}</p>
            ) : null}
            {!own || splitName(c.name).last ? null : <p className="text-primary">{t('characters.noLastName')}</p>}
            {c.offSpec ? (
              <p className="flex items-center gap-1.5 text-muted-foreground" title={t('characters.offSpec')}>
                <SpecIcon cls={c.class} spec={c.offSpec} />
                <span className="sr-only">{t('characters.offSpec')}: </span>
                {specName(c.class, c.offSpec)}
              </p>
            ) : null}
          </div>
        </div>
        {access.length || c.professions.length || saved ? (
          <dl className="grid gap-2.5 text-sm">
            {access.length ? (
              <Section label={t('characters.access')}>
                {access.map((i) => (
                  <span key={i.id} className="inline-flex items-center gap-1.5">
                    <KeyRoundIcon className="size-3.5 shrink-0 text-primary" aria-hidden />
                    <span>
                      {i.accessItem} <span className="text-muted-foreground">· {i.name}</span>
                    </span>
                  </span>
                ))}
              </Section>
            ) : null}
            {c.professions.length ? (
              <Section label={t('characters.professions')}>
                {c.professions.map((p) => (
                  <span key={p.id} className="inline-flex items-center gap-1.5">
                    <GameIcon path={PROFESSIONS.find((x) => x.id === p.id)?.icon ?? ''} picture={`professions/${p.id}`} className="text-primary" />
                    <span>
                      {t(`game.professions.${p.id}`)}
                      {p.specialization ? <span className="text-muted-foreground"> · {t(`game.specializations.${p.specialization}`)}</span> : null}
                    </span>
                  </span>
                ))}
              </Section>
            ) : null}
            {saved ? (
              <Section label={t('characters.saved')}>
                <span className="inline-flex items-center gap-1.5">
                  <LockIcon className="size-3.5 shrink-0 text-primary" aria-hidden />
                  {saved}
                </span>
              </Section>
            ) : null}
          </dl>
        ) : null}
      </div>
      {children}
    </li>
  )
}

/** One labeled group on a card; empty ones are left out. */
function Section({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div>
      <dt className="mb-1 text-xs text-muted-foreground">{label}</dt>
      <dd className="flex flex-wrap gap-x-6 gap-y-1">{children}</dd>
    </div>
  )
}
