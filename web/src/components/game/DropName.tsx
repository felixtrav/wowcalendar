import { useLayoutEffect, useRef, useState, type CSSProperties } from 'react'

const FADE = 24 // px, as in drops.css
const SPEED = 30 // px per second
const WAIT = 0.8 // seconds, at either end
const BACK = 0.125 // seconds

/** Waits, scrolls `shift` pixels, waits and rushes back. */
function scrolling(shift: number) {
  const there = WAIT + shift / SPEED
  const time = there + WAIT + BACK
  const at = (seconds: number) => `${((seconds / time) * 100).toFixed(2)}%`
  return {
    '--shift': `${shift}px`,
    '--time': `${time.toFixed(3)}s`,
    '--pace': `linear(0, 0 ${at(WAIT)}, 1 ${at(there)}, 1 ${at(there + WAIT)}, 0)`,
  } as CSSProperties
}

/** An item's name on one line. Only when it doesn't fit does it fade out, and scroll while its row is pointed at. */
export function DropName({ name, color }: { name: string; color?: string }) {
  const line = useRef<HTMLSpanElement>(null)
  const text = useRef<HTMLSpanElement>(null)
  const [hidden, setHidden] = useState(0)
  useLayoutEffect(() => {
    if (!line.current || !text.current) return
    const measure = () => setHidden(Math.max(0, (text.current?.offsetWidth ?? 0) - (line.current?.offsetWidth ?? 0)))
    // The text changes size too, when its font arrives.
    const observer = new ResizeObserver(measure)
    observer.observe(line.current)
    observer.observe(text.current)
    return () => observer.disconnect()
  }, [])
  // Rounding alone can make a pixel of difference.
  const long = hidden > 1
  return (
    <span
      ref={line}
      data-long={long || undefined}
      className="drop-name min-w-0 text-base leading-5 font-bold underline-offset-2 group-hover:underline"
      // Far enough for the end to clear the fade.
      style={{ color, ...(long && scrolling(hidden + FADE)) }}
    >
      <span ref={text}>{name}</span>
    </span>
  )
}
