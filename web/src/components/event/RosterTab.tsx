import { useQueryClient } from '@tanstack/react-query'
import { Link } from '@tanstack/react-router'
import { EllipsisVerticalIcon, KeyRoundIcon, LockIcon, UserMinusIcon, UserXIcon } from 'lucide-react'
import { useId, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog } from '@/api/queries'
import {
  ANSWERS,
  CLASSES,
  ROLES,
  type Answer,
  type CalEvent,
  type Character,
  type CharacterClass,
  type CharacterLockout,
  type RaidRole,
  type Roster,
  type Signup,
  type SignupPatch,
  type SignupStatus,
} from '@/api/types'
import { LoadError } from '@/components/layout/PageHeader'
import { UserAvatar } from '@/components/ui/avatar'
import { Button } from '@/components/ui/button'
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu'
import { NameFields, isFullName, joinName } from '@/components/game/NameFields'
import { AnswerIcon, RoleIcon, SpecIcon, SpecPicker, useSpecName } from '@/components/game/Spec'
import { Field } from '@/components/ui/field'
import { Input, NativeSelect } from '@/components/ui/input'
import { ScrollText } from '@/components/ui/scroll-text'
import { Segmented } from '@/components/ui/segmented'
import { Skeleton } from '@/components/ui/skeleton'
import { eventWhen } from '@/lib/eventText'
import { CLASS_SPECS, specOf } from '@/lib/specs'
import { groupRoster, splitName, type RosterGroup } from '@/lib/roster'
import type { FormatOptions } from '@/lib/time'
import { cn } from '@/lib/utils'
import { BossProgress } from './BossProgress'
import { RunClosing } from './RunClosing'
import { useOwnRosterWrite } from './useOwnRosterWrite'
import { useNextNight, useRosterState, type RosterState } from './useRosterState'

/** Every night of a repeating run has its own roster. Opened without a date, the panel shows the next one. */
export function RosterTab(props: TabProps) {
  return <Night {...props}>{(occurrence) => <RosterView event={props.event} occurrence={occurrence} />}</Night>
}

/** Which bosses the raid defeated, with checkboxes for its raid leader and officers. */
export function BossesTab(props: TabProps) {
  return <Night {...props}>{(occurrence) => <BossesView event={props.event} occurrence={occurrence} />}</Night>
}

type TabProps = { event: CalEvent; occurrence: string | null; fmt: FormatOptions }

function Night({ event, occurrence, fmt, children }: TabProps & { children: (occurrence: string | null) => ReactNode }) {
  const { t } = useTranslation()
  const needsNight = event.rrule !== '' && !occurrence
  const next = useNextNight(event.id, needsNight)
  if (!needsNight) return children(occurrence)
  if (next.isPending) return <Skeleton className="h-48 w-full" />
  if (next.isError) return <LoadError onRetry={() => void next.refetch()} />
  if (!next.data?.occurrence) return <p className="text-sm text-muted-foreground">{t('roster.pickNight')}</p>
  return (
    <div className="grid gap-3">
      <p className="text-sm text-muted-foreground">{t('roster.nextNight', { when: eventWhen(next.data, fmt, t) })}</p>
      {children(next.data.occurrence)}
    </div>
  )
}

function RosterView({ event, occurrence }: { event: CalEvent; occurrence: string | null }) {
  const { state, isError, refetch } = useRosterState(event, occurrence)
  if (isError) return <LoadError onRetry={() => void refetch()} />
  if (!state) return <Skeleton className="h-48 w-full" />
  return (
    <div className="grid gap-8">
      <Strength roster={state.roster} />
      <MySignup state={state} />
      <RunClosing state={state} />
      <RosterGroups state={state} />
    </div>
  )
}

