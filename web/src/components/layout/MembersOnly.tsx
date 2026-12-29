import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { useMe } from '@/api/queries'
import { SignInCard } from './SignIn'

/** Pages behind sign-in ask visitors to sign in instead of sending them to Discord unasked. */
export function MembersOnly({ children }: { children: ReactNode }) {
  const { t } = useTranslation()
  const { data: me } = useMe()
  if (me) return <>{children}</>
  return (
    <div className="flex h-full items-center justify-center p-6">
      <div className="w-full max-w-md">
        <SignInCard title={t('auth.pageTitle')} body={t('auth.pageBody')} />
      </div>
    </div>
  )
}
