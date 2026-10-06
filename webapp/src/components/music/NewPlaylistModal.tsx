import { useState } from 'react'
import { createPortal } from 'react-dom'
import { useNavigate } from 'react-router'
import { useToast } from '@/components/Toast'
import { Modal, inputClass } from '@/pages/settings/components/shared'
import { useCreateMusicPlaylist } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'

// NewPlaylistModal creates an empty playlist and opens it.
export function NewPlaylistModal({ onClose }: { onClose: () => void }) {
  const { t } = useTranslation('music')
  const toast = useToast()
  const navigate = useNavigate()
  const create = useCreateMusicPlaylist()
  const [name, setName] = useState('')

  const submit = (e: React.FormEvent) => {
    e.preventDefault()
    create.mutate(
      { name: name.trim() },
      {
        onSuccess: (p) => {
          onClose()
          navigate(`/music/playlists/${p.id}`)
        },
        onError: (err) => toast.error(errorText(err)),
      },
    )
  }

  return createPortal(
    <div className="relative z-[70]">
      <Modal title={t('actions.newPlaylist')} onClose={onClose}>
        <form onSubmit={submit} className="flex gap-2">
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
      </Modal>
    </div>,
    document.body,
  )
}
