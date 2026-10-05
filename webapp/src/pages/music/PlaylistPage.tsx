import { useEffect, useState } from 'react'
import { useNavigate, useParams } from 'react-router'
import { LuListMusic, LuPencil, LuTrash2 } from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { PlaylistCover } from '@/components/music/MusicCards'
import { TrackList } from '@/components/music/TrackList'
import { useToast } from '@/components/Toast'
import { Modal, inputClass } from '@/pages/settings/components/shared'
import {
  useDeleteMusicPlaylist,
  useMusicPlaylist,
  useRemoveFromMusicPlaylist,
  useRenameMusicPlaylist,
  useReorderMusicPlaylist,
} from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { formatTime } from '@/lib/music/format'
import { useMusicStore } from '@/stores/music'
import { DetailHeader, EmptyState, PlayButtons, Spinner } from './components/shared'
import { errorText } from '@/lib/errors'

export default function MusicPlaylistPage() {
  const { t } = useTranslation('music')
  const toast = useToast()
  const navigate = useNavigate()
  const playlistId = Number(useParams().id)
  const { data: playlist, isLoading } = useMusicPlaylist(playlistId)
  const playTracks = useMusicStore((s) => s.playTracks)
  const rename = useRenameMusicPlaylist()
  const remove = useDeleteMusicPlaylist()
  const removeItem = useRemoveFromMusicPlaylist()
  const reorder = useReorderMusicPlaylist()
  const [renaming, setRenaming] = useState<string | null>(null)
  // Order shown while a reorder is saved, so rows don't jump back meanwhile.
  const [pendingOrder, setPendingOrder] = useState<number[] | null>(null)

  useEffect(() => {
    queueMicrotask(() => setPendingOrder(null))
  }, [playlist])

  if (isLoading) return <Spinner />
  if (!playlist) return <EmptyState icon={<LuListMusic size={40} />} text={t('notFound')} />

  const tracks = pendingOrder
    ? pendingOrder.flatMap((itemId) => playlist.tracks.find((tr) => tr.item_id === itemId) ?? [])
    : playlist.tracks

  const move = (from: number, to: number) => {
    const ids = tracks.map((tr) => tr.item_id)
    const [moved] = ids.splice(from, 1)
    ids.splice(to, 0, moved)
    setPendingOrder(ids)
    reorder.mutate(
      { id: playlist.id, itemIds: ids },
      {
        onError: (err) => {
          setPendingOrder(null)
          toast.error(errorText(err))
        },
      },
    )
  }

  const saveName = (e: React.FormEvent) => {
    e.preventDefault()
    if (!renaming?.trim()) return
    rename.mutate(
      { id: playlist.id, name: renaming.trim() },
      { onSuccess: () => setRenaming(null), onError: (err) => toast.error(errorText(err)) },
    )
  }

  const deletePlaylist = () => {
    if (!window.confirm(t('playlist.deleteConfirm', { name: playlist.name }))) return
    remove.mutate(playlist.id, {
      onSuccess: () => navigate('/music?tab=playlists', { replace: true }),
      onError: (err) => toast.error(errorText(err)),
    })
  }

  return (
    <div className="space-y-8">
      <DetailHeader
        art={<PlaylistCover playlist={playlist} />}
        eyebrow={t('labels.playlist')}
        title={playlist.name}
        meta={`${t('count.songs', { count: playlist.track_count })} · ${formatTime(playlist.duration)}`}
      >
        <PlayButtons
          onPlay={() => playTracks(tracks)}
          onShuffle={() =>
            playTracks(tracks, Math.floor(Math.random() * tracks.length), { shuffle: true })
          }
          disabled={tracks.length === 0}
          playLabel={t('actions.play')}
          shuffleLabel={t('actions.shuffle')}
        />
        <ActionMenu
          items={[
            {
              label: t('actions.rename'),
              icon: <LuPencil size={16} />,
              onClick: () => setRenaming(playlist.name),
            },
            {
              label: t('actions.delete'),
              icon: <LuTrash2 size={16} />,
              onClick: deletePlaylist,
              danger: true,
            },
          ]}
        />
      </DetailHeader>

      {tracks.length === 0 ? (
        <EmptyState icon={<LuListMusic size={40} />} text={t('playlist.empty')} />
      ) : (
        <div className="space-y-2">
          <p className="hidden px-3 text-xs text-fog-500 lg:block">{t('playlist.dragHint')}</p>
          <TrackList
            tracks={tracks}
            onPlay={(i) => playTracks(tracks, i)}
            onMove={move}
            extraMenu={(_track, i) => [
              {
                label: t('actions.removeFromPlaylist'),
                icon: <LuTrash2 size={16} />,
                danger: true,
                separator: true,
                onClick: () =>
                  removeItem.mutate(
                    { id: playlist.id, itemId: tracks[i].item_id },
                    { onError: (err) => toast.error(errorText(err)) },
                  ),
              },
            ]}
          />
        </div>
      )}

      {renaming !== null && (
        <Modal title={t('actions.rename')} onClose={() => setRenaming(null)}>
          <form onSubmit={saveName} className="flex gap-2">
            <input
              value={renaming}
              onChange={(e) => setRenaming(e.target.value)}
              maxLength={200}
              className={inputClass}
              autoFocus
            />
            <button
              type="submit"
              disabled={!renaming.trim() || rename.isPending}
              className="shrink-0 rounded bg-crimson-500 px-4 text-sm font-semibold text-white hover:bg-crimson-600 disabled:opacity-40"
            >
              {t('actions.save')}
            </button>
          </form>
        </Modal>
      )}
    </div>
  )
}
