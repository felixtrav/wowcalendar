import { Link, useSearch } from '@tanstack/react-router'
import { ArrowRightIcon, CalendarCheckIcon, CalendarOffIcon, HourglassIcon, KeyRoundIcon } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useCatalog, useInfo, useLockouts } from '@/api/queries'
import type { Instance, Lockouts } from '@/api/types'
import { BossKeyLegend, BossList } from '@/components/game/BossList'
import { GuildRuns } from '@/components/game/GuildRuns'
import { PlanLink } from '@/components/game/PlanLink'
import { LoadError, Page, PageHeader } from '@/components/layout/PageHeader'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { Input, NativeSelect } from '@/components/ui/input'
import { addStrings } from '@/i18n'
import strings from '@/i18n/raid.json'
import { filterDungeons, NO_FILTER, type DungeonFilter } from '@/lib/dungeons'
import { guildNight, lockoutAt, requiredBosses, savedCharacters, timeLeft } from '@/lib/lockout'
import { formatDateTime, toUtcString, type FormatOptions } from '@/lib/time'
import { useNow } from '@/lib/useNow'
import { useViewer } from '@/lib/useViewer'
import { cn } from '@/lib/utils'

addStrings(strings)

/** The game's dungeons and raids, and how far the guild is in this week's raids. */
export function RaidsPage() {
  const { t } = useTranslation()
  const { me, fmt } = useViewer()
  const { instances } = useCatalog()
  const now = new Date(useNow()).getTime()
  const week = lockoutAt(useInfo().raidReset, now)
  const lockouts = useLockouts(toUtcString(week.start), !!me)
  const canPlan = !!me?.permissions.createEvent
  const raids = instances.filter((i) => i.kind === 'raid')
  const search = useSearch({ from: '/raids' })
  const open = raids.find((r) => r.id === search.raid) ?? raids[0]
  const dungeons = instances.filter((i) => i.kind === 'dungeon').sort((a, b) => a.minLevel - b.minLevel || a.maxLevel - b.maxLevel)
  return (
    <Page wide>
      <PageHeader title={t('raids.title')} description={t('raids.description')} />
      <section aria-labelledby="raids-h" className="mb-10">
        <div className="mb-4 flex flex-wrap items-center justify-between gap-2">
          <h2 id="raids-h" className="text-xl font-bold">
            {t('game.kinds.raid')}
          </h2>
          <p className="inline-flex items-center gap-2 text-sm" data-testid="raid-reset">
            <HourglassIcon className="size-4 text-primary" aria-hidden />
            <span>
              {t('raids.resetIn', { left: timeLeft(week.end - now) })} <span className="text-muted-foreground">({formatDateTime(week.end, fmt)})</span>
            </span>
          </p>
        </div>
        {lockouts.isError ? <LoadError onRetry={() => void lockouts.refetch()} /> : null}
        {/* A list that can grow: beside the open raid, or above it on small screens. */}
        <div className="wc-frame rounded-lg bg-card lg:grid lg:grid-cols-[16rem_1fr]">
          <nav aria-labelledby="raids-h" className="border-b border-border p-2 lg:border-e lg:border-b-0">
            <ul className="flex gap-1 overflow-x-auto lg:flex-col lg:overflow-visible">
              {raids.map((r) => (
                <RaidEntry key={r.id} raid={r} open={r === open} lockouts={me ? lockouts.data : undefined} now={now} fmt={fmt} />
              ))}
            </ul>
          </nav>
          {open ? (
            <RaidDetails
              key={open.id}
              raid={open}
              lockouts={me ? lockouts.data : undefined}
              member={!!me}
              canPlan={canPlan}
              canManage={!!me?.permissions.admin}
              fmt={fmt}
            />
          ) : null}
        </div>
      </section>

      <section aria-labelledby="dungeons-h">
        <h2 id="dungeons-h" className="text-xl font-bold">
          {t('game.kinds.dungeon')}
        </h2>
        <p className="mt-1 mb-4 text-sm text-muted-foreground">{t('raids.dungeonLockout')}</p>
        <DungeonTable dungeons={dungeons} canPlan={canPlan} />
      </section>
    </Page>
  )
}

