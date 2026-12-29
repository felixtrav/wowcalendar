import { UsersIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { useMeData, useRoster } from '@/api/queries'
import { Button } from '@/components/ui/button'

/** The way to the roster from a run's details: how full it is and where you stand. */
export function SignupCard({ eventId, occurrence, onOpen }: { eventId: string; occurrence: string | null; onOpen: () => void }) {
  const { t } = useTranslation()
  const me = useMeData()
  const { data } = useRoster(eventId, occurrence)
  const mine = data?.signups.find((s) => s.user.id === me.user.id)
  return (
    <div className="flex items-center gap-3 rounded-lg bg-background px-4 py-3.5">
      <UsersIcon className="size-5 shrink-0 text-primary" aria-hidden />
      <div className="min-w-0 flex-1 text-sm">
        <p className="font-semibold tabular-nums">{data ? t('roster.spots', { filled: data.filled, size: data.size }) : t('common.loading')}</p>
        <p className="text-muted-foreground">
          {mine
            ? mine.standby
              ? t('roster.youAreStandby')
              : t('roster.mine', { status: t(`roster.status.${mine.status}`) })
            : data?.open === false
              ? t('roster.closed')
              : t('roster.notAnswered')}
        </p>
      </div>
      <Button size="sm" variant={mine || data?.open === false ? 'outline' : 'default'} onClick={onOpen}>
        {t(mine || data?.open === false ? 'roster.view' : 'roster.signUp')}
      </Button>
    </div>
  )
}
