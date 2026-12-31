import { useQuery, useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { PencilIcon, PlusIcon, Trash2Icon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { fieldErrors, isApiError } from '@/api/client'
import { storeEvent } from '@/api/eventCache'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog, useGuildRuns, useInfo, useMeData } from '@/api/queries'
import type { EventWrite, GuildRun, Instance, Lockouts } from '@/api/types'
import { describeRRule, weekdayName } from '@/components/event/recurrenceText'
import { LootSelect } from '@/components/event/RunPickers'
import { ConfirmDialog } from '@/components/ui/alert-dialog'
import { Button } from '@/components/ui/button'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { Field } from '@/components/ui/field'
import { Input, NativeSelect } from '@/components/ui/input'
import { toast } from '@/components/ui/toast'
import { errorMessage } from '@/lib/errors'
import { WEEKDAYS, type Weekday } from '@/lib/recurrence'
import { formatDateMedium, formatTimeShort, timeZoneLabel, toWall, wallToIso, type FormatOptions } from '@/lib/time'
import { useNow } from '@/lib/useNow'
import { firstNight, movedNight, weeklySlot } from '@/lib/weekly'
import { clearOwnWrite, markOwnWrite } from '@/realtime/stores'

const MINUTE = 60_000

/** "Tue, Jan 5, 8 PM" */
const nightLabel = (ms: number, fmt: FormatOptions) => `${formatDateMedium(ms, fmt)}, ${formatTimeShort(ms, fmt)}`

/** The guild's default weekly runs to one raid. Officers set them up here; everyone else sees when they are. */
export function GuildRuns({ raid, lockouts, canManage, fmt }: { raid: Instance; lockouts: Lockouts | undefined; canManage: boolean; fmt: FormatOptions }) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const catalog = useCatalog()
  const { data, isError } = useGuildRuns()
  const [editing, setEditing] = useState<GuildRun | 'new' | null>(null)
  const [removing, setRemoving] = useState<GuildRun | null>(null)
  const runs = data?.runs.filter((r) => r.run.instanceId === raid.id) ?? []
  if (!runs.length && !canManage) return null
  // Whether a run could still have its first night this lockout. Other weekly runs to the raid don't count, they are other groups.
  const isFree = ({ run, next }: GuildRun) =>
    next.occurrence === run.startUtc &&
    !!lockouts &&
    !lockouts.runs.some((n) => n.guildRun && n.instanceId === raid.id && !runs.some((r) => r.run.id !== run.id && r.run.id === n.eventId))

  const remove = async ({ run, next }: GuildRun) => {
    markOwnWrite(run.id)
    try {
      await endpoints.deleteEvent(run.id, run.version, { scope: 'following', occurrence: next.occurrence })
      toast({ title: t('guildRuns.removed') })
    } catch (err) {
      toast.error(t('guildRuns.removeFailed'), errorMessage(err, t))
    } finally {
      clearOwnWrite(run.id)
      void qc.invalidateQueries({ queryKey: keys.lockoutsAll })
      void qc.invalidateQueries({ queryKey: keys.eventsAll })
    }
  }

  return (
    <section aria-labelledby={`weekly-${raid.id}`} className="grid gap-2 border-t border-border pt-3 text-sm">
      <div className="flex items-center justify-between gap-2">
        <h4 id={`weekly-${raid.id}`} className="text-xs font-semibold tracking-wide text-muted-foreground uppercase">
          {t('guildRuns.title')}
        </h4>
        {canManage ? (
          <Button variant="ghost" size="xs" onClick={() => setEditing('new')} aria-label={t('guildRuns.addFor', { name: raid.name })}>
            <PlusIcon aria-hidden />
            {t('guildRuns.add')}
          </Button>
        ) : null}
      </div>
      {isError ? <p role="alert">{t('guildRuns.loadFailed')}</p> : null}
      {data && !runs.length ? <p className="text-muted-foreground">{t('guildRuns.empty')}</p> : null}
      {runs.length ? (
        <ul className="grid gap-2">
          {runs.map((r) => {
            const { run, next } = r
            const loot = catalog.lootSystems.find((l) => l.id === run.lootSystem)?.name
            return (
              <li key={run.id} className="flex items-start justify-between gap-2" data-testid="guild-run">
                <div className="min-w-0">
                  <Link
                    to="/"
                    search={{ event: run.id, occurrence: next.occurrence ?? undefined }}
                    className="font-medium text-primary underline-offset-2 hover:underline"
                  >
                    {run.title}
                  </Link>
                  <p>{describeRRule(run.rrule, run.start.slice(0, 10), t)}</p>
                  <p className="text-xs text-muted-foreground tabular-nums">
                    {[t('guildRuns.next', { when: nightLabel(Date.parse(next.startUtc), fmt) }), loot, t('event.ownedBy', { name: run.owner.name })]
                      .filter(Boolean)
                      .join(' · ')}
                  </p>
                </div>
                {canManage ? (
                  <span className="flex shrink-0">
                    <Button variant="ghost" size="icon-sm" onClick={() => setEditing(r)} aria-label={t('guildRuns.editFor', { title: run.title })}>
                      <PencilIcon aria-hidden />
                    </Button>
                    <Button variant="ghost" size="icon-sm" onClick={() => setRemoving(r)} aria-label={t('guildRuns.removeFor', { title: run.title })}>
                      <Trash2Icon aria-hidden />
                    </Button>
                  </span>
                ) : null}
              </li>
            )
          })}
        </ul>
      ) : null}
      {editing ? (
        <GuildRunDialog
          raid={raid}
          current={editing === 'new' ? null : editing}
          free={editing !== 'new' && isFree(editing)}
          fmt={fmt}
          onClose={() => setEditing(null)}
        />
      ) : null}
      <ConfirmDialog
        open={!!removing}
        onOpenChange={(o) => !o && setRemoving(null)}
        title={t('guildRuns.removeTitle', { title: removing?.run.title })}
        description={t('guildRuns.removeBody', { when: removing ? nightLabel(Date.parse(removing.next.startUtc), fmt) : '' })}
        confirmLabel={t('guildRuns.remove')}
        destructive
        onConfirm={() => {
          if (removing) void remove(removing)
        }}
      />
    </section>
  )
}

