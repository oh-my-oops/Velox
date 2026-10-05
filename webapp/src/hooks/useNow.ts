import { useEffect, useState } from 'react'

// The current time, refreshed every `intervalMs`. Reading the clock in render
// would make it impure; this keeps "what's on now" moving on its own.
export function useNow(intervalMs: number): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    const timer = setInterval(() => setNow(Date.now()), intervalMs)
    return () => clearInterval(timer)
  }, [intervalMs])
  return now
}
