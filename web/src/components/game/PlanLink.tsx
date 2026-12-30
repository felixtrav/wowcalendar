import { Link } from '@tanstack/react-router'
import { CalendarPlusIcon } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import type { Instance } from '@/api/types'
import { buttonVariants } from '@/components/ui/button'

/** Starts a new run to a dungeon or raid. */
export function PlanLink({ instance }: { instance: Instance }) {
  const { t } = useTranslation()
  return (
    <Link
      to="/"
      search={{ plan: instance.id }}
      className={buttonVariants({ variant: 'ghost', size: 'xs' })}
      aria-label={t('raids.planFor', { name: instance.name })}
    >
      <CalendarPlusIcon aria-hidden />
      {t('raids.plan')}
    </Link>
  )
}
