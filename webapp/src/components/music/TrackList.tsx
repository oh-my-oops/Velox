import { Fragment, useState } from 'react'
import { Link } from 'react-router'
import { LuCirclePlus, LuClock3, LuDisc3, LuPause, LuPlay } from 'react-icons/lu'
import { ActionMenu, type ActionMenuItem } from '@/components/ActionMenu'
import { DownloadMark } from './Downloads'
import { MusicCover } from './MusicCover'
import { EqBars, QualityBadge } from './ui'
import { formatTime, isHiRes, isLossless, timeAgo } from '@/lib/music/format'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import { useTrackDownloads } from '@/stores/musicDownloads'
import type { MusicTrack } from '@/types/music'

interface TrackListProps {
  tracks: MusicTrack[]
  onPlay: (index: number) => void
  // album: numbers, disc headers and the user's plays; list: covers, the
  // album and when the song was added.
  variant?: 'album' | 'list'
  // Extra menu entries for a row (e.g. "Remove from playlist").
  extraMenu?: (track: MusicTrack, index: number) => ActionMenuItem[]
  // Enables drag-and-drop reordering.
  onMove?: (from: number, to: number) => void
}

// Columns follow the width of the music page (container "main").
const COLUMNS = {
  album:
    'grid-cols-[32px_minmax(0,1fr)_72px_40px] @min-[640px]/main:grid-cols-[32px_minmax(0,1fr)_120px_96px_40px]',
  list: 'grid-cols-[32px_minmax(0,1fr)_72px_40px] @min-[760px]/main:grid-cols-[32px_minmax(0,4fr)_minmax(0,3fr)_minmax(0,2fr)_96px_40px]',
}
const EXTRA_COLUMN = {
  album: 'hidden @min-[640px]/main:block',
  list: 'hidden @min-[760px]/main:block',
}
// Shown on hover with a mouse; transparent, not hidden, so they stay clickable.
const hoverOnly = 'pointer-fine:opacity-0 group-hover:opacity-100 group-focus-within:opacity-100'

