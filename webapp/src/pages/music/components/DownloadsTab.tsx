import { useState } from 'react'
import { useNavigate } from 'react-router'
import { useQueryClient } from '@tanstack/react-query'
import {
  LuCircleAlert,
  LuCircleArrowDown,
  LuDisc3,
  LuShuffle,
  LuTrash2,
  LuWifiOff,
} from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { MusicCover } from '@/components/music/MusicCover'
import { TrackRow } from '@/components/music/TrackRow'
import { PlayFab, pillButton, playerButton } from '@/components/music/ui'
import { formatBytes } from '@/pages/settings/components/shared'
import { useTrackMenu } from '@/hooks/useTrackMenu'
import { useTranslation } from '@/hooks/useTranslation'
import { confirmed } from '@/lib/desktop/confirm'
import { useMusicStore } from '@/stores/music'
import {
  downloadTracks,
  removeDownloads,
  serverReachable,
  useMusicDownloads,
  useTrackDownloads,
  type MusicDownload,
} from '@/stores/musicDownloads'
import type { ImageResource } from '@/types/api'
import type { MusicTrack } from '@/types/music'
import { EmptyState } from './shared'

interface DownloadedAlbum {
  id: number
  title: string
  artist: string
  cover: ImageResource | null
  tracks: MusicTrack[] // in album order
}

// Albums by title, their songs in album order.
function byAlbum(downloads: MusicDownload[]): DownloadedAlbum[] {
  const albums = new Map<number, DownloadedAlbum>()
  for (const { track } of downloads) {
    const album = albums.get(track.album_id) ?? {
      id: track.album_id,
      title: track.album_title,
      artist: track.album_artist_name || track.artist_name,
      cover: track.cover,
      tracks: [],
    }
    album.tracks.push(track)
    albums.set(track.album_id, album)
  }
  const sorted = [...albums.values()].sort((a, b) => a.title.localeCompare(b.title) || a.id - b.id)
  for (const album of sorted) {
    album.tracks.sort(
      (a, b) =>
        a.disc_number - b.disc_number ||
        a.track_number - b.track_number ||
        a.title.localeCompare(b.title),
    )
  }
  return sorted
}

// A line of status: an icon, the text and an action.
function StatusLine({
  icon,
  text,
  action,
  onAction,
  disabled = false,
}: {
  icon: React.ReactNode
  text: string
  action: string
  onAction: () => void
  disabled?: boolean
}) {
  return (
    <div className="flex items-center gap-3 rounded-lg bg-white/7 py-1.5 pl-4 pr-1.5 text-sm text-white">
      <span className="shrink-0 text-fog-600">{icon}</span>
      <p className="min-w-0 flex-1 py-1.5">{text}</p>
      <button onClick={onAction} disabled={disabled} className={pillButton}>
        {action}
      </button>
    </div>
  )
}

// DownloadsTab lists the songs saved on this computer, by album (desktop
// app). When the app starts without its server it opens here, with a way to
// try again.
export function DownloadsTab() {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const offline = useMusicDownloads((s) => s.offline)
  const downloads = [...useTrackDownloads().values()]
  const playTracks = useMusicStore((s) => s.playTracks)
  const { menu, modal } = useTrackMenu()
  const [checking, setChecking] = useState(false)

  const unfinished = downloads.filter((d) => d.state === 'queued' || d.state === 'downloading')
  const failed = downloads.filter((d) => d.state === 'failed')
  const saved = downloads.filter((d) => d.state === 'done')
  const albums = byAlbum(saved)
  // Every song ready to play, in the order shown.
  const queue = albums.flatMap((a) => a.tracks)
  const size = saved.reduce((sum, d) => sum + d.size, 0)

  const reconnect = async () => {
    setChecking(true)
    const reachable = await serverReachable()
    setChecking(false)
    if (!reachable) return
    useMusicDownloads.setState({ offline: false })
    void queryClient.invalidateQueries()
    navigate('/')
  }

  const stop = async () => {
    if (await confirmed(t('downloads.stopConfirm'))) {
      removeDownloads(unfinished.map((d) => d.track.id))
    }
  }

  const removeAlbum = async (album: DownloadedAlbum) => {
    if (await confirmed(t('downloads.removeConfirm', { name: album.title }))) {
      removeDownloads(album.tracks.map((tr) => tr.id))
    }
  }

  return (
    <div className="space-y-2 pb-8">
      {offline && (
        <StatusLine
          icon={<LuWifiOff size={18} />}
          text={t('downloads.offline')}
          action={t('player.retry')}
          onAction={reconnect}
          disabled={checking}
        />
      )}
      {unfinished.length > 0 && (
        <StatusLine
          icon={
            <span className="block h-[18px] w-[18px] animate-spin rounded-full border-2 border-current border-t-transparent" />
          }
          text={t('downloads.progress', { count: unfinished.length })}
          action={t('downloads.stop')}
          onAction={stop}
        />
      )}
      {failed.length > 0 && (
        <StatusLine
          icon={<LuCircleAlert size={18} className="text-crimson-500" />}
          text={t('downloads.failedCount', { count: failed.length })}
          action={t('player.retry')}
          onAction={() => downloadTracks(failed.map((d) => d.track))}
        />
      )}

      {queue.length === 0 ? (
        <EmptyState icon={<LuCircleArrowDown size={40} />} text={t('downloads.empty')} />
      ) : (
        <>
          <div className="flex items-center gap-5 py-3">
            <PlayFab playing={false} onClick={() => playTracks(queue)} label={t('actions.play')} />
            <button
              onClick={() =>
                playTracks(queue, Math.floor(Math.random() * queue.length), { shuffle: true })
              }
              aria-label={t('actions.shuffle')}
              title={t('actions.shuffle')}
              className={playerButton(false, 'h-9 w-9')}
            >
              <LuShuffle size={28} />
            </button>
            <p className="text-sm text-fog-600">
              {t('downloads.summary', {
                songs: t('count.songs', { count: queue.length }),
                size: formatBytes(size),
              })}
            </p>
          </div>

          {albums.map((album) => (
            <section key={album.id} aria-label={album.title} className="pt-3">
              <div className="flex items-center gap-3 px-2 pb-1">
                <MusicCover image={album.cover} alt="" sizes="48px" className="w-12 !rounded" />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-base font-semibold text-white">{album.title}</p>
                  <p className="truncate text-[13px] text-fog-600">{album.artist}</p>
                </div>
                <ActionMenu
                  size={20}
                  items={[
                    {
                      label: t('actions.goToAlbum'),
                      icon: <LuDisc3 size={16} />,
                      onClick: () => navigate(`/music/albums/${album.id}`),
                    },
                    {
                      label: t('actions.removeDownload'),
                      icon: <LuTrash2 size={16} />,
                      danger: true,
                      onClick: () => void removeAlbum(album),
                    },
                  ]}
                />
              </div>
              {album.tracks.map((track) => (
                <TrackRow
                  key={track.id}
                  track={track}
                  onPlay={() => playTracks(queue, queue.indexOf(track))}
                  menu={menu(track)}
                />
              ))}
            </section>
          ))}
        </>
      )}
      {modal}
    </div>
  )
}
