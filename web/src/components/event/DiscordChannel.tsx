import { useQuery } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { Checkbox } from '@/components/ui/checkbox'
import { Field } from '@/components/ui/field'
import { NativeSelect } from '@/components/ui/input'
import { Label } from '@/components/ui/label'

/** Where the bot can post. Raid leaders and officers only. */
export function useDiscordBot() {
  return useQuery({ queryKey: keys.discordBot, queryFn: endpoints.discordBot, staleTime: 30_000, retry: false })
}

export function DiscordChannelSelect({
  id,
  value,
  onChange,
  empty,
  invalid,
}: {
  id: string
  value: string
  onChange: (channel: string) => void
  /** What choosing no channel means. */
  empty: string
  invalid?: boolean
}) {
  const { t } = useTranslation()
  const { data, isPending } = useDiscordBot()
  const channels = data?.channels ?? []
  const groups = [...new Set(channels.map((c) => c.category))]
  const options = (category: string) =>
    channels
      .filter((c) => c.category === category)
      .map((c) => (
        <option key={c.id} value={c.id}>
          #{c.name}
        </option>
      ))
  return (
    <NativeSelect id={id} value={value} disabled={isPending} aria-invalid={invalid} onChange={(e) => onChange(e.target.value)}>
      <option value="">{empty}</option>
      {value && !channels.some((c) => c.id === value) ? <option value={value}>{isPending ? '…' : t('event.channelUnavailable')}</option> : null}
      {groups.map((g) =>
        g ? (
          <optgroup key={g} label={g}>
            {options(g)}
          </optgroup>
        ) : (
          options(g)
        ),
      )}
    </NativeSelect>
  )
}

/** Whether and where the bot posts a run. */
export function DiscordPostField({
  hidden,
  channel,
  error,
  onHiddenChange,
  onChannelChange,
}: {
  hidden: boolean
  channel: string
  error?: string
  onHiddenChange: (hidden: boolean) => void
  onChannelChange: (channel: string) => void
}) {
  const { t } = useTranslation()
  const { data } = useDiscordBot()
  const usual = data?.channels.find((c) => c.id === data.defaultChannel)
  return (
    <div className="grid gap-3">
      <div className="flex items-center gap-2">
        <Checkbox id="ev-discord" checked={!hidden} onCheckedChange={(v) => onHiddenChange(v !== true)} />
        <Label htmlFor="ev-discord">{t('event.postOnDiscord')}</Label>
      </div>
      {hidden ? null : (
        <Field id="ev-channel" label={t('event.fields.discordChannelId')} error={error}>
          <DiscordChannelSelect
            id="ev-channel"
            value={channel}
            onChange={onChannelChange}
            empty={usual ? t('event.usualChannel', { name: `#${usual.name}` }) : t('event.noUsualChannel')}
            invalid={!!error}
          />
        </Field>
      )}
    </div>
  )
}

export function DiscordChannelName({ id }: { id: string }) {
  const { data } = useDiscordBot()
  const name = data?.channels.find((c) => c.id === id)?.name
  return <span>{name ? `#${name}` : id}</span>
}
