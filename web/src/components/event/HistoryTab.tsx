import { HistoryIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useHistory } from '@/api/queries'
import { ActivityList } from '@/components/ActivityList'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'
import type { FormatOptions } from '@/lib/time'

/** What changed on a run. With a `limit`, older entries wait behind a button. */
export function HistoryTab({ eventId, fmt, limit }: { eventId: string; fmt: FormatOptions; limit?: number }) {
  const { t } = useTranslation()
  const [all, setAll] = useState(false)
  const { data, isPending, isError, refetch } = useHistory(eventId)
  if (isPending) return <Skeleton className="h-32 w-full" />
  if (isError)
    return (
      <div role="alert" className="text-sm">
        {t('history.loadFailed')}{' '}
        <Button variant="link" size="xs" onClick={() => void refetch()}>
          {t('common.retry')}
        </Button>
      </div>
    )
  if (!data.items.length)
    return (
      <div className="flex flex-col items-center gap-2 py-10 text-sm text-muted-foreground">
        <HistoryIcon className="size-6" aria-hidden />
        {t('history.empty')}
      </div>
    )
  const cut = limit !== undefined && !all && data.items.length > limit
  return (
    <>
      <ActivityList items={cut ? data.items.slice(0, limit) : data.items} fmt={fmt} />
      {cut ? (
        <Button variant="ghost" size="sm" className="mt-3" onClick={() => setAll(true)}>
          {t('history.showAll', { count: data.items.length })}
        </Button>
      ) : null}
    </>
  )
}
