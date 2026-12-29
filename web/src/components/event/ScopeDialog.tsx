import { lazy, Suspense, useCallback, useRef, useState, type ReactNode } from 'react'
import type { EditScope } from '@/api/types'

// Loads the first time it is asked.
const ScopeDialogView = lazy(() => import('./ScopeDialogView'))

export type Pending = { kind: 'edit' | 'delete'; disableThis: boolean; resolve: (s: EditScope | null) => void }

export type ScopeAsk = (kind: 'edit' | 'delete', opts?: { disableThis?: boolean }) => Promise<EditScope | null>

/**
 * Promise-based "This event / This and following / All events" prompt for
 * recurring events.
 */
export function useScopePrompt(): { ask: ScopeAsk; element: ReactNode } {
  const [pending, setPending] = useState<Pending | null>(null)
  const [choice, setChoice] = useState<EditScope>('this')
  const resolved = useRef(false)
  const [asked, setAsked] = useState(false)

  const ask = useCallback<ScopeAsk>((kind, opts) => {
    return new Promise<EditScope | null>((resolve) => {
      resolved.current = false
      const disableThis = !!opts?.disableThis
      setChoice(disableThis ? 'following' : 'this')
      setAsked(true)
      setPending({ kind, disableThis, resolve })
    })
  }, [])

  const finish = (value: EditScope | null) => {
    if (pending && !resolved.current) {
      resolved.current = true
      pending.resolve(value)
    }
    setPending(null)
  }

  const element = asked ? (
    <Suspense fallback={null}>
      <ScopeDialogView pending={pending} choice={choice} setChoice={setChoice} finish={finish} />
    </Suspense>
  ) : null
  return { ask, element }
}
