import { zodResolver } from '@hookform/resolvers/zod'
import { useQueryClient } from '@tanstack/react-query'
import { ExternalLinkIcon, EyeIcon, GlobeIcon, PencilLineIcon } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Controller, useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { fieldErrors, isApiError } from '@/api/client'
import { storeEvent } from '@/api/eventCache'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog, useInfo } from '@/api/queries'
import type { CalEvent, EditScope, EventWrite, RunTypeId } from '@/api/types'
import { LazyMarkdown } from '@/components/LazyMarkdown'
import { UserAvatar } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import { describedBy, Field, RequirementMark } from '@/components/ui/field'
import { Input, Textarea } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Segmented } from '@/components/ui/segmented'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'
import { formatPlainDate, type FormatOptions } from '@/lib/time'
import { clearOwnWrite, markOwnWrite } from '@/realtime/stores'
import { ConflictDialog, type Conflict } from './ConflictDialog'
import {
  changedFields,
  endAfter,
  startMs,
  eventFormSchema,
  formFromDraft,
  formFromEvent,
  formToPayload,
  inTimeZone,
  needsSeriesScope,
  onlySheetChanged,
  wallMinutes,
  type Draft,
  type EventFormValues,
} from './formModel'
import { RecurrenceField } from './RecurrenceField'
import { InstanceHint } from './InstanceHint'
import { PlannedBossesField } from './PlannedBosses'
import { EntranceSelect, InstanceSelect, LootSelect, RunTypeSelect } from './RunPickers'
import type { ScopeAsk } from './ScopeDialog'
import { TagPicker } from './TagPicker'
import { DayNotice } from './DayNotice'
import { DiscordPostField } from './DiscordChannel'
import { TimeZoneChoice } from './TimeZoneChoice'

type FormMode = { kind: 'create'; draft: Draft } | { kind: 'edit'; event: CalEvent; occurrence: string | null }

