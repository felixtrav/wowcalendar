import { useEffect, useMemo } from 'react'
import { useInfoQuery, useMe, useThemes } from '@/api/queries'
import { useMediaQuery } from '@/lib/useMediaQuery'
import { BUILTIN_THEMES, compileTheme } from './compile'
import { applyTheme, DARK_SCHEME, persistTheme } from './runtime'

/** Applies the member's theme and mode (visitors get the default) and the guild's accent to <html>. Renders nothing. */
export function ThemeController() {
  const { data: me } = useMe()
  const { data: info } = useInfoQuery()
  const { data: themesData } = useThemes(false, !!me)
  // Re-applies the theme when the OS switches between light and dark.
  const systemDark = useMediaQuery(DARK_SCHEME)

  const themeId = me?.preferences.themeId || 'default'
  const mode = me?.preferences.colorMode ?? 'dark'
  const accent = (me?.instance ?? info?.instance)?.accentColor || undefined

  const compiled = useMemo(() => {
    const list = themesData?.themes ?? info?.themes ?? BUILTIN_THEMES
    const theme = list.find((t) => t.id === themeId) ?? BUILTIN_THEMES.find((t) => t.id === themeId) ?? BUILTIN_THEMES[0]
    return theme ? compileTheme(theme, accent) : null
  }, [themesData, info, themeId, accent])

  useEffect(() => {
    // Until we know who is here, keep what theme-init.js painted.
    if (!compiled || me === undefined || !info) return
    applyTheme(compiled, mode)
    persistTheme(compiled, mode)
  }, [compiled, mode, systemDark, me, info])

  return null
}
