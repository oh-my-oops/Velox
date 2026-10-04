import { useState } from 'react'
import { createPortal } from 'react-dom'
import { useQueryClient } from '@tanstack/react-query'
import { LuCaptions, LuLoaderCircle, LuTrash2, LuX } from 'react-icons/lu'
import { useDeleteSubtitle, useSubtitles, streamingKeys } from '@/hooks/stores/useMedia'
import { parseSubtitleLabel } from '@/lib/languages'

interface SubtitleManagerModalProps {
  mediaId: number
  onClose: () => void
  /** Called after a successful delete so the owner can refresh its own copy. */
  onDeleted?: () => void
}

/**
 * Lists the subtitles available for one media and lets the user remove the ones
 * that are theirs to remove.
 *
 * The list comes from the playback response, which already marks each track with
 * is_own_upload, so this never has to work out who owns what.
 */
export function SubtitleManagerModal({ mediaId, onClose, onDeleted }: SubtitleManagerModalProps) {
  const { data: subtitles = [], isLoading } = useSubtitles(mediaId)
  // The server orders subtitles by language, which buries an upload wherever its
  // language falls in the alphabet — a Vietnamese upload lands past a dozen system
  // tracks, out of sight below the scroll. Own uploads are the only rows this modal
  // can act on, so they are lifted to the top. sort is stable, which keeps the
  // server's language order inside each group.
  const ordered = [...subtitles].sort((a, b) => Number(b.is_own_upload) - Number(a.is_own_upload))
  const deleteMutation = useDeleteSubtitle()
  const queryClient = useQueryClient()
  const [confirmId, setConfirmId] = useState<number | null>(null)
  // A failed delete is reported inside the modal, which stays open afterwards.
  // Success says itself — the row disappears from the list.
  const [deleteError, setDeleteError] = useState<string | null>(null)

  const handleDelete = (subtitleId: number) => {
    setDeleteError(null)
    deleteMutation.mutate(subtitleId, {
      onSuccess: () => {
        setConfirmId(null)
        // Refetch this title's playback entry so the deleted row leaves the list.
        // Scoped to one media rather than streamingKeys.all: a broad invalidation
        // would reach a mounted player and make it reload the video.
        queryClient.refetchQueries({ queryKey: streamingKeys.playbackInfo(mediaId) })
        onDeleted?.()
      },
      onError: (err: unknown) =>
        setDeleteError((err as Error)?.message || 'Could not delete the subtitle'),
    })
  }

  return createPortal(
    <div
      className="fixed inset-0 z-[9999] flex items-center justify-center bg-black/70 p-4"
      onClick={onClose}
    >
      <div
        className="flex max-h-[80vh] w-full max-w-lg flex-col rounded-xl bg-[#1a1a1a] shadow-2xl ring-1 ring-white/10"
        onClick={(e) => e.stopPropagation()}
      >
        <div className="flex items-center justify-between border-b border-white/10 px-5 py-4">
          <h2 className="text-base font-semibold text-white">Subtitles</h2>
          <button
            onClick={onClose}
            aria-label="Close"
            className="text-white/50 transition-colors hover:text-white"
          >
            <LuX size={20} />
          </button>
        </div>

        {deleteError && (
          <p className="border-b border-white/5 px-5 py-2.5 text-xs text-red-400">{deleteError}</p>
        )}

        <div className="min-h-0 flex-1 overflow-y-auto">
          {isLoading ? (
            <div className="flex items-center justify-center gap-2 px-5 py-10 text-sm text-white/50">
              <LuLoaderCircle size={16} className="animate-spin" /> Loading…
            </div>
          ) : ordered.length === 0 ? (
            <p className="px-5 py-10 text-center text-sm text-white/40">
              No subtitles for this title yet.
            </p>
          ) : (
            ordered.map((sub) => {
              const { name, fmt } = parseSubtitleLabel(sub.label, sub.language)
              const isConfirming = confirmId === sub.id

              return (
                <div key={sub.id} className="border-b border-white/5 px-5 py-3 last:border-b-0">
                  <div className="flex items-center gap-3">
                    <LuCaptions size={18} className="shrink-0 text-white/30" />
                    <div className="min-w-0 flex-1">
                      <p className="truncate text-sm text-white">{name || sub.language}</p>
                      <p className="text-xs text-white/40">
                        {[sub.language, fmt || sub.format].filter(Boolean).join(' • ')}
                      </p>
                    </div>
                    {sub.is_own_upload && !isConfirming && (
                      <button
                        onClick={() => setConfirmId(sub.id)}
                        title="Delete subtitle"
                        aria-label={`Delete ${name || sub.language}`}
                        className="shrink-0 p-1.5 text-white/30 transition-colors hover:text-red-400"
                      >
                        <LuTrash2 size={16} />
                      </button>
                    )}
                  </div>

                  {isConfirming && (
                    <div className="mt-3">
                      <p className="text-xs text-white/50">
                        Delete this subtitle? This cannot be undone.
                      </p>
                      <div className="mt-2 flex gap-2">
                        <button
                          onClick={() => handleDelete(sub.id)}
                          disabled={deleteMutation.isPending}
                          className="rounded-lg bg-red-600 px-3 py-1.5 text-sm font-medium text-white transition-colors hover:bg-red-500 disabled:opacity-50"
                        >
                          {deleteMutation.isPending ? 'Deleting…' : 'Delete'}
                        </button>
                        <button
                          onClick={() => setConfirmId(null)}
                          disabled={deleteMutation.isPending}
                          className="rounded-lg bg-white/10 px-3 py-1.5 text-sm text-white/70 transition-colors hover:bg-white/15 disabled:opacity-50"
                        >
                          Cancel
                        </button>
                      </div>
                    </div>
                  )}
                </div>
              )
            })
          )}
        </div>
      </div>
    </div>,
    document.body,
  )
}
