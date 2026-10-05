import { Fragment, useState } from 'react'
import { Link, useNavigate } from 'react-router'
import {
  LuAudioLines,
  LuDisc3,
  LuListEnd,
  LuListPlus,
  LuListStart,
  LuMicVocal,
} from 'react-icons/lu'
import { ActionMenu, type ActionMenuItem } from '@/components/ActionMenu'
import { AddToPlaylistModal } from './AddToPlaylistModal'
import { MusicCover } from './MusicCover'
import { formatTime } from '@/lib/music/format'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import type { MusicTrack } from '@/types/music'

interface TrackListProps {
  tracks: MusicTrack[]
  onPlay: (index: number) => void
  // album: track numbers and disc headers; list: covers and an album column.
  variant?: 'album' | 'list'
  // Extra menu entries for a row (e.g. "Remove from playlist").
  extraMenu?: (track: MusicTrack, index: number) => ActionMenuItem[]
  // Enables drag-and-drop reordering.
  onMove?: (from: number, to: number) => void
}

export function TrackList({ tracks, onPlay, variant = 'list', extraMenu, onMove }: TrackListProps) {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const currentId = useMusicStore((s) => s.queue[s.index]?.track.id)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const playNext = useMusicStore((s) => s.playNext)
  const addToQueue = useMusicStore((s) => s.addToQueue)
  const [addingTrack, setAddingTrack] = useState<number | null>(null)
  const [dragFrom, setDragFrom] = useState<number | null>(null)
  const [dragOver, setDragOver] = useState<number | null>(null)

  const multiDisc = variant === 'album' && new Set(tracks.map((tr) => tr.disc_number)).size > 1

  const menu = (track: MusicTrack, index: number): ActionMenuItem[] => [
    {
      label: t('actions.playNext'),
      icon: <LuListStart size={16} />,
      onClick: () => playNext([track]),
    },
    {
      label: t('actions.addToQueue'),
      icon: <LuListEnd size={16} />,
      onClick: () => addToQueue([track]),
    },
    {
      label: t('actions.addToPlaylist'),
      icon: <LuListPlus size={16} />,
      onClick: () => setAddingTrack(track.id),
    },
    {
      label: t('actions.goToAlbum'),
      icon: <LuDisc3 size={16} />,
      onClick: () => navigate(`/music/albums/${track.album_id}`),
      separator: true,
    },
    ...(track.artist_id
      ? [
          {
            label: t('actions.goToArtist'),
            icon: <LuMicVocal size={16} />,
            onClick: () => navigate(`/music/artists/${track.artist_id}`),
          },
        ]
      : []),
    ...(extraMenu?.(track, index) ?? []),
  ]

  const columns =
    variant === 'album'
      ? 'grid-cols-[2rem_minmax(0,1fr)_auto_auto]'
      : 'grid-cols-[2.75rem_minmax(0,1fr)_auto_auto] md:grid-cols-[2.75rem_minmax(0,2fr)_minmax(0,1.2fr)_auto_auto]'

  return (
    <div>
      {tracks.map((track, i) => {
        const current = track.id === currentId
        const discHeader = multiDisc && (i === 0 || tracks[i - 1].disc_number !== track.disc_number)
        // Only show the track artist where it differs from the album's.
        const showArtist = variant === 'list' || track.artist_name !== track.album_artist_name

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
              onClick={() => onPlay(i)}
              onKeyDown={(e) => e.key === 'Enter' && onPlay(i)}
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
              className={`group grid cursor-pointer items-center gap-3 rounded-md px-3 py-2 transition-colors hover:bg-white/5 ${columns} ${
                dragOver === i && dragFrom !== i ? 'ring-1 ring-crimson-500' : ''
              } ${dragFrom === i ? 'opacity-40' : ''}`}
            >
              {variant === 'album' ? (
                <span
                  className={`text-center text-sm tabular-nums ${current ? 'text-crimson-500' : 'text-fog-500'}`}
                >
                  {current && isPlaying ? (
                    <LuAudioLines size={16} className="mx-auto animate-pulse" />
                  ) : (
                    track.track_number || '–'
                  )}
                </span>
              ) : (
                <div className="relative">
                  <MusicCover image={track.cover} alt="" sizes="44px" className="w-11" />
                  {current && isPlaying && (
                    <span className="absolute inset-0 flex items-center justify-center rounded-md bg-black/60 text-crimson-500">
                      <LuAudioLines size={18} className="animate-pulse" />
                    </span>
                  )}
                </div>
              )}

              <div className="min-w-0">
                <p className={`truncate text-sm ${current ? 'text-crimson-500' : 'text-white'}`}>
                  {track.title}
                </p>
                {showArtist && (
                  <p className="truncate text-xs text-fog-500">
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
                )}
              </div>

              {variant === 'list' && (
                <Link
                  to={`/music/albums/${track.album_id}`}
                  onClick={(e) => e.stopPropagation()}
                  className="hidden truncate text-sm text-fog-500 hover:text-white hover:underline md:block"
                >
                  {track.album_title}
                </Link>
              )}

              <span className="text-sm tabular-nums text-fog-500">
                {formatTime(track.duration)}
              </span>

              <div onClick={(e) => e.stopPropagation()}>
                <ActionMenu items={menu(track, i)} size={18} />
              </div>
            </div>
          </Fragment>
        )
      })}

      {addingTrack !== null && (
        <AddToPlaylistModal trackIds={[addingTrack]} onClose={() => setAddingTrack(null)} />
      )}
    </div>
  )
}