// TrackList is a table of songs: an album's, a playlist's, the library's.
// Clicking a song plays it; clicking the one playing pauses it.
export function TrackList({ tracks, onPlay, variant = 'list', extraMenu, onMove }: TrackListProps) {
  const { t, i18n } = useTranslation('music')
  const currentId = useMusicStore((s) => s.queue[s.index]?.track.id)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const { menu, addToPlaylist, modal } = useTrackMenu()
  const downloads = useTrackDownloads()
  const [dragFrom, setDragFrom] = useState<number | null>(null)
  const [dragOver, setDragOver] = useState<number | null>(null)

  const multiDisc = variant === 'album' && new Set(tracks.map((tr) => tr.disc_number)).size > 1
  const columns = COLUMNS[variant]
  const extra = EXTRA_COLUMN[variant]

  return (
    <div>
      <div
        className={`mb-2 grid h-9 items-center gap-4 border-b border-white/10 px-3 text-[13px] text-fog-600 ${columns}`}
      >
        <span className="text-center">#</span>
        <span>{t('table.title')}</span>
        {variant === 'album' ? (
          <span className={extra}>{t('table.plays')}</span>
        ) : (
          <>
            <span className={extra}>{t('labels.album')}</span>
            <span className={extra}>{t('table.added')}</span>
          </>
        )}
        <span className="flex justify-end" title={t('table.duration')}>
          <LuClock3 size={16} />
        </span>
        <span />
      </div>

      {tracks.map((track, i) => {
        const current = track.id === currentId
        const discHeader = multiDisc && (i === 0 || tracks[i - 1].disc_number !== track.disc_number)
        const quality = isHiRes(track) ? 'hires' : isLossless(track) ? 'lossless' : ''
        const play = () => (current ? togglePlay() : onPlay(i))
        const download = downloads.get(track.id)

        return (
          <Fragment key={`${track.id}-${i}`}>
            {discHeader && (
              <p className="flex items-center gap-2 px-3 pb-1 pt-4 text-xs font-semibold uppercase tracking-wider text-fog-500">
                <LuDisc3 size={14} />
                {t('album.disc', { n: track.disc_number })}
              </p>
            )}
            <div
              role="button"
              tabIndex={0}
              onClick={play}
              onKeyDown={(e) => e.key === 'Enter' && play()}
              draggable={!!onMove}
              onDragStart={() => setDragFrom(i)}
              onDragOver={(e) => {
                if (dragFrom === null) return
                e.preventDefault()
                setDragOver(i)
              }}
              onDrop={() => {
                if (dragFrom !== null && dragFrom !== i) onMove?.(dragFrom, i)
                setDragFrom(null)
                setDragOver(null)
              }}
              onDragEnd={() => {
                setDragFrom(null)
                setDragOver(null)
              }}
              className={`group grid min-h-14 cursor-pointer items-center gap-4 rounded px-3 transition-colors hover:bg-white/7 ${columns} ${
                dragOver === i && dragFrom !== i ? 'ring-1 ring-crimson-500' : ''
              } ${dragFrom === i ? 'opacity-40' : ''}`}
            >
              <span className="grid place-items-center text-[15px] tabular-nums text-fog-600">
                <span className="pointer-fine:group-hover:hidden">
                  {current ? (
                    <EqBars paused={!isPlaying} />
                  ) : variant === 'album' ? (
                    track.track_number || '–'
                  ) : (
                    i + 1
                  )}
                </span>
                <span className="hidden text-white pointer-fine:group-hover:block">
                  {current && isPlaying ? (
                    <LuPause size={14} className="fill-current" />
                  ) : (
                    <LuPlay size={14} className="fill-current" />
                  )}
                </span>
              </span>

              <div className="flex min-w-0 items-center gap-3">
                {variant === 'list' && (
                  <MusicCover image={track.cover} alt="" sizes="40px" className="w-10 !rounded" />
                )}
                <div className="min-w-0">
                  <p
                    className={`truncate text-[15px] ${current ? 'text-crimson-500' : 'text-white'}`}
                  >
                    {track.title}
                  </p>
                  <p className="mt-0.5 truncate text-[13px] text-fog-600">
                    {variant === 'list' && quality && (
                      <>
                        <QualityBadge quality={quality} />{' '}
                      </>
                    )}
                    {track.artist_id ? (
                      <Link
                        to={`/music/artists/${track.artist_id}`}
                        onClick={(e) => e.stopPropagation()}
                        className="hover:text-white hover:underline"
                      >
                        {track.artist_name}
                      </Link>
                    ) : (
                      track.artist_name
                    )}
                  </p>
                </div>
              </div>

              {variant === 'album' ? (
                <span className={`text-sm tabular-nums text-fog-600 ${extra}`}>
                  {track.play_count ?? 0}
                </span>
              ) : (
                <>
                  <Link
                    to={`/music/albums/${track.album_id}`}
                    onClick={(e) => e.stopPropagation()}
                    className={`truncate text-sm text-fog-600 hover:text-white hover:underline ${extra}`}
                  >
                    {track.album_title}
                  </Link>
                  <span className={`truncate text-sm text-fog-600 ${extra}`}>
                    {timeAgo(track.created_at, i18n.language)}
                  </span>
                </>
              )}

              <span className="flex items-center justify-end gap-4 text-sm tabular-nums text-fog-600">
                <button
                  onClick={(e) => {
                    e.stopPropagation()
                    addToPlaylist([track.id])
                  }}
                  aria-label={t('actions.addToPlaylist')}
                  title={t('actions.addToPlaylist')}
                  className={`hidden h-8 w-8 place-items-center text-fog-600 hover:text-white @min-[760px]/main:grid ${hoverOnly}`}
                >
                  <LuCirclePlus size={16} />
                </button>
                {download && <DownloadMark download={download} />}
                {formatTime(track.duration)}
              </span>

              <div onClick={(e) => e.stopPropagation()} className={hoverOnly}>
                <ActionMenu items={menu(track, extraMenu?.(track, i))} size={18} />
              </div>
            </div>
          </Fragment>
        )
      })}

      {modal}
    </div>
  )
}
