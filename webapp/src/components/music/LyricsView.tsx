import { useEffect, useRef } from 'react'
import { LuLoaderCircle } from 'react-icons/lu'
import { useMusicLyrics } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'
import { useMusicProgress, useMusicStore } from '@/stores/music'

// Lines show up a little early: the eye reads ahead of the singer.
const LEAD = 0.3
// Lines shown by the small lyrics card.
const COMPACT_LINES = 5

// Sung lines turn white; the ones to come stay dark.
const lineColor = (i: number, active: number) =>
  i === active ? 'text-white' : i < active ? 'text-white/62' : 'text-black/55'

// LyricsView shows a track's lyrics on a card of the cover's colour. Synced
// lyrics follow the playback, keeping the current line a third of the way
// down; clicking a line seeks to it. Compact, it shows the line being sung
// with the one before it, and nothing while there are no lyrics.
export function LyricsView({ trackId, compact = false }: { trackId: number; compact?: boolean }) {
  const { t } = useTranslation('music')
  const { data: lyrics, isLoading, isError, isFetching, error, refetch } = useMusicLyrics(trackId)
  const time = useMusicProgress((s) => s.time)
  const seek = useMusicStore((s) => s.seek)
  const containerRef = useRef<HTMLDivElement>(null)
  const activeRef = useRef<HTMLButtonElement>(null)
  const jumped = useRef(false)

  let active = -1
  if (lyrics?.synced) {
    for (let i = 0; i < lyrics.lines.length && lyrics.lines[i].time <= time + LEAD; i++) active = i
  }

  useEffect(() => {
    const box = containerRef.current
    const line = activeRef.current
    if (!box || !line) return
    // Scroll only the lyrics box, never the page around it; the first time
    // straight to the line.
    box.scrollTo({
      top: line.offsetTop - box.clientHeight * 0.32,
      behavior: jumped.current ? 'smooth' : 'auto',
    })
    jumped.current = true
  }, [active])

  if (compact) {
    if (!lyrics) return null
    const start = Math.max(Math.min(active - 1, lyrics.lines.length - COMPACT_LINES), 0)
    return (
      <div className="px-4 pb-[18px]">
        {lyrics.lines.slice(start, start + COMPACT_LINES).map((line, k) => (
          <p
            key={start + k}
            className={`py-[3px] text-xl font-extrabold leading-[1.3] tracking-[-0.01em] ${
              lyrics.synced ? lineColor(start + k, active) : 'text-white/62'
            }`}
          >
            {line.text || '♪'}
          </p>
        ))}
      </div>
    )
  }

  // A retry keeps the query in its error state while it runs.
  if (isLoading || (isError && isFetching)) {
    return (
      <div className="grid h-full place-items-center text-fog-500">
        <LuLoaderCircle size={24} className="animate-spin" />
      </div>
    )
  }
  if (isError) {
    // The lookup failed, as when the online lyrics service is down: not the
    // same as a song without lyrics, so offer to try again.
    return (
      <div className="flex h-full flex-col items-center justify-center gap-3 px-6 text-center">
        <p className="text-fog-600">{errorText(error)}</p>
        <button
          onClick={() => refetch()}
          className="text-sm font-semibold text-white hover:underline"
        >
          {t('player.retry')}
        </button>
      </div>
    )
  }
  if (!lyrics) {
    return (
      <p className="grid h-full place-items-center px-6 text-center text-fog-600">
        {t('player.noLyrics')}
      </p>
    )
  }

  return (
    <div className="music-lyrics-card h-full overflow-hidden">
      <div
        ref={containerRef}
        className="relative h-full overflow-y-auto px-6 pb-[40%] pt-9 [mask-image:linear-gradient(transparent,#000_8%,#000_88%,transparent)] [scrollbar-width:none] sm:px-10"
      >
        {lyrics.synced
          ? lyrics.lines.map((line, i) => (
              <button
                key={i}
                ref={i === active ? activeRef : undefined}
                onClick={() => seek(line.time)}
                className={`block w-full py-1.5 text-left text-[clamp(22px,2.2vw,32px)] font-extrabold leading-[1.28] tracking-[-0.015em] transition-colors duration-300 hover:underline ${lineColor(i, active)}`}
              >
                {line.text || '♪'}
              </button>
            ))
          : lyrics.lines.map((line, i) =>
              line.text ? (
                <p key={i} className="py-0.5 text-lg font-bold text-white/80">
                  {line.text}
                </p>
              ) : (
                <div key={i} className="h-5" />
              ),
            )}
        {lyrics.source === 'lrclib' && (
          <p className="mt-7 text-xs font-semibold text-white/70">{t('player.lyricsFrom')}</p>
        )}
      </div>
    </div>
  )
}
