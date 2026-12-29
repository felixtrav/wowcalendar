import { useId } from 'react'
import { useTranslation } from 'react-i18next'
import { Field } from '@/components/ui/field'
import { Input } from '@/components/ui/input'
import { MAX_FIRST_NAME, MAX_LAST_NAME, isNamePart, splitName } from '@/lib/roster'

/** A character's name while it is typed, in the two parts every character in Forever has. */
export type NameParts = ReturnType<typeof splitName>

export const joinName = (n: NameParts) => `${n.first.trim()} ${n.last.trim()}`.trim()
export const isFullName = (n: NameParts) => isNamePart(n.first.trim()) && isNamePart(n.last.trim())

export function NameFields({
  value,
  onChange,
  check,
}: {
  value: NameParts
  onChange: (name: NameParts) => void
  /** Point out what is missing. */ check: boolean
}) {
  const { t } = useTranslation()
  const uid = useId()
  const part = (key: keyof NameParts, label: string, error: string, max: number) => {
    const wrong = check && !isNamePart(value[key].trim())
    return (
      <Field id={`${uid}-${key}`} label={label} error={wrong ? error : undefined}>
        <Input
          id={`${uid}-${key}`}
          value={value[key]}
          maxLength={max}
          autoComplete="off"
          aria-invalid={wrong}
          onChange={(e) => onChange({ ...value, [key]: e.target.value })}
        />
      </Field>
    )
  }
  return (
    <div className="grid grid-cols-2 items-start gap-3">
      {part('first', t('roster.firstName'), t('validation.firstName'), MAX_FIRST_NAME)}
      {part('last', t('roster.lastName'), t('validation.lastName'), MAX_LAST_NAME)}
    </div>
  )
}