function GuildRunDialog({
  raid,
  current,
  free,
  fmt,
  onClose,
}: {
  raid: Instance
  current: GuildRun | null
  free: boolean
  fmt: FormatOptions
  onClose: () => void
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const me = useMeData()
  const catalog = useCatalog()
  const { raidReset, instance } = useInfo()
  const users = useQuery({ queryKey: keys.users, queryFn: endpoints.users })
  const now = new Date(useNow()).getTime()
  const run = current?.run
  const tz = run?.timeZone ?? instance.defaultTimeZone
  // The night as the series has it, even if just that night was moved.
  const night = current ? Date.parse(current.next.occurrence ?? current.next.startUtc) : 0
  const sizes = catalog.runTypes.filter((r) => r.kind === raid.kind && raid.sizes.includes(r.size))
  const [initial] = useState(() => ({
    ...(run ? weeklySlot(night, tz) : { day: weeklySlot(Date.parse(raidReset.anchor), tz).day, time: '19:00' }),
    hours: String(run ? (Date.parse(run.endUtc) - Date.parse(run.startUtc)) / (60 * MINUTE) : (sizes[0]?.durationMinutes ?? 180) / 60),
    runType: run?.runType ?? sizes[0]?.id ?? 'raid-40',
    title: run && run.title !== catalog.autoTitle(run.runType, run.instanceId) ? run.title : '',
    lootSystem: run?.lootSystem ?? instance.defaultLootSystem,
    ownerId: run?.owner.id ?? me.user.id,
  }))
  const [v, setV] = useState(initial)
  const [errors, setErrors] = useState<Record<string, string>>({})
  const [busy, setBusy] = useState(false)
  const set = (patch: Partial<typeof v>) => setV((prev) => ({ ...prev, ...patch }))

  const length = Math.round(Number(v.hours) * 60) * MINUTE
  const valid = /^\d{2}:\d{2}$/.test(v.time) && length > 0 && length <= 24 * 60 * MINUTE
  const moved = v.day !== initial.day || v.time !== initial.time
  const firstStart = (now: number) => (!run ? firstNight(v.day, v.time, tz, now) : moved ? movedNight(night, v.day, v.time, tz, raidReset, now, free) : night)
  const leaders = (users.data?.users ?? []).filter((u) => u.active && !u.erased && u.role !== 'viewer')
  const leaderNow = run ? { id: run.owner.id, name: run.owner.name } : { id: me.user.id, name: me.user.name }

  const save = async () => {
    const start = firstStart(Date.now())
    const wall = (ms: number) => wallToIso(toWall(ms, tz))
    const times = { start: wall(start), end: wall(start + length) }
    setBusy(true)
    setErrors({})
    if (run) markOwnWrite(run.id)
    try {
      let saved
      if (run && current) {
        const body: Partial<EventWrite> = {}
        if (moved || v.hours !== initial.hours) Object.assign(body, times)
        for (const k of ['runType', 'title', 'lootSystem', 'ownerId'] as const) if (v[k] !== initial[k]) Object.assign(body, { [k]: v[k] })
        if (!Object.keys(body).length) return onClose()
        saved = await endpoints.updateEvent(run.id, run.version, body, { scope: 'following', occurrence: current.next.occurrence })
      } else {
        saved = await endpoints.createEvent({
          ...times,
          timeZone: tz,
          rrule: `FREQ=WEEKLY;BYDAY=${v.day}`,
          instanceId: raid.id,
          runType: v.runType,
          title: v.title,
          lootSystem: v.lootSystem,
          ownerId: v.ownerId,
          guildRun: true,
        })
      }
      markOwnWrite(saved.id, saved.version)
      storeEvent(qc, saved)
      void qc.invalidateQueries({ queryKey: keys.lockoutsAll })
      toast.success(t('guildRuns.saved'))
      onClose()
    } catch (err) {
      setErrors(fieldErrors(err))
      toast.error(t('guildRuns.saveFailed'), errorMessage(err, t))
      if (isApiError(err) && err.status === 409) {
        void qc.invalidateQueries({ queryKey: keys.lockoutsAll })
        onClose()
      }
    } finally {
      if (run) clearOwnWrite(run.id)
      setBusy(false)
    }
  }

  return (
    <Dialog open onOpenChange={(o) => !o && onClose()}>
      <DialogContent>
        <DialogHeader>
          <DialogTitle>{run ? t('guildRuns.editTitle', { name: raid.name }) : t('guildRuns.addFor', { name: raid.name })}</DialogTitle>
          <DialogDescription>{t('guildRuns.about')}</DialogDescription>
        </DialogHeader>
        <form
          noValidate
          className="grid gap-4"
          onSubmit={(e) => {
            e.preventDefault()
            if (valid && !busy) void save()
          }}
        >
          <div className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            <Field id="gr-day" label={t('guildRuns.day')} className="col-span-2 sm:col-span-1">
              <NativeSelect id="gr-day" value={v.day} onChange={(e) => set({ day: e.target.value as Weekday })}>
                {WEEKDAYS.map((d) => (
                  <option key={d} value={d}>
                    {weekdayName(d)}
                  </option>
                ))}
              </NativeSelect>
            </Field>
            <Field id="gr-time" label={t('event.fields.startTime')} error={errors.start}>
              <Input id="gr-time" type="time" className="tabular-nums" value={v.time} onChange={(e) => set({ time: e.target.value })} />
            </Field>
            <Field id="gr-hours" label={t('guildRuns.hours')} error={errors.end}>
              <Input id="gr-hours" type="number" min={0.5} max={24} step={0.5} value={v.hours} onChange={(e) => set({ hours: e.target.value })} />
            </Field>
          </div>
          <p className="-mt-2 text-xs text-muted-foreground tabular-nums">
            {tz === instance.defaultTimeZone ? t('event.inServerTime') : t('event.inOtherTime', { zone: timeZoneLabel(tz) })}{' '}
            {valid ? t(run ? 'guildRuns.appliesFrom' : 'guildRuns.firstNight', { when: nightLabel(firstStart(now), fmt) }) : null}
          </p>
          {sizes.length > 1 ? (
            <Field id="gr-type" label={t('event.fields.runType')}>
              <NativeSelect id="gr-type" value={v.runType} onChange={(e) => set({ runType: e.target.value as typeof v.runType })}>
                {sizes.map((s) => (
                  <option key={s.id} value={s.id}>
                    {s.name}
                  </option>
                ))}
              </NativeSelect>
            </Field>
          ) : null}
          <Field id="gr-loot" label={t('event.fields.lootSystem')} error={errors.lootSystem}>
            <LootSelect id="gr-loot" value={v.lootSystem} onChange={(lootSystem) => set({ lootSystem })} />
          </Field>
          <Field id="gr-owner" label={t('event.fields.owner')} error={errors.ownerId}>
            <NativeSelect id="gr-owner" value={v.ownerId} onChange={(e) => set({ ownerId: e.target.value })}>
              {leaders.some((u) => u.id === leaderNow.id) ? null : <option value={leaderNow.id}>{leaderNow.name}</option>}
              {leaders.map((u) => (
                <option key={u.id} value={u.id}>
                  {u.name}
                </option>
              ))}
            </NativeSelect>
          </Field>
          <Field id="gr-title" label={t('event.fields.title')} requirement="optional" error={errors.title}>
            <Input id="gr-title" autoComplete="off" maxLength={200} placeholder={raid.name} value={v.title} onChange={(e) => set({ title: e.target.value })} />
          </Field>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={onClose}>
              {t('common.cancel')}
            </Button>
            <Button type="submit" disabled={!valid || busy}>
              {t('common.save')}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  )
}
