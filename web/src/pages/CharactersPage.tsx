import { getRouteApi } from '@tanstack/react-router'
import { DownloadIcon, KeyRoundIcon, LockIcon, PencilIcon, UserPlusIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog, useCharacters, useInfo, useLockouts, useMeData } from '@/api/queries'
import type { Character, Lockouts } from '@/api/types'
import { CharacterDialog } from '@/components/game/CharacterDialog'
import { ClassIcon, GameIcon, RoleIcon, SpecIcon, useSpecName } from '@/components/game/Spec'
import { EmptyState, LoadError, Page, PageHeader } from '@/components/layout/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { lockoutAt, savedTo } from '@/lib/lockout'
import { PROFESSIONS } from '@/lib/professions'
import { splitName } from '@/lib/roster'
import { formatDateTime, toUtcString } from '@/lib/time'
import { useFmt } from '@/lib/useFmt'
import { useNow } from '@/lib/useNow'

const route = getRouteApi('/characters')

export function CharactersPage() {
  const { t } = useTranslation()
  const me = useMeData()
  const fmt = useFmt()
  const now = new Date(useNow()).getTime()
  const week = lockoutAt(useInfo().raidReset, now)
  const { data, isPending, isError, refetch } = useCharacters(me.permissions.signUp)
  const lockouts = useLockouts(toUtcString(week.start), me.permissions.signUp)
  const [adding, setAdding] = useState(false)

  if (!me.permissions.signUp) {
    return (
      <Page>
        <PageHeader title={t('characters.title')} />
        <EmptyState title={t('roster.localTitle')} body={t('roster.localBody')} />
      </Page>
    )
  }
  return (
    <Page>
      <PageHeader
        title={t('characters.title')}
        description={t('characters.description')}
        actions={
          <>
            {data?.canImport ? (
              // A full page load: the server sends the browser on to Battle.net.
              <a href="/auth/battlenet" className={buttonVariants({ size: 'sm' })}>
                <DownloadIcon aria-hidden />
                {t('characters.import')}
              </a>
            ) : null}
            <Button size="sm" variant="outline" onClick={() => setAdding(true)}>
              <UserPlusIcon aria-hidden />
              {t('characters.add')}
            </Button>
          </>
        }
      />
      <ImportResult />
      {adding ? <CharacterDialog onClose={() => setAdding(false)} /> : null}
      {isPending ? (
        <Skeleton className="h-48" />
      ) : isError ? (
        <LoadError onRetry={() => void refetch()} />
      ) : data.characters.length === 0 ? (
        <EmptyState title={t('characters.empty')} body={t(data.canImport ? 'characters.emptyImport' : 'characters.emptyManual')} />
      ) : (
        <ul className="grid gap-3">
          {data.characters.map((c) => (
            <CharacterCard key={c.id} character={c} lockouts={lockouts.data} resets={formatDateTime(week.end, fmt)} />
          ))}
        </ul>
      )}
    </Page>
  )
}

/** How the Battle.net import ended; the server puts it in ?import=. */
function ImportResult() {
  const { t } = useTranslation()
  const { import: result } = route.useSearch()
  if (!result) return null
  const count = /^\d+$/.test(result) ? Number(result) : null
  const text =
    count === null
      ? t(
          result === 'taken'
            ? 'characters.importTaken'
            : result === 'cancelled'
              ? 'characters.importCancelled'
              : result === 'expired'
                ? 'characters.importExpired'
                : 'characters.importFailed',
        )
      : count === 0
        ? t('characters.importedNone')
        : t('characters.imported', { count })
  return (
    <p role="status" className="mb-4 rounded-md border border-border bg-muted px-3 py-2 text-sm">
      {text}
    </p>
  )
}

