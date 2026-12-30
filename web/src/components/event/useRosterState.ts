import { useQuery } from '@tanstack/react-query'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useCatalog, useCharacters, useInfo, useLockouts, useMeData, useRoster } from '@/api/queries'
import type { CalEvent } from '@/api/types'
import { lockoutAt, savedTo } from '@/lib/lockout'
import { toUtcString } from '@/lib/time'
import { useNow } from '@/lib/useNow'

const DAY = 86_400_000

/** The next night of a repeating run, for when none was picked; null when there is none in the coming months. */
export function useNextNight(eventId: string, enabled: boolean) {
  return useQuery({
    queryKey: [...keys.rosters(eventId), 'next'],
    enabled,
    queryFn: async () => {
      const now = Date.now()
      const { events } = await endpoints.events({ from: toUtcString(now), to: toUtcString(now + 120 * DAY) })
      return events.filter((e) => e.id === eventId).sort((a, b) => a.startUtc.localeCompare(b.startUtc))[0] ?? null
    },
  })
}

/** One night's roster with everything its parts need to know. */
export function useRosterState(event: CalEvent, occurrence: string | null) {
  const me = useMeData()
  const query = useRoster(event.id, occurrence)
  const roster = query.data
  const characters = useCharacters(me.permissions.signUp)
  const now = useNow()
  const instance = useCatalog().instance(roster?.instanceId ?? '')
  const raid = instance?.bosses.length ? instance : undefined
  const week = lockoutAt(useInfo().raidReset, Date.parse(roster?.startUtc ?? '1970-01-01T00:00:00Z'))
  const lockouts = useLockouts(toUtcString(week.start), !!raid && !!roster)
  const { isError, error, refetch } = query
  if (!roster || (me.permissions.signUp && characters.isPending)) return { state: undefined, isError, error, refetch }
  return {
    isError: false,
    error: null,
    refetch,
    state: {
      event,
      occurrence,
      roster,
      raid,
      /** Whether members can still change their own sign-up. */
      unlocked: roster.open && !roster.started,
      /** By the clock: bosses can be ticked off, and the run closed. A cancelled run never does. */
      started: !roster.cancellation && Date.parse(roster.startUtc) <= new Date(now).getTime(),
      manage: event.permissions.edit,
      canSignUp: me.permissions.signUp,
      myId: me.user.id,
      mine: roster.signups.find((s) => s.user.id === me.user.id),
      characters: characters.data?.characters ?? [],
      // Once this run has kills of its own, being saved no longer says anything about joining it.
      saved: (userId: string, name: string) => (roster.defeated.length ? undefined : savedTo(lockouts.data, userId, name, roster.instanceId)),
    },
  }
}

export type RosterState = NonNullable<ReturnType<typeof useRosterState>['state']>
