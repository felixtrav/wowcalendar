import { useQueryClient } from '@tanstack/react-query'
import { useMemo } from 'react'
import { endpoints } from '@/api/endpoints'
import { keys } from '@/api/keys'
import { useInfo, useMe } from '@/api/queries'
import type { Me, Preferences } from '@/api/types'
import { readLocal, STORAGE_KEYS, writeLocal } from './storage'
import { createStore, useStore } from './store'
import { browserTimeZone, displayTimeZone, type FormatOptions } from './time'

/** Visitors have no account to keep this in, so the browser remembers it. */
const visitorLocalTime = createStore(readLocal<boolean>(STORAGE_KEYS.visitorLocalTime, false))

const VISITOR_PREFERENCES: Preferences = {
  themeId: 'default',
  colorMode: 'dark',
  timeZone: '',
  weekStart: 0,
  clock24h: false,
  defaultView: 'month',
  gameIcons: false,
}

export type Viewer = {
  /** Null for visitors. */
  me: Me | null
  preferences: Preferences
  fmt: FormatOptions
  serverTimeZone: string
  /** Their own clock: the zone they prefer, else the browser's. */
  localTimeZone: string
  /** Save preferences (members) or remember them in this browser (visitors). */
  setTimeZone: (timeZone: string) => void
}

/** Whoever is looking at the calendar, signed in or not, and how to show them times. */
export function useViewer(): Viewer {
  const qc = useQueryClient()
  const { data } = useMe()
  const me = data ?? null
  const serverTimeZone = useInfo().instance.defaultTimeZone
  const local = useStore(visitorLocalTime)
  const preferences = useMemo(() => me?.preferences ?? { ...VISITOR_PREFERENCES, timeZone: local ? browserTimeZone() : '' }, [me, local])
  const timeZone = displayTimeZone(preferences.timeZone, serverTimeZone)
  const fmt = useMemo(() => ({ timeZone, clock24h: preferences.clock24h }), [timeZone, preferences.clock24h])
  return {
    me,
    preferences,
    fmt,
    serverTimeZone,
    localTimeZone: preferences.timeZone && preferences.timeZone !== serverTimeZone ? preferences.timeZone : browserTimeZone(),
    setTimeZone: (tz) => {
      if (!me) {
        visitorLocalTime.set(tz !== '')
        writeLocal(STORAGE_KEYS.visitorLocalTime, tz !== '')
        return
      }
      const next = { ...me.preferences, timeZone: tz }
      qc.setQueryData<Me | null>(keys.me, (m) => (m ? { ...m, preferences: next } : m))
      // Not worth an error message: the calendar already shows the chosen time.
      endpoints.savePreferences(next).catch(() => {})
    },
  }
}
