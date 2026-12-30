import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import type { Profession } from '@/api/types'
import { Checkbox } from '@/components/ui/checkbox'
import { NativeSelect } from '@/components/ui/input'
import { MAX_PROFESSIONS, PROFESSIONS } from '@/lib/professions'
import { GameIcon } from './Spec'

/** Two professions at most, as in the game, and what they are specialized in. */
export function ProfessionPicker({ value, onChange }: { value: Profession[]; onChange: (professions: Profession[]) => void }) {
  const { t } = useTranslation()
  const uid = useId()
  const full = value.length >= MAX_PROFESSIONS
  const chosen = (id: string) => value.find((v) => v.id === id)
  const special = PROFESSIONS.filter((p) => p.specializations && chosen(p.id))
  return (
    <fieldset className="grid gap-3 text-sm">
      <legend className="mb-2.5 leading-none font-medium">
        {t('characters.professions')} <span className="text-xs font-normal text-muted-foreground">{t('characters.professionsHint')}</span>
      </legend>
      <div className="grid grid-cols-[1fr_1.2fr] gap-x-2 gap-y-2.5 sm:grid-cols-[1fr_1fr_1.15fr]">
        {PROFESSIONS.map((p) => {
          const on = !!chosen(p.id)
          return (
            <div key={p.id} className="flex items-center gap-2">
              <Checkbox
                id={`${uid}-${p.id}`}
                checked={on}
                disabled={full && !on}
                onCheckedChange={(v) => onChange(v === true ? [...value, { id: p.id }] : value.filter((x) => x.id !== p.id))}
              />
              <label htmlFor={`${uid}-${p.id}`} className={`flex min-w-0 items-center gap-1.5 ${full && !on ? 'opacity-50' : ''}`}>
                <GameIcon path={p.icon} picture={`professions/${p.id}`} className="text-primary" />
                <span className="truncate">{t(`game.professions.${p.id}`)}</span>
              </label>
            </div>
          )
        })}
      </div>
      {special.length ? (
        <div className="grid gap-3 sm:grid-cols-2">
          {special.map((p) => (
            <div key={p.id} className="grid gap-1.5">
              <label htmlFor={`${uid}-${p.id}-special`} className="text-xs text-muted-foreground">
                {t('characters.specialization', { profession: t(`game.professions.${p.id}`) })}
              </label>
              <NativeSelect
                id={`${uid}-${p.id}-special`}
                value={chosen(p.id)?.specialization ?? ''}
                onChange={(e) => onChange(value.map((v) => (v.id === p.id ? { id: p.id, specialization: e.target.value || undefined } : v)))}
              >
                <option value="">{t('characters.none')}</option>
                {p.specializations?.map((s) => (
                  <option key={s} value={s}>
                    {t(`game.specializations.${s}`)}
                  </option>
                ))}
              </NativeSelect>
            </div>
          ))}
        </div>
      ) : null}
    </fieldset>
  )
}