function BossesView({ event, occurrence }: { event: CalEvent; occurrence: string | null }) {
  const { t } = useTranslation()
  const { state, isError, refetch } = useRosterState(event, occurrence)
  if (isError) return <LoadError onRetry={() => void refetch()} />
  if (!state) return <Skeleton className="h-48 w-full" />
  if (!state.raid || !state.started)
    return <p className="text-sm text-muted-foreground">{t(state.roster.cancellation ? 'roster.cancelled' : 'raids.notStarted')}</p>
  return <BossProgress eventId={event.id} occurrence={occurrence} roster={state.roster} instance={state.raid} manage={state.manage} />
}

/** Your own answer: in a line once you gave one, as a form until then or to change it. */
export function MySignup({ state }: { state: RosterState }) {
  const { t } = useTranslation()
  const [changing, setChanging] = useState(false)
  const { event, occurrence, roster, mine, characters } = state
  if (roster.cancellation) return null
  if (!state.canSignUp) return state.unlocked ? <p className="text-sm text-muted-foreground">{t('roster.localBody')}</p> : null
  if (!state.unlocked && !mine) return null
  if (mine && (!changing || !state.unlocked)) {
    return (
      <section aria-label={t('roster.yourSignup')} className="scroll-row flex items-center gap-3">
        <RoleIcon role={mine.role} size="lg" />
        <div className="min-w-0 flex-1 text-sm">
          <p className="flex text-base font-semibold">
            <ScrollText color={`var(--class-${mine.class})`}>{mine.characterName}</ScrollText>
          </p>
          <p className="flex items-center gap-1.5 text-muted-foreground">
            <SpecIcon cls={mine.class} spec={mine.spec} className="text-primary" />
            <SpecAndClass signup={mine} />
          </p>
          {mine.specKind ? (
            <p className={cn('text-xs', mine.specKind === 'main' ? 'text-primary' : 'text-muted-foreground')}>{t(`characters.${mine.specKind}Spec`)}</p>
          ) : null}
          <p className="flex items-center gap-1.5 text-muted-foreground" role="status">
            {mine.standby ? null : <AnswerIcon status={mine.status} />}
            {mine.standby ? t('roster.youAreStandby') : t('roster.mine', { status: t(`roster.status.${mine.status}`) })}
          </p>
          {mine.status === 'bench' && state.unlocked ? <p className="mt-1 text-xs text-muted-foreground">{t('roster.benchedHint')}</p> : null}
        </div>
        {state.unlocked ? (
          <Button size="sm" variant="outline" aria-label={t('roster.changeMine')} onClick={() => setChanging(true)}>
            {t('roster.change')}
          </Button>
        ) : null}
      </section>
    )
  }
  return (
    <SignupForm
      key={mine ? `${mine.id}-${mine.status}-${mine.spec}` : 'new'}
      event={event}
      occurrence={occurrence}
      mine={mine}
      full={roster.filled >= roster.size}
      characters={characters}
      saved={(name) => state.saved(state.myId, name)}
      onDone={() => setChanging(false)}
    />
  )
}

const isRole = (id: RosterGroup['id']): id is RaidRole => ROLES.some((r) => r === id)

/** Everyone who answered, by role and then by what they are waiting for. */
export function RosterGroups({ state, className }: { state: RosterState; className?: string }) {
  const { t } = useTranslation()
  const { roster, event, occurrence, manage, started } = state
  if (roster.signups.length === 0) return <p className="text-sm text-muted-foreground">{t('roster.empty')}</p>
  return (
    <div className={cn('grid items-start gap-6', className)}>
      {groupRoster(roster.signups).map((g) => (
        <section key={g.id} aria-labelledby={`roster-${g.id}`}>
          <h3 id={`roster-${g.id}`} className="mb-1.5 flex items-center gap-2 text-sm font-semibold text-muted-foreground">
            {isRole(g.id) ? (
              <span className="contents" aria-hidden>
                <RoleIcon role={g.id} />
              </span>
            ) : null}
            {t(`roster.groups.${g.id}`)}
            <span className="font-normal tabular-nums">{g.signups.length}</span>
          </h3>
          {g.id === 'standby' ? <p className="mb-1.5 text-xs text-muted-foreground">{t('roster.standbyHint')}</p> : null}
          <ul className="grid grid-cols-1 gap-1">
            {g.signups.map((s) => (
              <SignupRow
                key={s.id}
                event={event}
                occurrence={occurrence}
                signup={s}
                manage={manage}
                open={roster.open}
                started={started}
                saved={!!state.saved(s.user.id, s.characterName)}
                own={s.user.id === state.myId}
              />
            ))}
          </ul>
        </section>
      ))}
    </div>
  )
}

