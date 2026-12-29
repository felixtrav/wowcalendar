import type { FormatOptions } from './time'
import { useViewer } from './useViewer'

/** How to show times to whoever is looking. */
export function useFmt(): FormatOptions {
  return useViewer().fmt
}
