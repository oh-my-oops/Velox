import { useEffect, useState } from 'react'
import { LuClock } from 'react-icons/lu'
import { useTranslation } from '@/hooks/useTranslation'
import { formatTime } from '@/lib/music/format'
import { useMusicStore } from '@/stores/music'
import { useSleepTimer } from '@/stores/sleepTimer'

const MINUTES = [15, 30, 45, 60, 90]

// SleepTimerButton sets the sleep timer: stop after some minutes, or at the
// end of the current song. While one is set, it shows the time left.
export function SleepTimerButton() {
  const { t } = useTranslation('music')
  const endsAt = useSleepTimer((s) => s.endsAt)
  const start = useSleepTimer((s) => s.start)
  const cancel = useSleepTimer((s) => s.cancel)
  const stopAfterTrack = useMusicStore((s) => s.stopAfterTrack)
  const setStopAfterTrack = useMusicStore((s) => s.setStopAfterTrack)
  const [open, setOpen] = useState(false)
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (endsAt === null) return
    queueMicrotask(() => setNow(Date.now()))
    const id = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(id)
  }, [endsAt])

  const active = endsAt !== null || stopAfterTrack
  const label =
    endsAt !== null
      ? formatTime((endsAt - now) / 1000)
      : stopAfterTrack
        ? t('sleep.endOfTrack')
        : t('sleep.title')
  const choose = (action: () => void) => {
    action()
    setOpen(false)
  }
  const item = 'block w-full px-4 py-2 text-left text-sm text-fog-800 hover:bg-white/10'

  return (
    <div className="relative">
      <button
        onClick={() => setOpen(!open)}
        aria-expanded={open}
        aria-label={t('sleep.title')}
        title={t('sleep.title')}
        className={`inline-flex h-[30px] shrink-0 items-center gap-2 whitespace-nowrap rounded-full px-2.5 text-[13px] transition-colors hover:bg-white/7 hover:text-white ${
          active ? 'bg-white/12 text-white' : 'text-white/72'
        }`}
      >
        <LuClock size={16} />
        {/* Without a timer, a narrow player shows only the clock. */}
        <span className={`tabular-nums ${active ? '' : '@max-[360px]:hidden'}`}>{label}</span>
      </button>
      {open && (
        <>
          <button
            aria-hidden
            tabIndex={-1}
            onClick={() => setOpen(false)}
            className="fixed inset-0 z-10 cursor-default"
          />
          <div className="absolute right-0 top-full z-20 mt-2 min-w-[180px] overflow-hidden rounded-lg bg-[#2a2a2a] py-1 shadow-xl ring-1 ring-white/10">
            {MINUTES.map((m) => (
              <button key={m} onClick={() => choose(() => start(m))} className={item}>
                {t('sleep.minutes', { count: m })}
              </button>
            ))}
            <button
              onClick={() =>
                choose(() => {
                  cancel()
                  setStopAfterTrack(true)
                })
              }
              className={item}
            >
              {t('sleep.endOfTrack')}
            </button>
            {active && (
              <button
                onClick={() =>
                  choose(() => {
                    cancel()
                    setStopAfterTrack(false)
                  })
                }
                className={`${item} border-t border-white/10 text-crimson-500`}
              >
                {t('sleep.off')}
              </button>
            )}
          </div>
        </>
      )}
    </div>
  )
}