/** Spots filled, and how the raid is split between roles. */
export function Strength({ roster }: { roster: Roster }) {
  const { t } = useTranslation()
  const pct = Math.min(100, (roster.filled / roster.size) * 100)
  const holding = roster.signups.filter((s) => (s.status === 'going' || s.status === 'late') && !s.standby)
  return (
    <div className="grid gap-2">
      <div className="flex items-baseline justify-between">
        <p className="font-display text-2xl font-bold tabular-nums">
          {roster.filled}
          <span className="text-base text-muted-foreground"> / {roster.size}</span>
        </p>
        <ul className="flex gap-3 text-sm tabular-nums">
          {ROLES.map((role) => (
            <li key={role} className="inline-flex items-center gap-1">
              <span className="contents" aria-hidden>
                <RoleIcon role={role} />
              </span>
              <span className="sr-only">{t(`roster.groups.${role}`)}: </span>
              {holding.filter((s) => s.role === role).length}
            </li>
          ))}
        </ul>
      </div>
      <div
        role="progressbar"
        aria-label={t('roster.spots', { filled: roster.filled, size: roster.size })}
        aria-valuenow={roster.filled}
        aria-valuemin={0}
        aria-valuemax={roster.size}
        className="h-2.5 overflow-hidden rounded-sm border border-input bg-background"
      >
        <div className="wc-bevel h-full bg-primary transition-[width]" style={{ width: `${pct}%` }} />
      </div>
    </div>
  )
}

