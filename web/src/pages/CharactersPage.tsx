import { getRouteApi } from '@tanstack/react-router'
import { DownloadIcon, EyeIcon, EyeOffIcon, PencilIcon, UserPlusIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { useCatalog, useCharacters, useInfo, useLockouts, useMeData } from '@/api/queries'
import type { Character, Lockouts } from '@/api/types'
import { CharacterCard } from '@/components/game/CharacterCard'
import { CharacterDialog } from '@/components/game/CharacterDialog'
import { useCharacterWrite } from '@/components/game/useCharacterWrite'
import { EmptyState, LoadError, Page, PageHeader } from '@/components/layout/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button, buttonVariants } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from '@/components/ui/toast'
import { Tooltip } from '@/components/ui/tooltip'
import { lockoutAt, savedTo } from '@/lib/lockout'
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
            <OwnCharacter key={c.id} character={c} lockouts={lockouts.data} resets={formatDateTime(week.end, fmt)} />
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

/** A character with the way to change it; everything does in its dialog. */
function OwnCharacter({ character: c, lockouts, resets }: { character: Character; lockouts: Lockouts | undefined; resets: string }) {
  const { t } = useTranslation()
  const { instances } = useCatalog()
  const [editing, setEditing] = useState(false)
  const me = useMeData()
  const { busy, run } = useCharacterWrite()
  const toggleHidden = async () => {
    const hidden = !c.hidden
    if ((await run(() => endpoints.updateCharacter(c.id, { hidden }))) && hidden)
      toast.success(t('characters.hiddenNow', { name: c.name }), t('characters.hiddenHint'))
  }
  const raids = instances.filter((i) => savedTo(lockouts, me.user.id, c.name, i.id)).map((i) => i.name)
  return (
    <CharacterCard
      own
      character={c}
      saved={raids.length ? t('characters.savedTo', { raids: raids.join(', '), when: resets }) : undefined}
      badge={c.hidden ? <Badge variant="outline">{t('characters.hidden')}</Badge> : null}
    >
      <div className="flex items-start gap-1.5">
        <Tooltip content={t(c.hidden ? 'characters.show' : 'characters.hide')}>
          <Button
            size="icon-sm"
            variant="outline"
            disabled={busy}
            aria-pressed={c.hidden}
            aria-label={t('characters.hideFor', { name: c.name })}
            onClick={() => void toggleHidden()}
          >
            {c.hidden ? <EyeOffIcon aria-hidden /> : <EyeIcon aria-hidden />}
          </Button>
        </Tooltip>
        <Button size="sm" variant="outline" aria-label={t('characters.editFor', { name: c.name })} onClick={() => setEditing(true)}>
          <PencilIcon aria-hidden />
          <span className="max-sm:hidden">{t('characters.edit')}</span>
        </Button>
      </div>
      {editing ? <CharacterDialog character={c} onClose={() => setEditing(false)} /> : null}
    </CharacterCard>
  )
}
