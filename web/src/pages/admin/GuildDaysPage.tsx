import { useQueryClient } from '@tanstack/react-query'
import { FlagIcon, PencilIcon, Trash2Icon } from 'lucide-react'
import { useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useGuildDays } from '@/api/queries'
import type { GuildDay, GuildDayWrite } from '@/api/types'
import { EmptyState, LoadError, Page, PageHeader } from '@/components/layout/PageHeader'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Field } from '@/components/ui/field'
import { Input, Textarea } from '@/components/ui/input'
import { Skeleton } from '@/components/ui/skeleton'
import { toast } from '@/components/ui/toast'
import { dayRange } from '@/lib/days'
import { errorMessage } from '@/lib/errors'

const EMPTY: GuildDayWrite = { title: '', note: '', start: '', end: '', yearly: false }

/** Officers mark whole days here: breaks, anniversaries, real-world holidays. */
export function GuildDaysPage() {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const { data, isPending, isError, refetch } = useGuildDays()
  const days = data?.guildDays ?? []
  const [form, setForm] = useState(EMPTY)
  const [editing, setEditing] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [deleting, setDeleting] = useState<GuildDay | null>(null)
  const titleRef = useRef<HTMLInputElement>(null)

  const set = (patch: Partial<GuildDayWrite>) => setForm((f) => ({ ...f, ...patch }))
  const reset = () => {
    setForm(EMPTY)
    setEditing(null)
  }

  const save = async () => {
    const body = { ...form, title: form.title.trim(), note: form.note.trim(), end: form.end || form.start }
    setBusy(true)
    try {
      if (editing) await endpoints.updateGuildDay(editing, body)
      else await endpoints.createGuildDay(body)
      await qc.invalidateQueries({ queryKey: keys.guildDays })
      toast.success(t('days.saved', { title: body.title }))
      reset()
    } catch (err) {
      toast.error(t('days.saveFailed'), errorMessage(err, t))
    } finally {
      setBusy(false)
    }
  }

  const remove = async (day: GuildDay) => {
    try {
      await endpoints.deleteGuildDay(day.id)
      if (editing === day.id) reset()
      await qc.invalidateQueries({ queryKey: keys.guildDays })
      toast({ title: t('days.deleted', { title: day.title }) })
    } catch (err) {
      toast.error(t('days.deleteFailed'), errorMessage(err, t))
    }
  }

  return (
    <Page>
      <PageHeader title={t('days.title')} description={t('days.description')} />
      <form
        className="mb-6 grid gap-4 rounded-xl border border-border bg-card p-4"
        aria-labelledby="day-form-title"
        onSubmit={(e) => {
          e.preventDefault()
          void save()
        }}
      >
        <h2 id="day-form-title" className="text-sm font-semibold">
          {t(editing ? 'days.edit' : 'days.new')}
        </h2>
        <Field id="day-title" label={t('days.name')} requirement="required">
          <Input
            ref={titleRef}
            id="day-title"
            required
            maxLength={80}
            autoComplete="off"
            value={form.title}
            placeholder={t('days.namePlaceholder')}
            onChange={(e) => set({ title: e.target.value })}
          />
        </Field>
        <div className="grid items-start gap-4 sm:grid-cols-2">
          <Field id="day-start" label={t('days.first')} requirement="required">
            <Input
              id="day-start"
              type="date"
              required
              value={form.start}
              onChange={(e) => {
                const start = e.target.value
                setForm((f) => ({ ...f, start, end: f.end && f.end < start ? start : f.end }))
              }}
            />
          </Field>
          <Field id="day-end" label={t('days.last')} requirement="optional" hint={t('days.lastHint')}>
            <Input id="day-end" type="date" min={form.start} value={form.end} aria-describedby="day-end-hint" onChange={(e) => set({ end: e.target.value })} />
          </Field>
        </div>
        <Field id="day-note" label={t('days.note')} requirement="optional" hint={t('days.noteHint')}>
          <Textarea id="day-note" rows={2} maxLength={500} value={form.note} aria-describedby="day-note-hint" onChange={(e) => set({ note: e.target.value })} />
        </Field>
        <div className="flex items-center gap-2 text-sm">
          <Checkbox id="day-yearly" checked={form.yearly} onCheckedChange={(v) => set({ yearly: v === true })} />
          <label htmlFor="day-yearly">{t('days.yearly')}</label>
        </div>
        <div className="flex gap-2">
          <Button type="submit" size="sm" disabled={busy || !form.title.trim() || !form.start}>
            {t(editing ? 'common.save' : 'days.add')}
          </Button>
          {editing ? (
            <Button type="button" size="sm" variant="ghost" onClick={reset}>
              {t('common.cancel')}
            </Button>
          ) : null}
        </div>
      </form>

      {isPending ? (
        <Skeleton className="h-40" />
      ) : isError ? (
        <LoadError onRetry={() => void refetch()} />
      ) : days.length === 0 ? (
        <EmptyState icon={<FlagIcon />} title={t('days.empty')} body={t('days.emptyBody')} />
      ) : (
        <ul className="divide-y divide-border rounded-xl border border-border bg-card" aria-label={t('days.title')}>
          {days.map((d) => (
            <li key={d.id} className="flex items-start gap-3 px-4 py-3">
              <div className="min-w-0 flex-1">
                <p className="font-medium break-words">{d.title}</p>
                <p className="text-sm text-muted-foreground tabular-nums">
                  {dayRange(d)}
                  {d.yearly ? ` · ${t('days.everyYear')}` : null}
                </p>
                {d.note ? <p className="mt-1 text-sm break-words whitespace-pre-wrap">{d.note}</p> : null}
              </div>
              <Button
                variant="ghost"
                size="icon-xs"
                aria-label={t('days.editDay', { title: d.title })}
                onClick={() => {
                  setEditing(d.id)
                  setForm({ title: d.title, note: d.note, start: d.start, end: d.end, yearly: d.yearly })
                  titleRef.current?.focus()
                }}
              >
                <PencilIcon />
              </Button>
              <Button
                variant="ghost"
                size="icon-xs"
                className="hover:text-destructive"
                aria-label={t('days.deleteDay', { title: d.title })}
                onClick={() => setDeleting(d)}
              >
                <Trash2Icon />
              </Button>
            </li>
          ))}
        </ul>
      )}
      <ConfirmDialog
        open={!!deleting}
        onOpenChange={(o) => !o && setDeleting(null)}
        title={t('days.deleteTitle', { title: deleting?.title })}
        description={t('days.deleteBody')}
        confirmLabel={t('common.delete')}
        destructive
        onConfirm={() => deleting && void remove(deleting)}
      />
    </Page>
  )
}