/** Every dungeon, narrowed down by name, level, size or whether Forever added it. */
function DungeonTable({ dungeons, canPlan }: { dungeons: Instance[]; canPlan: boolean }) {
  const { t } = useTranslation()
  const [filter, setFilter] = useState<DungeonFilter>(NO_FILTER)
  const set = (patch: Partial<DungeonFilter>) => setFilter((f) => ({ ...f, ...patch }))
  const shown = filterDungeons(dungeons, filter)
  const sizes = [...new Set(dungeons.flatMap((d) => d.sizes))].sort((a, b) => a - b)
  return (
    <>
      <div role="search" aria-label={t('raids.filter.label')} className="mb-3 flex flex-wrap items-center gap-x-4 gap-y-2 text-sm">
        <Input
          type="search"
          value={filter.text}
          onChange={(e) => set({ text: e.target.value })}
          placeholder={t('raids.filter.search')}
          aria-label={t('raids.filter.search')}
          className="w-full sm:w-64"
        />
        <label className="flex items-center gap-2">
          {t('raids.filter.level')}
          <Input
            type="number"
            min={1}
            max={60}
            value={filter.level}
            onChange={(e) => set({ level: e.target.value })}
            placeholder={t('raids.filter.any')}
            className="w-20 tabular-nums"
          />
        </label>
        <label className="flex items-center gap-2">
          {t('raids.columns.players')}
          <NativeSelect value={filter.size} onChange={(e) => set({ size: Number(e.target.value) })} className="w-24">
            <option value={0}>{t('raids.filter.any')}</option>
            {sizes.map((n) => (
              <option key={n} value={n}>
                {n}
              </option>
            ))}
          </NativeSelect>
        </label>
        <span className="flex items-center gap-2">
          <Checkbox id="dungeons-new" checked={filter.newOnly} onCheckedChange={(v) => set({ newOnly: v === true })} />
          <label htmlFor="dungeons-new">{t('raids.new')}</label>
        </span>
        <p role="status" className="text-muted-foreground tabular-nums sm:ms-auto">
          {t('raids.filter.count', { shown: shown.length, total: dungeons.length })}
        </p>
      </div>
      {shown.length ? (
        <div className="overflow-x-auto rounded-xl border border-border bg-card">
          <table className="w-full min-w-[36rem] text-sm">
            <caption className="sr-only">{t('game.kinds.dungeon')}</caption>
            <thead className="border-b border-border text-xs text-muted-foreground">
              <tr>
                {(['name', 'levels', 'zone', 'players'] as const).map((c) => (
                  <th key={c} scope="col" className="px-4 py-2.5 text-start font-medium">
                    {t(`raids.columns.${c}`)}
                  </th>
                ))}
                {canPlan ? (
                  <th scope="col">
                    <span className="sr-only">{t('raids.plan')}</span>
                  </th>
                ) : null}
              </tr>
            </thead>
            <tbody className="divide-y divide-border">
              {shown.map((d) => (
                <tr key={d.id}>
                  <th scope="row" className="px-4 py-2.5 text-start font-semibold">
                    {d.name} {d.new ? <NewBadge /> : null}
                    {d.attunement ? <Attunement text={d.attunement} /> : null}
                  </th>
                  <td className="px-4 py-2.5 whitespace-nowrap tabular-nums">{d.minLevel === d.maxLevel ? d.minLevel : `${d.minLevel}–${d.maxLevel}`}</td>
                  <td className="px-4 py-2.5 text-muted-foreground">{d.zone}</td>
                  <td className="px-4 py-2.5 tabular-nums">{d.sizes.join(' / ')}</td>
                  {canPlan ? (
                    <td className="px-4 py-1 text-end">
                      <PlanLink instance={d} />
                    </td>
                  ) : null}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      ) : (
        <div className="grid justify-items-center gap-3 rounded-xl border border-border bg-card px-4 py-10 text-sm text-muted-foreground">
          {t('raids.filter.none')}
          <Button variant="outline" size="sm" onClick={() => setFilter(NO_FILTER)}>
            {t('raids.filter.clear')}
          </Button>
        </div>
      )}
    </>
  )
}

function NewBadge() {
  const { t } = useTranslation()
  return (
    <Badge variant="outline" className="ms-1 px-1.5 py-px align-middle font-sans text-[0.625rem] leading-4 font-normal">
      {t('raids.new')}
    </Badge>
  )
}

function Attunement({ text }: { text: string }) {
  return (
    <p className="mt-1 flex items-start gap-1.5 text-xs font-normal text-muted-foreground">
      <KeyRoundIcon className="mt-0.5 size-3.5 shrink-0 text-primary" aria-hidden />
      {text}
    </p>
  )
}

/** A raid in the list. Members see whether a weekly guild run goes there this lockout. */
function RaidEntry({ raid, open, lockouts, now, fmt }: { raid: Instance; open: boolean; lockouts: Lockouts | undefined; now: number; fmt: FormatOptions }) {
  const { t } = useTranslation()
  const night = guildNight(lockouts, raid.id, now)
  const label = night ? t('raids.guildNight', { title: night.title, when: formatDateTime(Date.parse(night.startUtc), fmt) }) : t('raids.noGuildNight')
  return (
    <li
      className={cn(
        'relative flex shrink-0 items-start gap-2 rounded-md border px-3 py-2 transition-colors',
        open
          ? 'border-primary/60 bg-linear-to-r from-primary/25 to-primary/5 shadow-[inset_3px_0_0_var(--primary)]'
          : 'border-transparent text-muted-foreground hover:bg-primary/5 hover:text-foreground',
      )}
    >
      {/* Clickable all over the entry; the calendar lies on top. */}
      <Link
        to="/raids"
        search={{ raid: raid.id }}
        replace
        resetScroll={false}
        aria-current={open ? 'true' : undefined}
        className="min-w-0 flex-1 text-sm outline-none after:absolute after:inset-0 after:rounded-md focus-visible:after:ring-[3px] focus-visible:after:ring-ring/50"
      >
        <span className={cn('block font-bold whitespace-nowrap', open && 'text-primary')}>{raid.name}</span>
        <span className="block text-xs text-muted-foreground">{t('raids.players', { sizes: raid.sizes.join(' / ') })}</span>
      </Link>
      {!lockouts ? null : night ? (
        <Link
          to="/events/$eventId"
          params={{ eventId: night.eventId }}
          search={{ occurrence: night.occurrence ?? undefined }}
          title={label}
          aria-label={label}
          className="relative z-10 -m-1 rounded-full p-1 text-primary transition hover:scale-125 hover:drop-shadow-[0_0_5px_var(--primary)] motion-reduce:transition-none"
        >
          <CalendarCheckIcon className="size-4" aria-hidden />
        </Link>
      ) : (
        <span title={label} className="relative z-10 text-muted-foreground/50">
          <CalendarOffIcon className="size-4" aria-hidden />
          <span className="sr-only">{label}</span>
        </span>
      )}
    </li>
  )
}

function RaidDetails({
  raid,
  lockouts,
  member,
  canPlan,
  canManage,
  fmt,
}: {
  raid: Instance
  lockouts: Lockouts | undefined
  member: boolean
  canPlan: boolean
  canManage: boolean
  fmt: FormatOptions
}) {
  const { t } = useTranslation()
  const runs = lockouts?.runs.filter((r) => r.instanceId === raid.id) ?? []
  const saved = savedCharacters(lockouts, raid.id)
  const required = requiredBosses(raid)
  return (
    <article aria-labelledby={`raid-${raid.id}`} className="grid min-w-0 content-start gap-5 p-5">
      <header className="flex items-start justify-between gap-3">
        <div>
          <h3 id={`raid-${raid.id}`} className="text-lg font-bold text-primary">
            <Link to="/raids/$raidId" params={{ raidId: raid.id }} className="underline-offset-4 hover:underline">
              {raid.name}
            </Link>{' '}
            {raid.new ? <NewBadge /> : null}
          </h3>
          <p className="text-sm text-muted-foreground">
            {t('raids.players', { sizes: raid.sizes.join(' / ') })} · {t('game.level', { level: raid.maxLevel })} · {raid.zone}
          </p>
          {raid.attunement ? <Attunement text={raid.attunement} /> : null}
        </div>
        {canPlan ? <PlanLink instance={raid} /> : null}
      </header>
      <div>
        <h4 className="mb-2 text-xs font-semibold tracking-wide text-muted-foreground uppercase">{t('raids.bossCount', { count: required.length })}</h4>
        <BossList instance={raid} defeated={[]} linked className="xl:grid-cols-3" />
        <BossKeyLegend instance={raid} />
        <Link
          to="/raids/$raidId"
          params={{ raidId: raid.id }}
          className="mt-3 inline-flex items-center gap-1 text-sm font-medium text-primary underline-offset-2 hover:underline"
        >
          {t('raids.details')}
          <ArrowRightIcon className="size-3.5" aria-hidden />
        </Link>
      </div>
      {member ? (
        <div className="grid items-start gap-x-8 gap-y-5 xl:grid-cols-2">
          <GuildRuns raid={raid} lockouts={lockouts} canManage={canManage} fmt={fmt} />
          {lockouts ? (
            <div className="grid gap-2 border-t border-border pt-3 text-sm">
              <h4 className="text-xs font-semibold tracking-wide text-muted-foreground uppercase xl:leading-7">{t('raids.thisLockout')}</h4>
              {runs.length ? (
                <ul className="grid gap-1.5">
                  {runs.map((r) => (
                    <li key={`${r.eventId}|${r.occurrence ?? ''}`} className="flex items-baseline justify-between gap-3">
                      <Link
                        to="/"
                        search={{ event: r.eventId, occurrence: r.occurrence ?? undefined, tab: 'roster' }}
                        className="min-w-0 truncate font-medium text-primary underline-offset-2 hover:underline"
                      >
                        {r.title}
                      </Link>
                      <span className="shrink-0 text-xs text-muted-foreground tabular-nums">
                        {formatDateTime(Date.parse(r.startUtc), fmt)} · {required.filter((b) => r.defeated.includes(b.id)).length}/{required.length}
                      </span>
                    </li>
                  ))}
                </ul>
              ) : (
                <p className="text-muted-foreground">{t('raids.noRuns')}</p>
              )}
              {saved.length ? (
                <div>
                  <p className="mb-1 text-muted-foreground">{t('raids.savedCount', { count: saved.length })}</p>
                  <ul className="flex flex-wrap gap-1.5">
                    {saved.map((c) => (
                      <li key={`${c.user.id}|${c.name}`} className="rounded-md border border-border px-2 py-0.5 text-xs" title={c.user.name}>
                        <span className="font-semibold" style={{ color: `var(--class-${c.class})` }}>
                          {c.name}
                        </span>{' '}
                        <span className="text-muted-foreground tabular-nums">
                          {required.filter((b) => c.defeated.includes(b.id)).length}/{required.length}
                        </span>
                      </li>
                    ))}
                  </ul>
                </div>
              ) : null}
            </div>
          ) : null}
        </div>
      ) : null}
    </article>
  )
}
