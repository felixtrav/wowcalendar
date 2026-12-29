import { useEffect, useState } from 'react'

/** The current time, refreshed often enough for "has this run ended?". */
export function useNow(everyMs = 5 * 60_000) {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), everyMs)
    return () => clearInterval(timer)
  }, [everyMs])
  return now
}
