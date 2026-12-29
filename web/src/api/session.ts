import type { QueryClient } from '@tanstack/react-query'
import { setCsrfToken } from './client'
import { keys } from './keys'

/** Queries that hold nothing private and survive signing out. */
const PUBLIC_KEYS = new Set<unknown>([keys.me[0], keys.info[0], keys.publicRunsAll[0], 'publicRun'])

export function clearMemberCache(qc: QueryClient) {
  qc.removeQueries({ predicate: (q) => !PUBLIC_KEYS.has(q.queryKey[0]) })
}

/** The session ended (expired, revoked, or the member left the guild's Discord). Returns whether there was one. */
export function endSession(qc: QueryClient): boolean {
  setCsrfToken('')
  if (!qc.getQueryData(keys.me)) return false
  qc.setQueryData(keys.me, null)
  return true
}
