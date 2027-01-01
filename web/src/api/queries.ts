import { useQuery, keepPreviousData } from '@tanstack/react-query'
import { useMemo } from 'react'
import { isApiError, setCsrfToken } from './client'
import { endpoints, type RangeParams } from './endpoints'
import { keys } from './keys'
import type { Instance, LootSystem, Me, PublicInfo, RunItem, RunType, RunTypeId, WorldEvent } from './types'

/** Visitors have no live updates, so their calendar refreshes this often. */
const PUBLIC_REFRESH_MS = 60_000

async function fetchMe(): Promise<Me | null> {
  try {
    const me = await endpoints.me()
    setCsrfToken(me.csrfToken)
    return me
  } catch (err) {
    if (isApiError(err) && err.status === 401) {
      setCsrfToken('')
      return null
    }
    throw err
  }
}

/** Who is signed in: `undefined` while loading, `null` for visitors. */
export function useMe() {
  return useQuery({ queryKey: keys.me, queryFn: fetchMe, staleTime: 60_000, retry: 1 })
}

/** The signed-in member. Only call below <MembersOnly> or where `useMe` has data. */
export function useMeData(): Me {
  const { data } = useMe()
  if (!data) throw new Error('useMeData called while nobody is signed in')
  return data
}

export function useInfoQuery() {
  return useQuery({ queryKey: keys.info, queryFn: endpoints.publicInfo, staleTime: 10 * 60_000, retry: 1 })
}

/** Instance settings and the game catalog. Only call below <SessionGate>, which guarantees they are loaded. */
export function useInfo(): PublicInfo {
  const { data } = useInfoQuery()
  if (!data) throw new Error('useInfo called before /api/public/info loaded')
  return data
}

export type GameCatalog = {
  runTypes: RunType[]
  instances: Instance[]
  lootSystems: LootSystem[]
  worldEvents: WorldEvent[]
  runType: (id: string) => RunType | undefined
  instance: (id: string) => Instance | undefined
  /** Where a run of this type can go. */
  instancesFor: (id: RunTypeId) => Instance[]
  /** What the server calls a run nobody named. */
  autoTitle: (runType: string, instanceId: string) => string
}

export function buildCatalog({
  runTypes,
  instances,
  lootSystems,
  worldEvents,
}: Pick<PublicInfo, 'runTypes' | 'instances' | 'lootSystems' | 'worldEvents'>): GameCatalog {
  const runType = (id: string) => runTypes.find((r) => r.id === id)
  const instance = (id: string) => instances.find((i) => i.id === id)
  return {
    runTypes,
    instances,
    lootSystems,
    worldEvents,
    runType,
    instance,
    instancesFor: (id) => {
      const rt = runType(id)
      return rt ? instances.filter((i) => i.kind === rt.kind && i.sizes.includes(rt.size)) : []
    },
    autoTitle: (rt, inst) => instance(inst)?.name ?? runType(rt)?.name ?? '',
  }
}

export function useCatalog(): GameCatalog {
  const info = useInfo()
  return useMemo(() => buildCatalog(info), [info])
}

/** The runs in a range: everything for members, the public part for visitors. */
export function useRuns(params: RangeParams | null, member: boolean) {
  return useQuery<{ events: RunItem[] }>({
    queryKey: params ? (member ? keys.events(params) : keys.publicRuns({ from: params.from, to: params.to, type: params.type })) : ['events', 'none'],
    queryFn: async ({ signal }) => {
      const p = params as RangeParams
      if (member) return endpoints.events(p, signal)
      const { runs } = await endpoints.publicRuns({ from: p.from, to: p.to, type: p.type }, signal)
      return { events: runs }
    },
    enabled: !!params,
    placeholderData: keepPreviousData,
    staleTime: 30_000,
    refetchInterval: member ? false : PUBLIC_REFRESH_MS,
  })
}

export function usePublicRun(id: string) {
  return useQuery({ queryKey: keys.publicRun(id), queryFn: () => endpoints.publicRun(id), staleTime: 30_000, refetchInterval: PUBLIC_REFRESH_MS })
}

export function useRoster(eventId: string, occurrence: string | null) {
  return useQuery({ queryKey: keys.roster(eventId, occurrence), queryFn: () => endpoints.roster(eventId, occurrence), staleTime: 30_000 })
}

export function useCharacters(enabled = true) {
  return useQuery({ queryKey: keys.characters, queryFn: endpoints.characters, enabled, staleTime: 60_000 })
}

/** The lockout week that `at` falls in. Pass its start, so everything about one week shares a request. */
export function useLockouts(at: string, enabled = true) {
  return useQuery({ queryKey: keys.lockouts(at), queryFn: () => endpoints.lockouts(at), enabled, staleTime: 60_000 })
}

/** The guild's default weekly runs. */
export function useGuildRuns(enabled = true) {
  return useQuery({ queryKey: keys.guildRuns, queryFn: endpoints.guildRuns, enabled, staleTime: 60_000 })
}

export function useEventDetail(id: string | undefined) {
  return useQuery({
    queryKey: keys.event(id ?? ''),
    queryFn: () => endpoints.event(id as string),
    enabled: !!id,
    retry: (count, err) => count < 2 && !(err instanceof Error && 'status' in err && (err.status === 404 || err.status === 403)),
  })
}

export function useComments(eventId: string, enabled = true) {
  return useQuery({ queryKey: keys.comments(eventId), queryFn: () => endpoints.comments(eventId), enabled })
}

export function useHistory(eventId: string, enabled = true) {
  return useQuery({ queryKey: keys.history(eventId), queryFn: () => endpoints.history(eventId), enabled })
}

/** The guild's own days, for everyone. Members hear about changes; visitors look again now and then. */
export function useGuildDays() {
  return useQuery({ queryKey: keys.guildDays, queryFn: endpoints.guildDays, staleTime: 5 * 60_000, refetchInterval: 10 * 60_000 })
}

export function useTags() {
  return useQuery({ queryKey: keys.tags, queryFn: endpoints.tags, staleTime: 5 * 60_000 })
}

export function useCatalogRequests(status: 'open' | 'all') {
  return useQuery({ queryKey: keys.catalogRequests(status), queryFn: () => endpoints.catalogRequests(status), staleTime: 60_000 })
}

/** How many requests wait for review. Admins only. */
export function useOpenCatalogCount(enabled: boolean) {
  return useQuery({ queryKey: keys.catalogCount, queryFn: endpoints.catalogRequestCount, enabled, staleTime: 60_000 })
}

export function useDirectory() {
  return useQuery({ queryKey: keys.directory, queryFn: endpoints.directory, staleTime: 5 * 60_000 })
}

/** Everyone who signed in with Discord. */
export function useMembers() {
  return useQuery({ queryKey: keys.members, queryFn: endpoints.members, staleTime: 60_000 })
}

export function useMember(id: string) {
  return useQuery({
    queryKey: keys.member(id),
    queryFn: () => endpoints.member(id),
    retry: (count, err) => count < 2 && !(err instanceof Error && 'status' in err && err.status === 404),
  })
}

export function useInbox(enabled = true) {
  return useQuery({ queryKey: keys.inbox, queryFn: () => endpoints.inbox(), staleTime: 60_000, enabled })
}

export function useThemes(all = false, enabled = true) {
  return useQuery({ queryKey: keys.themes(all), queryFn: () => endpoints.themes(all), staleTime: 10 * 60_000, enabled })
}
