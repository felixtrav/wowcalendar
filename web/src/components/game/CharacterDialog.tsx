import { useQueryClient } from '@tanstack/react-query'
import { Trash2Icon } from 'lucide-react'
import { useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog } from '@/api/queries'
import { CLASSES, type Character, type CharacterClass, type Characters } from '@/api/types'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Field, RequirementMark } from '@/components/ui/field'
import { NativeSelect } from '@/components/ui/input'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'
import { splitName } from '@/lib/roster'
import { specOf } from '@/lib/specs'
import { NameFields, isFullName, joinName } from './NameFields'
import { ProfessionPicker } from './ProfessionPicker'
import { SpecPicker } from './Spec'

/** Runs a change to the member's characters and shows the list the server answers with. */
function useCharacterWrite() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const [busy, setBusy] = useState(false)
  const run = async (job: () => Promise<Characters>) => {
    setBusy(true)
    try {
      qc.setQueryData<Characters>(keys.characters, await job())
      return true
    } catch (err) {
      toast.error(t('characters.saveFailed'), errorMessage(err, t))
      return false
    } finally {
      setBusy(false)
    }
  }
  return { busy, run }
}

/** Everything there is to set up about a character, or a new one to add by hand. Nothing changes until it is saved. */
export function CharacterDialog({ character: c, onClose }: { character?: Character; onClose: () => void }) {
  const { t } = useTranslation()
  const uid = useId()
  const { instances } = useCatalog()
  const { busy, run } = useCharacterWrite()
  const [name, setName] = useState(splitName(c?.name ?? ''))
  // Battle.net decides the names of characters it knows, unless it left the last name out.
  const renames = !c || c.source === 'manual' || !splitName(c.name).last
  const [cls, setCls] = useState<CharacterClass | ''>(c?.class ?? '')
  const [spec, setSpec] = useState(c?.spec ?? '')
  const [offSpec, setOffSpec] = useState(c?.offSpec ?? '')
  const [access, setAccess] = useState(c?.access ?? [])
  const [professions, setProfessions] = useState(c?.professions ?? [])
  const [main, setMain] = useState(c?.main ?? false)
  const [confirm, setConfirm] = useState(false)
  const [errors, setErrors] = useState<{ name?: boolean; cls?: string; spec?: string }>({})

  const submit = async () => {
    const errs = {
      name: renames && !isFullName(name),
      cls: cls ? undefined : t('validation.classRequired'),
      spec: !cls || specOf(cls, spec) ? undefined : t('validation.specRequired'),
    }
    setErrors(errs)
    if (errs.name || !cls || errs.spec) return
    const setup = { spec, offSpec, access, professions }
    const ok = await run(() =>
      c
        ? endpoints.updateCharacter(c.id, { ...setup, ...(renames ? { name: joinName(name) } : {}), ...(main && !c.main ? { main } : {}) })
        : endpoints.addCharacter({ name: joinName(name), class: cls, ...setup }),
    )
    if (ok) onClose()
  }

  return (
    <Dialog open onOpenChange={(open) => !open && onClose()}>
      <DialogContent aria-describedby={undefined}>
        <DialogHeader>
          <DialogTitle>{c ? c.name : t('characters.addTitle')}</DialogTitle>
        </DialogHeader>
        <form
          noValidate
          className="grid gap-5"
          onSubmit={(e) => {
            e.preventDefault()
            void submit()
          }}
        >
          {renames ? <NameFields value={name} onChange={setName} check={!!errors.name} /> : null}
          {!c ? (
            <Field id={`${uid}-class`} label={t('roster.class')} error={errors.cls}>
              <NativeSelect
                id={`${uid}-class`}
                value={cls}
                aria-invalid={!!errors.cls}
                onChange={(e) => {
                  setCls(e.target.value as CharacterClass | '')
                  setSpec('')
                  setOffSpec('')
                }}
              >
                <option value="">{t('roster.chooseClass')}</option>
                {CLASSES.map((x) => (
                  <option key={x} value={x}>
                    {t(`game.classes.${x}`)}
                  </option>
                ))}
              </NativeSelect>
            </Field>
          ) : null}
          {cls ? (
            <>
              <div className="grid gap-2">
                <h3 className="text-sm leading-none font-medium">{t('characters.mainSpec')}</h3>
                <SpecPicker
                  cls={cls}
                  value={spec}
                  label={t('characters.mainSpec')}
                  invalid={!!errors.spec}
                  onChange={(next) => {
                    // Choosing the off spec as the main one swaps them.
                    if (next === offSpec) setOffSpec(spec)
                    setSpec(next)
                  }}
                />
                {errors.spec ? (
                  <p role="alert" className="text-xs text-destructive">
                    {errors.spec}
                  </p>
                ) : null}
              </div>
              <div className="grid gap-2">
                <h3 className="text-sm leading-none font-medium">
                  {t('characters.offSpec')} <RequirementMark requirement="optional" />
                </h3>
                <SpecPicker cls={cls} value={offSpec} label={t('characters.offSpec')} except={spec} optional onChange={setOffSpec} />
              </div>
            </>
          ) : null}
          <fieldset className="grid gap-2.5 text-sm">
            <legend className="mb-2.5 leading-none font-medium">{t('characters.access')}</legend>
            {instances
              .filter((i) => i.accessItem)
              .map((i) => (
                <div key={i.id} className="flex items-center gap-2">
                  <Checkbox
                    id={`${uid}-${i.id}`}
                    checked={access.includes(i.id)}
                    onCheckedChange={(v) => setAccess(v === true ? [...access, i.id] : access.filter((x) => x !== i.id))}
                  />
                  <label htmlFor={`${uid}-${i.id}`}>
                    {i.accessItem} <span className="text-muted-foreground">· {i.name}</span>
                  </label>
                </div>
              ))}
          </fieldset>
          <ProfessionPicker value={professions} onChange={setProfessions} />
          {c && !c.main ? (
            <div className="flex items-center gap-2 border-t border-border pt-4 text-sm">
              <Checkbox id={`${uid}-main`} checked={main} onCheckedChange={(v) => setMain(v === true)} />
              <label htmlFor={`${uid}-main`}>{t('characters.makeMain')}</label>
            </div>
          ) : null}
          <DialogFooter>
            {c ? (
              <Button variant="ghost" className="sm:me-auto" disabled={busy} onClick={() => setConfirm(true)}>
                <Trash2Icon aria-hidden />
                {t('characters.remove')}
              </Button>
            ) : null}
            <Button variant="outline" onClick={onClose}>
              {t('common.cancel')}
            </Button>
            <Button type="submit" disabled={busy}>
              {t('common.save')}
            </Button>
          </DialogFooter>
        </form>
        {c ? (
          <ConfirmDialog
            open={confirm}
            onOpenChange={setConfirm}
            title={t('characters.removeTitle', { name: c.name })}
            description={t('characters.removeBody')}
            confirmLabel={t('characters.remove')}
            destructive
            onConfirm={() => void run(() => endpoints.deleteCharacter(c.id)).then((ok) => ok && onClose())}
          />
        ) : null}
      </DialogContent>
    </Dialog>
  )
}
