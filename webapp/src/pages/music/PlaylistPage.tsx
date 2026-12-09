import { useEffect, useState } from 'react'
import { createPortal } from 'react-dom'
import { useNavigate, useParams } from 'react-router'
import { LuListMusic, LuPencil, LuShuffle, LuTrash2 } from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { DownloadButton } from '@/components/music/Downloads'
import { PlaylistCover } from '@/components/music/MusicCards'
import { TrackList } from '@/components/music/TrackList'
import { playerButton } from '@/components/music/ui'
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
import { coverColor } from '@/lib/music/color'
import { isTauri } from '@/platform'
import { useMusicStore } from '@/stores/music'
import { DetailPage, EmptyState, Spinner } from './components/shared'
import { errorText } from '@/lib/errors'
import { confirmed } from '@/lib/desktop/confirm'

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
  if (!playlist) {
    return (
      <div className="px-6 pt-6">
        <EmptyState icon={<LuListMusic size={40} />} text={t('notFound')} />
      </div>
    )
  }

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

  const deletePlaylist = async () => {
    if (!(await confirmed(t('playlist.deleteConfirm', { name: playlist.name })))) return
    remove.mutate(playlist.id, {
      onSuccess: () => navigate('/music?tab=playlists', { replace: true }),
      onError: (err) => toast.error(errorText(err)),
    })
  }

  return (
    <DetailPage
      kind={t('labels.playlist')}
      title={playlist.name}
      art={
        <PlaylistCover
          playlist={playlist}
          sizes="232px"
          className="w-full shadow-[0_4px_60px_rgb(0_0_0/0.5)]"
        />
      }
      meta={[
        t('album.length', {
          songs: t('count.songs', { count: playlist.track_count }),
          minutes: Math.round(playlist.duration / 60),
        }),
      ]}
      color={coverColor(playlist.covers[0])}
      playing={false}
      onPlay={tracks.length > 0 ? () => playTracks(tracks) : undefined}
      actions={
        <>
          <button
            onClick={() =>
              playTracks(tracks, Math.floor(Math.random() * tracks.length), { shuffle: true })
            }
            disabled={tracks.length === 0}
            aria-label={t('actions.shuffle')}
            title={t('actions.shuffle')}
            className={playerButton(false, 'h-9 w-9')}
          >
            <LuShuffle size={28} />
          </button>
          {isTauri() && <DownloadButton tracks={tracks} name={playlist.name} />}
          <ActionMenu
            size={24}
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
        </>
      }
    >
      {tracks.length === 0 ? (
        <EmptyState icon={<LuListMusic size={40} />} text={t('playlist.empty')} />
      ) : (
        <>
          <p className="mb-2 hidden px-3 text-xs text-fog-500 lg:block">{t('playlist.dragHint')}</p>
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
        </>
      )}

      {/* Portal: the modal must cover the whole window, not the page panel. */}
      {renaming !== null &&
        createPortal(
          <div className="relative z-[70]">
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
          </div>,
          document.body,
        )}
    </DetailPage>
  )
}
