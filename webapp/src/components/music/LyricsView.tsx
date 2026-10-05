import { useEffect, useRef } from 'react'
import { LuLoaderCircle } from 'react-icons/lu'
import { useMusicLyrics } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicProgress, useMusicStore } from '@/stores/music'

// Lines show up a little early: the eye reads ahead of the singer.
const LEAD = 0.3

// LyricsView shows a track's lyrics. Synced lyrics follow the playback,
// keeping the current line centred; clicking a line seeks to it.
export function LyricsView({ trackId }: { trackId: number }) {
  const { t } = useTranslation('music')
  const { data: lyrics, isLoading } = useMusicLyrics(trackId)
  const time = useMusicProgress((s) => s.time)
  const seek = useMusicStore((s) => s.seek)
  const containerRef = useRef<HTMLDivElement>(null)
  const activeRef = useRef<HTMLButtonElement>(null)

  let active = -1
  if (lyrics?.synced) {
    for (let i = 0; i < lyrics.lines.length && lyrics.lines[i].time <= time + LEAD; i++) active = i
  }

  useEffect(() => {
    const box = containerRef.current
    const line = activeRef.current
    if (!box || !line) return
    // Scroll only the lyrics box, never the page around it.
    box.scrollTo({
      top: line.offsetTop - box.clientHeight / 2 + line.clientHeight / 2,
      behavior: 'smooth',
    })
  }, [active])

  if (isLoading) {
    return (
      <div className="flex h-full items-center justify-center text-fog-500">
        <LuLoaderCircle size={24} className="animate-spin" />
      </div>
    )
  }
  if (!lyrics) {
    return (
      <p className="flex h-full items-center justify-center text-fog-500">{t('player.noLyrics')}</p>
    )
  }

  return (
    <div ref={containerRef} className="relative h-full overflow-y-auto px-2 py-[30%]">
      {lyrics.synced
        ? lyrics.lines.map((line, i) => (
            <button
              key={i}
              ref={i === active ? activeRef : undefined}
              onClick={() => seek(line.time)}
              className={`block w-full py-1.5 text-left text-xl font-bold transition-colors duration-300 lg:text-2xl ${
                i === active
                  ? 'text-white'
                  : i < active
                    ? 'text-white/40'
                    : 'text-white/25 hover:text-white/50'
              }`}
            >
              {line.text || '♪'}
            </button>
          ))
        : lyrics.lines.map((line, i) =>
            line.text ? (
              <p key={i} className="py-0.5 text-lg text-white/80">
                {line.text}
              </p>
            ) : (
              <div key={i} className="h-5" />
            ),
          )}
      {lyrics.source === 'lrclib' && (
        <p className="mt-8 text-xs text-fog-500">{t('player.lyricsFrom')}</p>
      )}
    </div>
  )
}
