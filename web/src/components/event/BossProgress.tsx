import { useTranslation } from 'react-i18next'
import { useQueryClient } from '@tanstack/react-query'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import type { Instance, Roster } from '@/api/types'
import { BossList } from '@/components/game/BossList'
import { requiredBosses } from '@/lib/lockout'
import { useOwnRosterWrite } from './useOwnRosterWrite'

/** What a raid has defeated so far. The raid leader ticks bosses off here once the run has started. */
export function BossProgress({
  eventId,
  occurrence,
  roster,
  instance,
  manage,
}: {
  eventId: string
  occurrence: string | null
  roster: Roster
  instance: Instance
  manage: boolean
}) {
  const { t } = useTranslation()
  const qc = useQueryClient()
  const { busy, run } = useOwnRosterWrite(eventId, occurrence)
  /** Ticks or unticks one boss on top of the latest list, so undoing leaves other changes alone. */
  const mark = async (boss: string, down: boolean, undoable = true) => {
    const rest = (qc.getQueryData<Roster>(keys.roster(eventId, occurrence)) ?? roster).defeated.filter((b) => b !== boss)
    const name = instance.bosses.find((b) => b.id === boss)?.name
    await run(
      () => endpoints.setDefeated(eventId, occurrence, down ? [...rest, boss] : rest),
      t(down ? 'raids.bossDown' : 'raids.bossUp', { name }),
      t('raids.progressFailed'),
      undoable ? () => void mark(boss, !down, false) : undefined,
    )
    void qc.invalidateQueries({ queryKey: keys.lockoutsAll })
  }
  const required = requiredBosses(instance)
  return (
    <section aria-labelledby="boss-progress" className="grid gap-4">
      <div>
        <h3 id="boss-progress" className="wc-card-title flex items-baseline justify-between gap-2 text-lg">
          {t('raids.bossesDefeated')}
          <span className="font-sans text-sm font-medium text-muted-foreground tabular-nums">
            {required.filter((b) => roster.defeated.includes(b.id)).length}/{required.length}
          </span>
        </h3>
        <hr className="wc-rule wc-rule-soft mt-2" />
        {manage ? <p className="mt-3 text-xs text-muted-foreground">{t('raids.progressHint')}</p> : null}
      </div>
      <BossList
        className="sm:grid-cols-1"
        instance={instance}
        defeated={roster.defeated}
        disabled={busy}
        onToggle={manage ? (b, down) => void mark(b, down) : undefined}
      />
    </section>
  )
}