/** What is set up for a character; everything changes in its dialog. */
function CharacterCard({ character: c, lockouts, resets }: { character: Character; lockouts: Lockouts | undefined; resets: string }) {
  const { t } = useTranslation()
  const { instances } = useCatalog()
  const [editing, setEditing] = useState(false)
  const specName = useSpecName()
  const me = useMeData()
  const access = instances.filter((i) => i.accessItem && c.access.includes(i.id))
  const saved = instances.filter((i) => savedTo(lockouts, me.user.id, c.name, i.id)).map((i) => i.name)
  const about = [c.level ? t('game.level', { level: c.level }) : '', c.race].filter(Boolean).join(' · ')
  return (
    <li className="wc-frame flex gap-3 rounded-lg bg-card p-4" data-testid="character" style={{ boxShadow: `inset 3px 0 0 0 var(--class-${c.class})` }}>
      <div className="grid min-w-0 flex-1 gap-3">
        <div>
          <h2 className="flex flex-wrap items-center gap-x-2 gap-y-1 text-base font-bold" style={{ color: `var(--class-${c.class})` }}>
            {c.spec ? <RoleIcon role={c.role} /> : null}
            {c.name}
            <span aria-hidden className="h-4 w-px shrink-0 bg-muted-foreground/50" />
            <ClassIcon cls={c.class} />
            <span className="font-sans text-sm font-medium">{t(`game.classes.${c.class}`)}</span>
            {c.main ? <Badge>{t('characters.main')}</Badge> : null}
          </h2>
          <div className="mt-1 flex flex-wrap items-center gap-x-8 gap-y-1 text-sm">
            {about ? <p className="text-muted-foreground">{about}</p> : null}
            {c.spec ? (
              <p className="flex items-center gap-1.5 font-medium">
                <SpecIcon cls={c.class} spec={c.spec} className="text-primary" />
                <span className="sr-only">{t('characters.mainSpec')}: </span>
                {specName(c.class, c.spec)}
              </p>
            ) : (
              <p className="text-primary">{t('characters.noSpec')}</p>
            )}
            {splitName(c.name).last ? null : <p className="text-primary">{t('characters.noLastName')}</p>}
            {c.offSpec ? (
              <p className="flex items-center gap-1.5 text-muted-foreground" title={t('characters.offSpec')}>
                <SpecIcon cls={c.class} spec={c.offSpec} />
                <span className="sr-only">{t('characters.offSpec')}: </span>
                {specName(c.class, c.offSpec)}
              </p>
            ) : null}
          </div>
        </div>
        {access.length || c.professions.length || saved.length ? (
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
                    <GameIcon path={PROFESSIONS.find((x) => x.id === p.id)?.icon ?? ''} className="text-primary" />
                    <span>
                      {t(`game.professions.${p.id}`)}
                      {p.specialization ? <span className="text-muted-foreground"> · {t(`game.specializations.${p.specialization}`)}</span> : null}
                    </span>
                  </span>
                ))}
              </Section>
            ) : null}
            {saved.length ? (
              <Section label={t('characters.saved')}>
                <span className="inline-flex items-center gap-1.5">
                  <LockIcon className="size-3.5 shrink-0 text-primary" aria-hidden />
                  {t('characters.savedTo', { raids: saved.join(', '), when: resets })}
                </span>
              </Section>
            ) : null}
          </dl>
        ) : null}
      </div>
      <Button size="sm" variant="outline" aria-label={t('characters.editFor', { name: c.name })} onClick={() => setEditing(true)}>
        <PencilIcon aria-hidden />
        <span className="max-sm:hidden">{t('characters.edit')}</span>
      </Button>
      {editing ? <CharacterDialog character={c} onClose={() => setEditing(false)} /> : null}
    </li>
  )
}

/** One labeled group on a card; empty ones are left out. */
function Section({ label, children }: { label: string; children: React.ReactNode }) {
  return (
    <div>
      <dt className="mb-1 text-xs text-muted-foreground">{label}</dt>
      <dd className="flex flex-wrap gap-x-6 gap-y-1">{children}</dd>
    </div>
  )
}