function SignupForm({
  event,
  occurrence,
  mine,
  full,
  characters,
  saved,
  onDone,
}: {
  event: CalEvent
  occurrence: string | null
  mine: Signup | undefined
  full: boolean
  characters: Character[]
  saved: (name: string) => CharacterLockout | undefined
  onDone: () => void
}) {
  const { t } = useTranslation()
  const uid = useId()
  const qc = useQueryClient()
  // Characters come with the main one first. '' stands for one that isn't in the list yet.
  const [initial] = useState(() => (mine ? characters.find((c) => c.name.toLowerCase() === mine.characterName.toLowerCase()) : characters[0]))
  const [picked, setPicked] = useState(initial?.id ?? '')
  const [name, setName] = useState(splitName(mine?.characterName ?? initial?.name ?? ''))
  const [cls, setCls] = useState<CharacterClass | ''>(mine?.class ?? initial?.class ?? '')
  const [spec, setSpec] = useState(mine?.spec ?? initial?.spec ?? '')
  const [note, setNote] = useState(mine?.note ?? '')
  const [status, setStatus] = useState<Answer>(mine && mine.status !== 'bench' ? mine.status : mine ? 'absent' : 'going')
  const [errors, setErrors] = useState<{ name?: boolean; cls?: string; spec?: string }>({})
  const { busy, run } = useOwnRosterWrite(event.id, occurrence)
  const benched = mine?.status === 'bench'

  const lockout = saved(joinName(name))
  // A character plays its main or off spec, or what the raid leader set for this night. Without a main spec, anything goes.
  const character = characters.find((c) => c.id === picked)
  const specs = character?.spec ? [character.spec, character.offSpec, character.id === initial?.id ? (mine?.spec ?? '') : ''].filter(Boolean) : undefined

  const changeClass = (next: CharacterClass | '') => {
    setCls(next)
    setSpec('') // another class has other specs
  }

  const pick = (id: string) => {
    const c = characters.find((x) => x.id === id)
    setPicked(id)
    setErrors({})
    setName(splitName(c?.name ?? ''))
    setCls(c?.class ?? '')
    setSpec(c?.spec ?? '')
  }

  const submit = () => {
    const characterName = joinName(name)
    const errs = {
      // One from the list may be from before last names were asked for.
      name: picked === '' && !isFullName(name),
      cls: cls ? undefined : t('validation.classRequired'),
      spec: !cls || specOf(cls, spec) ? undefined : t('validation.specRequired'),
    }
    setErrors(errs)
    if (errs.name || !cls || errs.spec) return
    void run(
      () => endpoints.signUp(event.id, occurrence, { characterName, class: cls, spec, status, note: note.trim() }),
      t(mine ? 'roster.updated' : 'roster.signedUp'),
      t('roster.saveFailed'),
    ).then((ok) => {
      if (ok) onDone()
      void qc.invalidateQueries({ queryKey: keys.characters })
    })
  }

  return (
    <form
      className="grid gap-4"
      noValidate
      onSubmit={(e) => {
        e.preventDefault()
        submit()
      }}
      aria-labelledby={`${uid}-title`}
    >
      <div className="[&>hr+p]:mt-3">
        <h3 id={`${uid}-title`} className="wc-card-title text-lg">
          {mine ? t('roster.yourSignup') : t('roster.signUp')}
        </h3>
        <hr className="wc-rule wc-rule-soft mt-2" />
        {mine ? (
          <p className="text-sm text-muted-foreground" role="status">
            {mine.standby ? t('roster.youAreStandby') : t('roster.mine', { status: t(`roster.status.${mine.status}`) })}
          </p>
        ) : full ? (
          <p className="text-sm text-muted-foreground">{t('roster.fullHint')}</p>
        ) : null}
        {benched ? <p className="text-sm text-muted-foreground">{t('roster.benchedHint')}</p> : null}
      </div>
      <Segmented<Answer>
        value={status}
        onChange={setStatus}
        label={t('roster.answer')}
        className="w-full [&>button]:flex-1 [&>button]:justify-center [&>button]:px-1.5"
        options={(benched ? (['absent'] as const) : ANSWERS).map((a) => ({ value: a, label: t(`roster.answers.${a}`) }))}
      />
      {characters.length ? (
        <Field id={`${uid}-character`} label={t('roster.character')}>
          <NativeSelect id={`${uid}-character`} value={picked} onChange={(e) => pick(e.target.value)}>
            {characters.map((c) => (
              <option key={c.id} value={c.id}>
                {t('roster.characterOption', { name: c.name, class: t(`game.classes.${c.class}`) })}
              </option>
            ))}
            <option value="">{t('roster.otherCharacter')}</option>
          </NativeSelect>
        </Field>
      ) : (
        <p className="-mt-1 text-xs text-muted-foreground">
          <Link to="/characters" className="font-medium text-primary underline underline-offset-2">
            {t('roster.importHint')}
          </Link>
        </p>
      )}
      {picked === '' ? (
        <>
          <NameFields value={name} onChange={setName} check={!!errors.name} />
          <Field id={`${uid}-class`} label={t('roster.class')} error={errors.cls}>
            <NativeSelect id={`${uid}-class`} value={cls} aria-invalid={!!errors.cls} onChange={(e) => changeClass(e.target.value as CharacterClass | '')}>
              <option value="">{t('roster.chooseClass')}</option>
              {CLASSES.map((c) => (
                <option key={c} value={c}>
                  {t(`game.classes.${c}`)}
                </option>
              ))}
            </NativeSelect>
          </Field>
        </>
      ) : null}
      {lockout ? (
        <p role="status" className="flex items-start gap-2 rounded-md border border-primary/50 bg-muted px-3 py-2 text-sm">
          <LockIcon className="mt-0.5 size-4 shrink-0 text-primary" aria-hidden />
          {t('raids.youAreSaved', { name: lockout.name, count: lockout.defeated.length })}
        </p>
      ) : null}
      {cls ? (
        <div className="grid gap-1.5">
          <span className="text-sm leading-none font-medium">{t('roster.spec')}</span>
          <SpecPicker cls={cls} value={spec} only={specs} main={character?.spec} onChange={setSpec} label={t('roster.spec')} invalid={!!errors.spec} />
          {errors.spec ? (
            <p role="alert" className="text-xs text-destructive">
              {errors.spec}
            </p>
          ) : null}
        </div>
      ) : null}
      <Field id={`${uid}-note`} label={t('roster.note')} requirement="optional">
        <Input
          id={`${uid}-note`}
          value={note}
          maxLength={200}
          autoComplete="off"
          placeholder={t('roster.notePlaceholder')}
          onChange={(e) => setNote(e.target.value)}
        />
      </Field>
      <div className="flex flex-wrap gap-2">
        <Button type="submit" size={mine ? 'sm' : undefined} disabled={busy}>
          {t(mine ? 'roster.update' : 'roster.signUp')}
        </Button>
        {mine ? (
          <Button
            variant="outline"
            size="sm"
            disabled={busy}
            onClick={() => void run(() => endpoints.withdrawSignup(event.id, occurrence), t('roster.withdrawn'), t('roster.withdrawFailed'))}
          >
            {t('roster.withdraw')}
          </Button>
        ) : null}
        {mine ? (
          <Button variant="ghost" size="sm" onClick={onDone}>
            {t('common.cancel')}
          </Button>
        ) : null}
      </div>
    </form>
  )
}

