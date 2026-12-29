/**
 * localStorage for UI conveniences only (theme, rail pin). Never store
 * secrets here. Every access is wrapped because storage can be unavailable.
 */
export function readLocal<T>(key: string, fallback: T): T {
  try {
    const raw = window.localStorage.getItem(key)
    return raw === null ? fallback : (JSON.parse(raw) as T)
  } catch {
    return fallback
  }
}

export function writeLocal(key: string, value: unknown) {
  try {
    window.localStorage.setItem(key, JSON.stringify(value))
  } catch {
    /* storage unavailable or full: the app works without it */
  }
}

export const STORAGE_KEYS = {
  /** Read by public/theme-init.js before React loads; keep the shape in sync. */
  theme: 'wowcal.theme.v1',
  railPinned: 'wowcal.rail.pinned',
  /** Kinds of special days someone turned off on the calendar. */
  hiddenDays: 'wowcal.hiddenDays',
  /** A visitor asked for their own time zone instead of server time. */
  visitorLocalTime: 'wowcal.visitor.localTime',
} as const
