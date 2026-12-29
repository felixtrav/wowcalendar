import { useQueryClient } from '@tanstack/react-query'
import { useId, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { fieldErrors } from '@/api/client'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import type { AdminUser } from '@/api/types'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'

type Values = { username: string; current: string; password: string }

/** The fields of an admin login. Problems the server finds show next to them. */
function LoginForm({
  fields,
  submitLabel,
  onSubmit,
  actions,
}: {
  fields: (keyof Values)[]
  submitLabel: string
  onSubmit: (v: Values) => Promise<void>
  actions?: ReactNode
}) {
  const { t } = useTranslation()
  const uid = useId()
  const [values, setValues] = useState<Values>({ username: '', current: '', password: '' })
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const labels = {
    username: t('adminLogin.username'),
    current: t('adminLogin.current'),
    password: t(fields.includes('username') ? 'adminLogin.password' : 'adminLogin.newPassword'),
  }
  const complete = { username: 'off', current: 'current-password', password: 'new-password' }
  const submit = async () => {
    setBusy(true)
    setErrors({})
    try {
      await onSubmit(values)
      setValues({ username: '', current: '', password: '' })
    } catch (err) {
      const fe = fieldErrors(err)
      setErrors(fe)
      if (!fields.some((f) => fe[f])) toast.error(t('adminLogin.failed'), errorMessage(err, t))
    } finally {
      setBusy(false)
    }
  }
  return (
    <form
      noValidate
      className="grid gap-4"
      onSubmit={(e) => {
        e.preventDefault()
        void submit()
      }}
    >
      {fields.map((f) => (
        <Field key={f} id={`${uid}-${f}`} label={labels[f]} error={errors[f]} hint={f === 'password' ? t('adminLogin.passwordHint') : undefined}>
          <Input
            id={`${uid}-${f}`}
            type={f === 'username' ? 'text' : 'password'}
            autoComplete={complete[f]}
            autoCapitalize="none"
            aria-invalid={!!errors[f]}
            value={values[f]}
            onChange={(e) => setValues((v) => ({ ...v, [f]: e.target.value }))}
          />
        </Field>
      ))}
      <DialogFooter>
        {actions}
        <Button type="submit" disabled={busy || fields.some((f) => !values[f])}>
          {submitLabel}
        </Button>
      </DialogFooter>
    </form>
  )
}

/** Adds an admin login, or gives an existing one a new password. */
export function AdminLoginDialog({ user, onClose }: { user: AdminUser | null; onClose: () => void }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{user ? t('adminLogin.resetTitle', { name: user.name }) : t('adminLogin.add')}</DialogTitle>
          <DialogDescription>{t(user ? 'adminLogin.resetBody' : 'adminLogin.addBody')}</DialogDescription>
        </DialogHeader>
        <LoginForm
          fields={user ? ['password'] : ['username', 'password']}
          submitLabel={t(user ? 'adminLogin.setPassword' : 'adminLogin.add')}
          onSubmit={async ({ username, password }) => {
            if (user) await endpoints.setPassword(user.id, { password })
            else await endpoints.createAdminLogin({ username, password })
            void qc.invalidateQueries({ queryKey: keys.users })
            toast.success(t(user ? 'adminLogin.passwordChanged' : 'adminLogin.added'))
            onClose()
          }}
          actions={
            <Button variant="outline" onClick={onClose}>
              {t('common.cancel')}
            </Button>
          }
        />
      </DialogContent>
    </Dialog>
  )
}

/** An admin login changes its own password in the preferences. */
export function OwnPassword({ userId }: { userId: string }) {
  const { t } = useTranslation()
  return (
    <LoginForm
      fields={['current', 'password']}
      submitLabel={t('adminLogin.setPassword')}
      onSubmit={async ({ current, password }) => {
        await endpoints.setPassword(userId, { current, password })
        toast.success(t('adminLogin.passwordChanged'))
      }}
    />
  )
}
