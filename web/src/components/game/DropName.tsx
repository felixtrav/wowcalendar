import { useLayoutEffect, useRef, useState, type CSSProperties } from 'react'

const FADE = 24 // px, as in drops.css
const SPEED = 30 // px per second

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
  // Far enough for the end to clear the fade; the animation moves for 70% of its time.
  const shift = hidden + FADE
  const scroll = long ? ({ '--shift': `${shift}px`, '--time': `${Math.max(3, shift / SPEED / 0.7)}s` } as CSSProperties) : undefined
  return (
    <span
      ref={line}
      data-long={long || undefined}
      className="drop-name min-w-0 text-base leading-5 font-bold underline-offset-2 group-hover:underline"
      style={{ color, ...scroll }}
    >
      <span ref={text}>{name}</span>
    </span>
  )
}
