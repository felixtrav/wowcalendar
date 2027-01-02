import { getRouteApi, Link } from '@tanstack/react-router'
import { ArrowLeftIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { isApiError } from '@/api/client'
import { useMember } from '@/api/queries'
import { CharacterCard } from '@/components/game/CharacterCard'
import { EmptyState, LoadError, Page } from '@/components/layout/PageHeader'
import { UserAvatar } from '@/components/ui/avatar'
import { Skeleton } from '@/components/ui/skeleton'
import { formatDateWithYear } from '@/lib/time'
import { useFmt } from '@/lib/useFmt'

const route = getRouteApi('/members/$userId')

/** One member and the characters they don't hide. */
export function MemberPage() {
  const { t } = useTranslation()
  const fmt = useFmt()
  const { userId } = route.useParams()
  const { data: m, error, isPending, refetch } = useMember(userId)
  return (
    <Page>
      <Link to="/members" className="mb-5 inline-flex items-center gap-1.5 text-sm text-muted-foreground hover:text-foreground">
        <ArrowLeftIcon className="size-4 rtl:rotate-180" aria-hidden />
        {t('members.back')}
      </Link>
      {isPending ? (
        <Skeleton className="h-48" />
      ) : isApiError(error) && error.status === 404 ? (
        <EmptyState title={t('members.notFound')} body={t('members.notFoundBody')} />
      ) : !m ? (
        <LoadError onRetry={() => void refetch()} />
      ) : (
        <>
          <header className="mb-6">
            <div className="flex items-center gap-4">
              <UserAvatar name={m.name} src={m.avatarUrl} className="size-16 text-2xl" />
              <div className="min-w-0">
                <h1 className="text-2xl font-bold break-words text-primary">{m.name}</h1>
                <p className="text-sm break-words text-muted-foreground">@{m.username}</p>
                <p className="text-sm text-muted-foreground">
                  {t(`roles.${m.role}`)} · {t('members.joined', { date: formatDateWithYear(Date.parse(m.joinedAt), fmt) })}
                </p>
              </div>
            </div>
            <hr className="wc-rule mt-4" />
          </header>
          {m.characters.length ? (
            <ul className="grid gap-3" aria-label={t('members.characters')}>
              {m.characters.map((c) => (
                <CharacterCard key={c.id} character={c} />
              ))}
            </ul>
          ) : (
            <EmptyState title={t('members.noCharacters')} />
          )}
        </>
      )}
    </Page>
  )
}
