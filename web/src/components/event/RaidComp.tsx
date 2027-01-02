import { useTranslation } from 'react-i18next'
import type { Roster, Signup } from '@/api/types'
import { RoleIcon, SpecIcon } from '@/components/game/Spec'
import { ScrollText } from '@/components/ui/scroll-text'
import { compGroups } from '@/lib/comp'
import { cn } from '@/lib/utils'

export const COMP_GRID = 'grid grid-cols-[repeat(auto-fill,minmax(min(100%,14rem),1fr))] items-start gap-3'

/** The saved raid groups, to look at. Groups without anyone are left out. */
export function CompGroups({ roster, slots, myId }: { roster: Roster; slots: string[]; myId: string }) {
  const { t } = useTranslation()
  if (!slots.some(Boolean)) return <p className="text-sm text-muted-foreground">{t('comp.empty')}</p>
  return (
    <div className={COMP_GRID}>
      {compGroups(slots).map((g, i) =>
        g.slots.some(Boolean) ? (
          <section key={g.start} aria-label={t('comp.group', { n: i + 1 })} className="rounded-md border border-border bg-card p-2.5">
            <GroupTitle n={i + 1} slots={g.slots} />
            <ol className="grid grid-cols-1 gap-1.5">
              {g.slots.map((id, k) => {
                const s = roster.signups.find((x) => x.id === id)
                return (
                  <li
                    key={k}
                    className={cn(
                      'flex h-9 items-center rounded-sm border px-2.5 text-sm',
                      s ? 'border-border bg-background' : 'border-dashed border-border text-muted-foreground/70',
                    )}
                    style={s ? { boxShadow: `inset 3px 0 0 0 var(--class-${s.class})` } : undefined}
                  >
                    {s ? <Raider signup={s} own={s.user.id === myId} /> : t('comp.free')}
                  </li>
                )
              })}
            </ol>
          </section>
        ) : null,
      )}
    </div>
  )
}

export function GroupTitle({ n, slots }: { n: number; slots: string[] }) {
  const { t } = useTranslation()
  return (
    <h3 className="mb-2 flex items-baseline justify-between text-sm font-semibold">
      {t('comp.group', { n })}
      <span className="text-xs font-normal text-muted-foreground tabular-nums">
        {slots.filter(Boolean).length}/{slots.length}
      </span>
    </h3>
  )
}

/** One line about someone: spec, name, whether they may not come after all, and at the far end their role. */
export function Raider({ signup: s, own, showRole = true }: { signup: Signup; own?: boolean; showRole?: boolean }) {
  const { t } = useTranslation()
  const unsure = s.standby ? 'standby' : s.status === 'tentative' || s.status === 'bench' ? s.status : null
  return (
    <span className="scroll-row flex min-w-0 flex-1 items-center gap-1.5">
      <SpecIcon cls={s.class} spec={s.spec} size="sm" className="text-primary" />
      <ScrollText className="font-semibold" color={`var(--class-${s.class})`}>
        {s.characterName}
      </ScrollText>
      {own ? <span className="shrink-0 text-xs text-muted-foreground">({t('people.you')})</span> : null}
      {unsure ? <span className="shrink-0 text-xs text-muted-foreground">{t(`roster.groups.${unsure}`)}</span> : null}
      {showRole ? (
        <span className="ms-auto flex shrink-0 ps-1">
          <RoleIcon role={s.role} size="sm" />
        </span>
      ) : null}
    </span>
  )
}
