import { useState } from 'react'
import { useNavigate } from 'react-router'
import {
  LuCircleArrowDown,
  LuDisc3,
  LuListEnd,
  LuListPlus,
  LuListStart,
  LuMicVocal,
  LuTrash2,
} from 'react-icons/lu'
import type { ActionMenuItem } from '@/components/ActionMenu'
import { AddToPlaylistModal } from '@/components/music/AddToPlaylistModal'
import { useTranslation } from '@/hooks/useTranslation'
import { isTauri } from '@/platform'
import { useMusicStore } from '@/stores/music'
import { downloadTracks, removeDownloads, useTrackDownloads } from '@/stores/musicDownloads'
import type { MusicTrack } from '@/types/music'

// useTrackMenu builds the menu of a song: queue it, add it to a playlist,
// save it on this computer (desktop app), open its album or artist. Render
// `modal`: it is the playlist picker.
export function useTrackMenu() {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const playNext = useMusicStore((s) => s.playNext)
  const addToQueue = useMusicStore((s) => s.addToQueue)
  const setNowPlaying = useMusicStore((s) => s.setNowPlaying)
  const downloads = useTrackDownloads()
  const [adding, setAdding] = useState<number[] | null>(null)

  // Leaving for a page closes the full-screen player.
  const go = (path: string) => {
    setNowPlaying(null)
    navigate(path)
  }

  const menu = (track: MusicTrack, extra: ActionMenuItem[] = []): ActionMenuItem[] => [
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
      onClick: () => setAdding([track.id]),
    },
    ...(!isTauri()
      ? []
      : !downloads.has(track.id) || downloads.get(track.id)?.state === 'failed'
        ? [
            {
              label: t('actions.download'),
              icon: <LuCircleArrowDown size={16} />,
              onClick: () => downloadTracks([track]),
            },
          ]
        : [
            {
              label: t('actions.removeDownload'),
              icon: <LuTrash2 size={16} />,
              onClick: () => removeDownloads([track.id]),
            },
          ]),
    {
      label: t('actions.goToAlbum'),
      icon: <LuDisc3 size={16} />,
      onClick: () => go(`/music/albums/${track.album_id}`),
      separator: true,
    },
    ...(track.artist_id
      ? [
          {
            label: t('actions.goToArtist'),
            icon: <LuMicVocal size={16} />,
            onClick: () => go(`/music/artists/${track.artist_id}`),
          },
        ]
      : []),
    ...extra,
  ]

  const modal = adding && <AddToPlaylistModal trackIds={adding} onClose={() => setAdding(null)} />
  return { menu, addToPlaylist: setAdding, modal }
}
