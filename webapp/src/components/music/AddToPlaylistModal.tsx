import { useState } from 'react'
import { createPortal } from 'react-dom'
import { PlaylistCover } from './MusicCards'
import { useToast } from '@/components/Toast'
import { Modal, inputClass } from '@/pages/settings/components/shared'
import {
  useAddToMusicPlaylist,
  useCreateMusicPlaylist,
  useMusicPlaylists,
} from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'

interface AddToPlaylistModalProps {
  trackIds: number[]
  onClose: () => void
}

// AddToPlaylistModal adds tracks to an existing playlist or a new one.
export function AddToPlaylistModal({ trackIds, onClose }: AddToPlaylistModalProps) {
  const { t } = useTranslation('music')
  const toast = useToast()
  const { data: playlists } = useMusicPlaylists()
  const add = useAddToMusicPlaylist()
  const create = useCreateMusicPlaylist()
  const [name, setName] = useState('')

  const done = (playlistName: string) => {
    toast.success(t('playlist.added', { name: playlistName }))
    onClose()
  }
  const failed = (err: Error) => toast.error(errorText(err))

  const createPlaylist = (e: React.FormEvent) => {
    e.preventDefault()
    create.mutate(
      { name: name.trim(), trackIds },
      { onSuccess: (p) => done(p.name), onError: failed },
    )
  }

  // Portal + z-index: the modal must also cover the full-screen player.
  return createPortal(
    <div className="relative z-[70]">
      <Modal title={t('actions.addToPlaylist')} onClose={onClose}>
        <form onSubmit={createPlaylist} className="mb-4 flex gap-2">
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder={t('playlist.namePlaceholder')}
            maxLength={200}
            className={inputClass}
            autoFocus
          />
          <button
            type="submit"
            disabled={!name.trim() || create.isPending}
            className="shrink-0 rounded bg-crimson-500 px-4 text-sm font-semibold text-white transition-colors hover:bg-crimson-600 disabled:opacity-40"
          >
            {t('actions.create')}
          </button>
        </form>
        <div className="-mx-2 max-h-80 overflow-y-auto">
          {playlists?.map((p) => (
            <button
              key={p.id}
              onClick={() =>
                add.mutate(
                  { id: p.id, trackIds },
                  { onSuccess: () => done(p.name), onError: failed },
                )
              }
              disabled={add.isPending}
              className="flex w-full items-center gap-3 rounded px-2 py-2 text-left transition-colors hover:bg-white/5 disabled:opacity-50"
            >
              <PlaylistCover playlist={p} className="h-11 w-11 shrink-0" />
              <span className="min-w-0">
                <span className="block truncate text-sm text-white">{p.name}</span>
                <span className="block text-xs text-fog-500">
                  {t('count.songs', { count: p.track_count })}
                </span>
              </span>
            </button>
          ))}
        </div>
      </Modal>
    </div>,
    document.body,
  )
}
