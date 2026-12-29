import { useQueryClient } from '@tanstack/react-query'
import { ShieldCheckIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { fieldErrors, isApiError } from '@/api/client'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useInfo } from '@/api/queries'
import { Button } from '@/components/ui/button'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { errorMessage } from '@/lib/errors'

/** Sign in without Discord. While the calendar has no admin at all, this creates the first one instead. */
export function AdminLoginPage() {
  const { t } = useTranslation()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const qc = useQueryClient()
  const setup = useInfo().needsAdmin
  const [again, setAgain] = useState('')
  const [error, setError] = useState('')
  const [fields, setFields] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const submit = async () => {
    setError('')
    setFields({})
    if (setup && password !== again) {
      setFields({ again: t('adminLogin.mismatch') })
      return
    }
    setBusy(true)
    try {
      if (setup) await endpoints.setup({ username, password })
      await endpoints.adminLogin({ username, password })
      // A fresh page, so nothing of an earlier session stays in memory.
      window.location.assign('/')
    } catch (err) {
      const fe = fieldErrors(err)
      setFields(fe)
      if (setup) {
        // Someone else may have been first; the page then turns into the sign-in.
        void qc.invalidateQueries({ queryKey: keys.info })
        setAgain('')
      }
      if (!fe.username && !fe.password) setError(isApiError(err) && err.status === 401 ? t('adminLogin.wrong') : errorMessage(err, t))
      setPassword('')
      setBusy(false)
    }
  }
  return (
    <div className="flex h-full items-center justify-center p-6">
      <form
        className="wc-frame grid w-full max-w-sm gap-4 rounded-lg bg-card p-6"
        aria-labelledby="admin-login-title"
        onSubmit={(e) => {
          e.preventDefault()
          void submit()
        }}
      >
        <div className="grid justify-items-center gap-2 text-center">
          <ShieldCheckIcon className="size-7 text-primary" aria-hidden />
          <h1 id="admin-login-title" className="text-lg font-bold">
            {t(setup ? 'adminLogin.setupTitle' : 'adminLogin.title')}
          </h1>
          <p className="text-sm text-muted-foreground">{t(setup ? 'adminLogin.setupBody' : 'adminLogin.body')}</p>
        </div>
        <Field id="admin-username" label={t('adminLogin.username')} error={fields.username}>
          <Input
            id="admin-username"
            autoComplete="username"
            autoCapitalize="none"
            spellCheck={false}
            required
            maxLength={32}
            value={username}
            onChange={(e) => setUsername(e.target.value)}
          />
        </Field>
        <Field id="admin-password" label={t('adminLogin.password')} error={fields.password} hint={setup ? t('adminLogin.passwordHint') : undefined}>
          <Input
            id="admin-password"
            type="password"
            autoComplete={setup ? 'new-password' : 'current-password'}
            required
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        </Field>
        {setup ? (
          <Field id="admin-again" label={t('adminLogin.again')} error={fields.again}>
            <Input id="admin-again" type="password" autoComplete="new-password" required value={again} onChange={(e) => setAgain(e.target.value)} />
          </Field>
        ) : null}
        {error ? (
          <p role="alert" className="text-sm font-medium text-destructive">
            {error}
          </p>
        ) : null}
        <Button type="submit" disabled={busy}>
          {t(setup ? 'adminLogin.setupSubmit' : 'adminLogin.submit')}
        </Button>
      </form>
    </div>
  )
}
