import { Link } from '@tanstack/react-router'
import { SearchIcon, UsersIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useMembers } from '@/api/queries'
import { EmptyState, LoadError, Page, PageHeader } from '@/components/layout/PageHeader'
import { UserAvatar } from '@/components/ui/avatar'
import { Badge } from '@/components/ui/badge'
import { Input } from '@/components/ui/input'
import { ScrollText } from '@/components/ui/scroll-text'
import { Skeleton } from '@/components/ui/skeleton'
import { filterMembers } from '@/lib/members'

/** Everyone in the guild who has signed in, to look up what they play. */
export function MembersPage() {
  const { t } = useTranslation()
  const { data, isPending, isError, refetch } = useMembers()
  const [text, setText] = useState('')
  const found = filterMembers(data?.members ?? [], text)
  return (
    <Page wide>
      <PageHeader
        title={t('members.title')}
        description={t('members.description')}
        actions={
          <div role="search" className="relative w-64 max-w-full">
            <SearchIcon className="pointer-events-none absolute start-2.5 top-1/2 size-4 -translate-y-1/2 text-muted-foreground" aria-hidden />
            <Input
              type="search"
              value={text}
              onChange={(e) => setText(e.target.value)}
              placeholder={t('members.search')}
              aria-label={t('members.search')}
              autoComplete="off"
              className="ps-8"
            />
          </div>
        }
      />
      {isPending ? (
        <Skeleton className="h-48" />
      ) : isError ? (
        <LoadError onRetry={() => void refetch()} />
      ) : found.length === 0 ? (
        <EmptyState icon={<UsersIcon />} title={t('members.nobody')} />
      ) : (
        <ul className="grid grid-cols-[repeat(auto-fill,minmax(min(100%,17rem),1fr))] gap-3">
          {found.map((m) => (
            <li key={m.id}>
              <Link
                to="/members/$userId"
                params={{ userId: m.id }}
                className="scroll-row flex items-center gap-3 rounded-lg border border-border bg-card p-3 hover:bg-accent"
              >
                <UserAvatar name={m.name} src={m.avatarUrl} className="size-10" />
                <span className="grid min-w-0 flex-1 text-sm">
                  <ScrollText className="font-semibold">{m.name}</ScrollText>
                  <ScrollText className="text-xs text-muted-foreground">@{m.username}</ScrollText>
                </span>
                {m.role === 'viewer' ? null : <Badge variant="outline">{t(`roles.${m.role}`)}</Badge>}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </Page>
  )
}
