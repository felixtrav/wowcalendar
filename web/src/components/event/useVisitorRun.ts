import { useQuery } from '@tanstack/react-query'
import { isApiError } from '@/api/client'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { usePublicRun } from '@/api/queries'
import type { RunItem } from '@/api/types'
import { toUtcString } from '@/lib/time'

const REACH = 31 * 86_400_000

/** What visitors may know of a run. A night of a series carries its own times and name, which only the list has. */
export function useVisitorRun(id: string, occurrence: string | null) {
  const series = usePublicRun(id)
  const at = Date.parse(occurrence ?? '')
  const night = useQuery({
    queryKey: [...keys.publicRun(id), occurrence],
    enabled: !Number.isNaN(at),
    queryFn: async () => {
      const { runs } = await endpoints.publicRuns({ from: toUtcString(at - REACH), to: toUtcString(at + REACH) })
      return runs.find((r) => r.id === id && Date.parse(r.occurrence ?? '') === at) ?? null
    },
  })
  const run: RunItem | undefined = night.isLoading ? undefined : (night.data ?? series.data)
  return {
    run,
    missing: (isApiError(series.error) && series.error.status === 404) || night.data === null,
    isError: series.isError,
    refetch: series.refetch,
  }
}