export function EventForm({
  mode: modeProp,
  fmt,
  onDone,
  onDirtyChange,
  scopePrompt,
}: {
  mode: FormMode
  fmt: FormatOptions
  /** With the run as saved, or nothing when nothing was. */
  onDone: (saved?: CalEvent) => void
  onDirtyChange?: (dirty: boolean) => void
  scopePrompt?: ScopeAsk
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  // Edit against the version the form was opened on. Live updates re-render the
  // panel with newer data; following them would send the newer If-Match and
  // silently overwrite someone else's save instead of raising a conflict.
  const [mode] = useState(modeProp)
  const catalog = useCatalog()
  const { discordBot } = useInfo().instance
  const [initial] = useState(() => (mode.kind === 'create' ? formFromDraft(mode.draft) : formFromEvent(mode.event, catalog)))
  const [conflict, setConflict] = useState<Conflict | null>(null)
  const [conflictScope, setConflictScope] = useState<EditScope | undefined>(undefined)
  const [preview, setPreview] = useState(false)
  const [busy, setBusy] = useState(false)

  const form = useForm<EventFormValues>({ resolver: zodResolver(eventFormSchema), defaultValues: initial, mode: 'onTouched' })
  const { register, control, handleSubmit, setValue, setError, formState } = form
  const { errors, isDirty } = formState
  useEffect(() => {
    onDirtyChange?.(isDirty)
  }, [isDirty, onDirtyChange])

  const startDate = useWatch({ control, name: 'startDate' })
  const description = useWatch({ control, name: 'description' })
  const runType = useWatch({ control, name: 'runType' })
  const instanceId = useWatch({ control, name: 'instanceId' })
  const startTime = useWatch({ control, name: 'startTime' })
  const timeZone = useWatch({ control, name: 'timeZone' })
  const lootSystem = useWatch({ control, name: 'lootSystem' })
  const rrule = useWatch({ control, name: 'rrule' })
  const [discordHidden, discordChannelId] = useWatch({ control, name: ['discordHidden', 'discordChannelId'] })
  const instance = catalog.instance(instanceId)

  // What was planned for one destination means nothing at another.
  const chooseInstance = (id: string) => {
    setValue('instanceId', id, { shouldDirty: true })
    setValue('plannedBosses', [], { shouldDirty: true })
    setValue('entrance', '', { shouldDirty: true })
  }

  const setEnd = (minutes: number, start: { startDate: string; startTime: string }) => {
    const end = endAfter(start.startDate, start.startTime, minutes)
    if (!end) return
    setValue('endDate', end.endDate, { shouldDirty: true })
    setValue('endTime', end.endTime, { shouldDirty: true })
  }

  // A run type brings its usual length to new runs, and drops a destination that can't be run that way.
  const chooseType = (id: RunTypeId) => {
    setValue('runType', id, { shouldDirty: true })
    const v = form.getValues()
    if (!catalog.instancesFor(id).some((i) => i.id === v.instanceId)) chooseInstance('')
    if (mode.kind === 'create') setEnd(catalog.runType(id)?.durationMinutes ?? 60, v)
  }

  // Moving the start moves the end with it.
  const [length, setLength] = useState(() => wallMinutes(initial) ?? 60)
  const startChanged = () => setEnd(length, form.getValues())
  const endChanged = () => {
    const m = wallMinutes(form.getValues())
    if (m !== null && m > 0) setLength(m)
  }

  const changeZone = (zone: string) => {
    const next = inTimeZone(form.getValues(), zone)
    for (const k of Object.keys(next) as (keyof typeof next)[]) setValue(k, next[k], { shouldDirty: true })
  }

  const msg = (m?: string) => (m ? t(m) : undefined)

  const applyServerErrors = (err: unknown) => {
    const fe = fieldErrors(err)
    const map: Record<string, keyof EventFormValues> = { start: 'startDate', end: 'endDate' }
    for (const [k, v] of Object.entries(fe)) {
      const name = (map[k] ?? k) as keyof EventFormValues
      if (name in initial) setError(name, { type: 'server', message: v })
    }
  }

  const saveEdit = async (event: CalEvent, body: Partial<EventWrite>, version: number, scope?: EditScope, occurrence?: string | null) => {
    markOwnWrite(event.id)
    try {
      const updated = await endpoints.updateEvent(event.id, version, body, scope ? { scope, occurrence } : undefined)
      markOwnWrite(updated.id, updated.version)
      storeEvent(qc, updated)
      if (scope) void qc.invalidateQueries({ queryKey: keys.eventsAll })
      toast.success(t('event.saved'))
      setConflict(null)
      onDone(updated)
    } catch (err) {
      if (isApiError(err) && err.status === 409 && err.problem.current) {
        setConflictScope(scope)
        setConflict({ mine: body, current: err.problem.current })
      } else {
        applyServerErrors(err)
        toast.error(t('event.saveFailed'), errorMessage(err, t))
      }
    } finally {
      clearOwnWrite(event.id)
    }
  }

  const onSubmit = async (values: EventFormValues) => {
    const payload = formToPayload(values)
    const original = formToPayload(initial)
    setBusy(true)
    try {
      if (mode.kind === 'create') {
        const created = await endpoints.createEvent(payload)
        markOwnWrite(created.id, created.version)
        storeEvent(qc, created)
        toast.success(t('calendar.created', { title: created.title }))
        onDone(created)
        return
      }
      const diff = changedFields(original, payload)
      if (Object.keys(diff).length === 0) {
        onDone()
        return
      }
      const ev = mode.event
      let scope: EditScope | undefined
      if (mode.occurrence && onlySheetChanged(diff)) scope = 'this'
      else if ((ev.rrule || mode.occurrence) && scopePrompt) {
        const s = await scopePrompt('edit', { disableThis: needsSeriesScope(diff) })
        if (!s) return
        scope = s
      }
      await saveEdit(ev, diff, ev.version, scope, mode.occurrence)
    } catch (err) {
      applyServerErrors(err)
      toast.error(t('event.saveFailed'), errorMessage(err, t))
    } finally {
      setBusy(false)
    }
  }

  const submitLabel = mode.kind === 'create' ? t('calendar.schedule') : t('common.save')

  return (
    <form onSubmit={handleSubmit(onSubmit)} noValidate className="grid gap-5 pt-1" aria-label={submitLabel}>
      <p className="-mb-2 text-xs text-muted-foreground">
        <span aria-hidden className="font-semibold text-destructive">
          *
        </span>{' '}
        {t('common.required')}
      </p>

      <Field id="ev-type" label={t('event.fields.runType')} requirement="required" error={msg(errors.runType?.message)}>
        <RunTypeSelect id="ev-type" value={runType} onChange={chooseType} />
      </Field>

      <Field id="ev-instance" label={t('event.fields.instanceId')} error={msg(errors.instanceId?.message)}>
        <InstanceSelect id="ev-instance" runType={runType} value={instanceId} onChange={chooseInstance} aria-invalid={!!errors.instanceId} />
      </Field>
      {instance ? (
        <InstanceHint
          instance={instance}
          start={startMs({ startDate, startTime, timeZone })}
          eventId={mode.kind === 'edit' ? mode.event.id : undefined}
          fmt={fmt}
        />
      ) : null}
      {instance?.entrances.length ? (
        <Field id="ev-entrance" label={t('event.fields.entrance')} requirement="optional" error={msg(errors.entrance?.message)}>
          <Controller
            control={control}
            name="entrance"
            render={({ field }) => <EntranceSelect id="ev-entrance" instance={instance} value={field.value} onChange={field.onChange} />}
          />
        </Field>
      ) : null}
      {instance && instance.bosses.length > 1 ? (
        <Controller
          control={control}
          name="plannedBosses"
          render={({ field }) => <PlannedBossesField instance={instance} value={field.value} onChange={field.onChange} />}
        />
      ) : null}

      <Field id="ev-title" label={t('event.fields.title')} requirement="optional" error={msg(errors.title?.message)}>
        <Input
          id="ev-title"
          autoComplete="off"
          maxLength={200}
          placeholder={catalog.autoTitle(runType, instanceId)}
          aria-invalid={!!errors.title}
          aria-describedby={describedBy('ev-title', errors.title?.message)}
          {...register('title')}
        />
      </Field>

      <fieldset className="grid gap-3">
        <legend className="sr-only">{t('event.fields.when')}</legend>
        <div className="grid grid-cols-[1fr_auto] gap-2">
          <Field id="ev-start-date" label={t('event.fields.start')} requirement="required" error={msg(errors.startDate?.message)}>
            <Input id="ev-start-date" type="date" aria-invalid={!!errors.startDate} {...register('startDate', { onChange: startChanged })} />
          </Field>
          <Field id="ev-start-time" label={t('event.fields.startTime')} labelHidden error={msg(errors.startTime?.message)} className="self-end">
            <Input
              id="ev-start-time"
              type="time"
              className="w-32 tabular-nums"
              aria-invalid={!!errors.startTime}
              {...register('startTime', { onChange: startChanged })}
            />
          </Field>
        </div>
        <div className="grid grid-cols-[1fr_auto] gap-2">
          <Field id="ev-end-date" label={t('event.fields.end')} requirement="required" error={msg(errors.endDate?.message)}>
            <Input id="ev-end-date" type="date" min={startDate} aria-invalid={!!errors.endDate} {...register('endDate', { onChange: endChanged })} />
          </Field>
          <Field id="ev-end-time" label={t('event.fields.endTime')} labelHidden error={msg(errors.endTime?.message)} className="self-end">
            <Input
              id="ev-end-time"
              type="time"
              className="w-32 tabular-nums"
              aria-invalid={!!errors.endTime}
              {...register('endTime', { onChange: endChanged })}
            />
          </Field>
        </div>
        <TimeZoneChoice value={timeZone} start={startMs({ startDate, startTime, timeZone })} fmt={fmt} onChange={changeZone} />
        <DayNotice date={startDate} />
      </fieldset>

      <Field id="ev-rrule" label={t('event.fields.recurrence')} requirement="optional">
        <Controller
          control={control}
          name="rrule"
          render={({ field }) => (
            <RecurrenceField id="ev-rrule" value={field.value} onChange={field.onChange} startDate={startDate || new Date().toISOString().slice(0, 10)} />
          )}
        />
      </Field>

      <p className="flex items-start gap-2 rounded-md border border-border bg-muted px-3 py-2 text-xs text-muted-foreground">
        <GlobeIcon className="mt-0.5 size-3.5 shrink-0" aria-hidden />
        {t('event.publicNote')}
      </p>

      <Field id="ev-loot" label={t('event.fields.lootSystem')} requirement="optional" error={msg(errors.lootSystem?.message)}>
        <Controller
          control={control}
          name="lootSystem"
          render={({ field }) => <LootSelect id="ev-loot" value={field.value} onChange={field.onChange} invalid={!!errors.lootSystem} />}
        />
      </Field>

      {lootSystem === 'soft-reserve' || initial.softReserveUrl || errors.softReserveUrl ? (
        <Field
          id="ev-sheet"
          label={t('event.fields.softReserveUrl')}
          requirement="optional"
          error={msg(errors.softReserveUrl?.message)}
          hint={rrule && startDate ? t('event.sheetHintWeekly', { date: formatPlainDate(startDate) }) : t('event.sheetHint')}
        >
          <div className="flex flex-wrap gap-2">
            <Input
              id="ev-sheet"
              type="url"
              className="min-w-48 flex-1"
              maxLength={500}
              autoComplete="off"
              placeholder="https://softres.it/raid/…"
              aria-invalid={!!errors.softReserveUrl}
              aria-describedby={describedBy('ev-sheet', errors.softReserveUrl?.message, true)}
              {...register('softReserveUrl')}
            />
            {/* softres.it has no API, and its form can't be filled in from a link. It lists raids only. */}
            {runType.startsWith('raid') ? (
              <Button asChild variant="outline">
                <a href="https://softres.it/" target="_blank" rel="noopener noreferrer">
                  <ExternalLinkIcon aria-hidden />
                  {t('event.createSheet')}
                </a>
              </Button>
            ) : null}
          </div>
        </Field>
      ) : null}

      <Field id="ev-location" label={t('event.fields.location')} requirement="optional" error={msg(errors.location?.message)} hint={t('event.locationHint')}>
        <Input
          id="ev-location"
          maxLength={1000}
          autoComplete="off"
          aria-describedby={describedBy('ev-location', errors.location?.message, true)}
          {...register('location')}
        />
      </Field>

      <div className="grid gap-1.5">
        <div className="flex items-center justify-between">
          <div className="flex items-baseline gap-1.5">
            <Label htmlFor="ev-description">{t('event.fields.description')}</Label>
            <RequirementMark requirement="optional" />
          </div>
          <Button type="button" variant="ghost" size="xs" onClick={() => setPreview((p) => !p)} aria-pressed={preview}>
            {preview ? <PencilLineIcon aria-hidden /> : <EyeIcon aria-hidden />}
            {preview ? t('common.write') : t('common.preview')}
          </Button>
        </div>
        {preview ? (
          <div className="min-h-24 rounded-md border border-border p-3 text-sm">
            <LazyMarkdown source={description || t('common.nothingToPreview')} />
          </div>
        ) : (
          <Textarea
            id="ev-description"
            rows={5}
            maxLength={20000}
            placeholder={t('event.descriptionPlaceholder')}
            aria-invalid={!!errors.description}
            aria-describedby="ev-description-hint"
            {...register('description')}
          />
        )}
        <p id="ev-description-hint" className="text-xs text-muted-foreground">
          {errors.description ? <span className="text-destructive">{msg(errors.description.message)}</span> : t('event.markdownHint')}
        </p>
      </div>

      <div className="grid gap-1.5">
        <span id="ev-tags-label" className="text-sm font-medium">
          {t('event.fields.tags')}
        </span>
        <Controller
          control={control}
          name="tags"
          render={({ field }) => <TagPicker value={field.value} onChange={field.onChange} labelledBy="ev-tags-label" />}
        />
      </div>

      <div className="grid gap-1.5">
        <span className="text-sm font-medium" id="ev-status-label">
          {t('event.fields.status')}
        </span>
        <Controller
          control={control}
          name="status"
          render={({ field }) => (
            <Segmented
              value={field.value}
              onChange={field.onChange}
              label={t('event.fields.status')}
              options={[
                { value: 'confirmed', label: t('event.status.confirmed') },
                { value: 'tentative', label: t('event.status.tentative') },
              ]}
            />
          )}
        />
      </div>

      {discordBot ? (
        <DiscordPostField
          hidden={discordHidden}
          channel={discordChannelId}
          error={msg(errors.discordChannelId?.message)}
          onHiddenChange={(v) => setValue('discordHidden', v, { shouldDirty: true })}
          onChannelChange={(v) => setValue('discordChannelId', v, { shouldDirty: true })}
        />
      ) : null}

      {mode.kind !== 'create' ? (
        <p className="flex items-center gap-2 text-sm text-muted-foreground">
          <UserAvatar name={mode.event.owner.name} src={mode.event.owner.avatarUrl} className="size-5" />
          {t('event.ownedBy', { name: mode.event.owner.name })}
        </p>
      ) : null}

      <div className="sticky bottom-0 -mx-5 flex justify-end gap-2 border-t border-border bg-card px-5 py-3">
        <Button type="button" variant="outline" onClick={() => onDone()}>
          {t('common.cancel')}
        </Button>
        <Button type="submit" disabled={busy || formState.isSubmitting}>
          {submitLabel}
        </Button>
      </div>

      {mode.kind === 'edit' ? (
        <ConflictDialog
          key={conflict?.current.version ?? 0}
          conflict={conflict}
          fmt={fmt}
          pending={busy}
          onDiscard={() => {
            if (conflict) storeEvent(qc, conflict.current)
            setConflict(null)
            onDone()
          }}
          onApply={(fields) => {
            if (!conflict) return
            if (Object.keys(fields).length === 0) {
              storeEvent(qc, conflict.current)
              setConflict(null)
              onDone()
              return
            }
            setBusy(true)
            void saveEdit(mode.event, fields, conflict.current.version, conflictScope, mode.occurrence).finally(() => setBusy(false))
          }}
        />
      ) : null}
    </form>
  )
}