/** "Frost Mage", on one line. */
function SpecAndClass({ signup: s }: { signup: Signup }) {
  const { t } = useTranslation()
  const specName = useSpecName()
  return (
    <ScrollText>
      {s.spec ? `${specName(s.class, s.spec)} ` : ''}
      {t(`game.classes.${s.class}`)}
    </ScrollText>
  )
}

const LEADER_STATUSES: SignupStatus[] = ['going', 'late', 'tentative', 'bench', 'absent']

function SignupRow({
  event,
  occurrence,
  signup: s,
  manage,
  open,
  started,
  saved,
  own,
}: {
  event: CalEvent
  occurrence: string | null
  signup: Signup
  manage: boolean
  /** Whether sign-ups can still change. */
  open: boolean
  started: boolean
  /** Already saved to this raid by another run. */
  saved: boolean
  own: boolean
}) {
  const { t } = useTranslation()
  const { busy, run } = useOwnRosterWrite(event.id, occurrence)
  const specName = useSpecName()
  const accessItem = useCatalog().instance(event.instanceId)?.accessItem
  const heldSpot = (s.status === 'going' || s.status === 'late') && !s.standby
  const canManage = manage && (open || (started && heldSpot))
  const patch = (body: SignupPatch) =>
    void run(() => endpoints.updateSignup(s.id, body), t('roster.memberUpdated', { name: s.characterName }), t('roster.saveFailed'))
  return (
    <li
      className="scroll-row flex items-center gap-2.5 rounded-sm bg-background px-3 py-2 text-sm"
      style={{ boxShadow: `inset 3px 0 0 0 var(--class-${s.class})` }}
      data-testid="signup-row"
    >
      <UserAvatar name={s.user.name} src={s.user.avatarUrl} className="size-7" />
      <div className="min-w-0 flex-1">
        <p className="flex items-center gap-1.5">
          <SpecIcon cls={s.class} spec={s.spec} className="text-primary" />
          <ScrollText className="font-semibold" color={`var(--class-${s.class})`}>
            {s.characterName}
          </ScrollText>
          {s.access && accessItem ? (
            <span title={t('roster.hasAccess', { item: accessItem })} data-testid="access" className="ms-1.5 inline-flex shrink-0 text-primary">
              <KeyRoundIcon className="size-3.5" aria-hidden />
              <span className="sr-only">{t('roster.hasAccess', { item: accessItem })}</span>
            </span>
          ) : null}
          {s.noShow ? <span className="shrink-0 text-xs font-medium text-destructive">{t('roster.noShow')}</span> : null}
          {saved ? (
            <span className="inline-flex shrink-0 items-center gap-1 text-xs font-medium text-primary">
              <LockIcon className="size-3" aria-hidden />
              {t('raids.saved')}
            </span>
          ) : null}
        </p>
        <p className="flex items-center gap-1 text-xs text-muted-foreground">
          <SpecAndClass signup={s} />
          {s.specKind ? (
            <span className={cn('shrink-0', s.specKind === 'main' && 'text-primary')} data-testid="spec-kind">
              · {t(`characters.${s.specKind}Spec`)}
            </span>
          ) : null}
        </p>
        <p className="flex text-xs text-muted-foreground">
          <ScrollText>
            {s.user.name}
            {own ? ` (${t('people.you')})` : ''}
            {s.note ? ` · ${s.note}` : ''}
          </ScrollText>
        </p>
      </div>
      <span
        data-testid="answer"
        className={cn(
          'shrink-0 text-xs font-medium',
          s.status === 'going' ? 'text-foreground' : s.status === 'late' ? 'text-primary' : 'text-muted-foreground',
        )}
      >
        {t(s.status === 'bench' ? 'roster.status.bench' : `roster.answers.${s.status}`)}
      </span>
      {canManage ? (
        <DropdownMenu>
          <DropdownMenuTrigger asChild>
            <Button variant="ghost" size="icon-xs" disabled={busy} aria-label={t('roster.manage', { name: s.characterName })}>
              <EllipsisVerticalIcon />
            </Button>
          </DropdownMenuTrigger>
          <DropdownMenuContent align="end" className="w-52">
            {started && heldSpot ? (
              <DropdownMenuItem onSelect={() => patch({ noShow: !s.noShow })}>
                <UserXIcon aria-hidden />
                {t(s.noShow ? 'roster.markCame' : 'roster.markNoShow')}
              </DropdownMenuItem>
            ) : null}
            {open ? (
              <>
                {started && heldSpot ? <DropdownMenuSeparator /> : null}
                <DropdownMenuLabel>{t('roster.setStatus')}</DropdownMenuLabel>
                {LEADER_STATUSES.filter((x) => x !== s.status).map((x) => (
                  <DropdownMenuItem key={x} onSelect={() => patch({ status: x })}>
                    {t(`roster.status.${x}`)}
                  </DropdownMenuItem>
                ))}
                <DropdownMenuSeparator />
                <DropdownMenuLabel>{t('roster.setSpec')}</DropdownMenuLabel>
                {CLASS_SPECS[s.class]
                  .filter((x) => x.id !== s.spec)
                  .map((x) => (
                    <DropdownMenuItem key={x.id} onSelect={() => patch({ spec: x.id })}>
                      <SpecIcon cls={s.class} spec={x.id} />
                      {specName(s.class, x.id)}
                    </DropdownMenuItem>
                  ))}
                <DropdownMenuSeparator />
                <DropdownMenuItem
                  destructive
                  onSelect={() => void run(() => endpoints.removeSignup(s.id), t('roster.removed', { name: s.characterName }), t('roster.removeFailed'))}
                >
                  <UserMinusIcon aria-hidden />
                  {t('roster.remove')}
                </DropdownMenuItem>
              </>
            ) : null}
          </DropdownMenuContent>
        </DropdownMenu>
      ) : null}
    </li>
  )
}
