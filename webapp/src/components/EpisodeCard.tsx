import { useState } from 'react'
import { createPortal } from 'react-dom'
import { useQueryClient } from '@tanstack/react-query'
import { Link, useNavigate } from 'react-router'
import {
  useDismissProgress,
  useProgress,
  useUpdateProgress,
  useStreamUrl,
  useAutoDownloadSubtitle,
  useDownloadToNas,
  useRemoveDownloadFromNas,
  streamingKeys,
} from '@/hooks/stores/useMedia'
import { usePlayerStore } from '@/stores/player'
import {
  LuFilm,
  LuPlay,
  LuPencil,
  LuLink,
  LuCheck,
  LuCircle,
  LuRotateCcw,
  LuDownload,
  LuLoaderCircle,
  LuTrash,
  LuUpload,
  LuCaptions,
  LuSearch,
} from 'react-icons/lu'
import { useToast } from '@/components/Toast'
import { copyTextToClipboard } from '@/lib/clipboard'
import { ResponsiveImage } from '@/components/ResponsiveImage'
import { ActionMenu } from '@/components/ActionMenu'
import type { ActionMenuItem } from '@/components/ActionMenu'
import { SubtitleUploadModal } from '@/components/SubtitleUploadModal'
import { SubtitleSearchModal } from '@/components/SubtitleSearchModal'
import { SubtitleManagerModal } from '@/components/SubtitleManagerModal'
import type { Episode } from '@/types/api'
import { useTranslation } from '@/hooks/useTranslation'

interface EpisodeCardProps {
  episode: Episode
  isAdmin?: boolean
  onEdit?: (episode: Episode) => void
}

export function EpisodeCard({ episode, isAdmin, onEdit }: EpisodeCardProps) {
  const { t } = useTranslation('media')
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { data: progress } = useProgress(episode.media_id)
  const { mutate: updateProgress } = useUpdateProgress()
  const { mutate: dismissProgress } = useDismissProgress()
  const { success: showToastSuccess, error: showToastError } = useToast()
  const { mutate: getStreamUrl } = useStreamUrl(episode.media_id, {
    onSuccess: async (data) => {
      const copied = await copyTextToClipboard(data.direct_url)
      if (!copied) {
        showToastError(t('actions.copyStreamUrlFailed'))
        return
      }
      setCopied(true)
      setTimeout(() => setCopied(false), 2000)
      showToastSuccess(t('actions.copied'))
    },
    onError: () => showToastError(t('actions.copyStreamUrlFailed')),
  })
  const [copied, setCopied] = useState(false)
  const [showSubtitleUpload, setShowSubtitleUpload] = useState(false)
  const [showSubtitleSearch, setShowSubtitleSearch] = useState(false)
  const [showSubtitleManager, setShowSubtitleManager] = useState(false)
  const { mutate: autoDownloadSub, isPending: isDownloadingSub } = useAutoDownloadSubtitle(
    episode.media_id,
  )
  const { mutate: downloadToNas, isPending: isDownloadingToNas } = useDownloadToNas(
    episode.media_id,
  )
  const { mutate: removeDownloadFromNas, isPending: isRemovingDownload } = useRemoveDownloadFromNas(
    episode.media_id,
  )

  const hasCloudFile = episode.media_files?.some(
    (f) => f.file_path.includes('://') && !f.file_path.startsWith('http'),
  )
  const isDownloaded = episode.media_files?.some(
    (f) => !f.file_path.includes('://') && f.file_path.includes('library/downloads'),
  )

  const duration = episode.duration || 0
  const showProgressBar =
    !!progress && (progress.position > 0 || progress.completed) && duration > 0
  const progressPercent = progress?.completed
    ? 100
    : showProgressBar
      ? Math.min(100, (progress.position / duration) * 100)
      : 0

  const menuItems: ActionMenuItem[] = [
    {
      label: progress?.completed ? t('actions.markAsUnwatched') : t('actions.markAsWatched'),
      icon: progress?.completed ? <LuCircle size={16} /> : <LuCheck size={16} />,
      onClick: () => {
        if (progress?.completed) {
          dismissProgress(episode.media_id)
        } else {
          updateProgress({
            mediaId: episode.media_id,
            data: { position: duration > 0 ? duration : 0, completed: true },
          })
        }
      },
    },
    {
      label: t('actions.fromBeginning'),
      icon: <LuRotateCcw size={16} />,
      onClick: () => {
        usePlayerStore.getState().setLastPosition(episode.media_id, 0)
        updateProgress({ mediaId: episode.media_id, data: { position: 0, completed: false } })
        navigate(`/watch/${episode.media_id}`)
      },
    },
    {
      label: copied ? t('actions.copied') : t('actions.copyStreamUrl'),
      icon: <LuLink size={16} className={copied ? 'text-green-400' : ''} />,
      onClick: () => getStreamUrl(),
    },
    {
      label: t('subtitles.autoDownload', 'Auto-download subtitles'),
      icon: isDownloadingSub ? (
        <LuLoaderCircle size={16} className="animate-spin" />
      ) : (
        <LuDownload size={16} />
      ),
      onClick: () => {
        autoDownloadSub(undefined, {
          onSuccess: () => showToastSuccess('Subtitles downloaded successfully!'),
          onError: () => showToastError('Could not find subtitle matches.'),
        })
      },
      disabled: isDownloadingSub,
    },
    {
      label: t('subtitles.search', 'Search subtitles'),
      icon: <LuSearch size={16} />,
      onClick: () => setShowSubtitleSearch(true),
    },
    {
      label: t('subtitles.upload', 'Upload subtitle'),
      icon: <LuUpload size={16} />,
      onClick: () => setShowSubtitleUpload(true),
    },
    {
      label: t('subtitles.manage', 'Manage subtitles'),
      icon: <LuCaptions size={16} />,
      onClick: () => setShowSubtitleManager(true),
    },
    {
      label: t('actions.editMetadata'),
      icon: <LuPencil size={16} />,
      onClick: () => onEdit?.(episode),
      adminOnly: true,
      separator: true,
    },
  ]

  if (hasCloudFile) {
    if (isDownloaded) {
      menuItems.splice(menuItems.length - 1, 0, {
        label: isRemovingDownload
          ? t('actions.deleting', 'Đang xoá...')
          : t('actions.deleteLocalDownload', 'Xoá bản tải về Local'),
        icon: isRemovingDownload ? (
          <LuLoaderCircle size={16} className="animate-spin" />
        ) : (
          <LuTrash size={16} className="text-red-400" />
        ),
        adminOnly: true,
        onClick: () => {
          if (
            window.confirm(
              t(
                'actions.confirmDeleteDownload',
                'Bạn có chắc muốn xoá bản phim dưới Local này không?',
              ),
            )
          ) {
            removeDownloadFromNas(undefined, {
              onSuccess: () =>
                showToastSuccess(
                  t('actions.deleteDownloadSuccess', 'Đã xoá bản Local thành công!'),
                ),
              onError: (err) =>
                showToastError(
                  t('actions.deleteDownloadFailed', 'Xoá file thất bại.'),
                  err instanceof Error ? err.message : '',
                ),
            })
          }
        },
        disabled: isRemovingDownload,
      })
    } else {
      menuItems.splice(menuItems.length - 1, 0, {
        label: isDownloadingToNas
          ? t('actions.downloading', 'Đang tải...')
          : t('actions.downloadEpisodeToNas', 'Tải tập này về NAS'),
        icon: isDownloadingToNas ? (
          <LuLoaderCircle size={16} className="animate-spin" />
        ) : (
          <LuDownload size={16} />
        ),
        adminOnly: true,
        disabled: isDownloadingToNas,
        onClick: () => {
          downloadToNas(undefined, {
            onSuccess: () =>
              showToastSuccess(t('detail.downloadInitiated', 'Đã thêm vào hàng đợi tải xuống NAS')),
            onError: (err) =>
              showToastError(
                t('detail.downloadError', 'Tải xuống thất bại'),
                err instanceof Error ? err.message : 'Unknown error',
              ),
          })
        },
      })
    }
  }

  return (
    <div className="group flex items-start gap-3 rounded-lg bg-netflix-dark/80 p-3 backdrop-blur-sm transition-colors hover:bg-netflix-gray sm:items-center sm:gap-4 sm:p-4">
      {/* Thumbnail */}
      <div className="relative flex h-16 w-24 flex-shrink-0 items-center justify-center overflow-hidden rounded bg-netflix-black sm:h-20 sm:w-32">
        {episode.still ? (
          <ResponsiveImage
            data={episode.still}
            sizes="300px"
            alt={episode.title}
            className="h-full w-full"
          />
        ) : (
          <div className="flex h-full w-full items-center justify-center">
            <LuFilm size={32} className="text-gray-600" />
          </div>
        )}
        <Link
          to={`/watch/${episode.media_id}`}
          className="absolute inset-0 flex items-center justify-center bg-black/60 opacity-0 transition-opacity group-hover:opacity-100"
        >
          <div className="rounded-full bg-netflix-red p-2">
            <LuPlay size={20} className="text-white" />
          </div>
        </Link>
      </div>

      {/* Info */}
      <div className="min-w-0 flex-1">
        <div className="flex min-w-0 items-center gap-2 sm:gap-3">
          <span className="flex-shrink-0 text-base font-bold text-gray-500 sm:text-lg">
            {episode.episode_number}
          </span>
          <h3 className="truncate font-semibold text-white">{episode.title}</h3>
          {progress?.completed && <LuCheck size={16} className="flex-shrink-0 text-green-500" />}
        </div>
        {episode.overview && (
          <p className="mt-1 line-clamp-2 text-sm text-gray-400">{episode.overview}</p>
        )}
        {showProgressBar && (
          <div className="mt-2 max-w-sm">
            <div className="h-1 rounded-full bg-gray-700">
              <div
                className="h-1 rounded-full bg-netflix-red"
                style={{ width: `${progressPercent}%` }}
              />
            </div>
            <p className="mt-1 text-xs text-gray-500">
              {progress?.completed
                ? t('detail.watched', { defaultValue: 'Đã xem xong' })
                : t('detail.percentWatched', { percent: Math.round(progressPercent) })}
            </p>
          </div>
        )}
        {episode.duration && (
          <p className="mt-1 text-xs text-gray-500">{formatDuration(episode.duration)}</p>
        )}
      </div>

      {/* Actions */}
      <div className="flex flex-shrink-0 items-center gap-1 self-center sm:gap-2">
        <Link
          to={`/watch/${episode.media_id}`}
          className="flex h-9 w-9 items-center justify-center rounded-full bg-white/10 text-white hover:bg-netflix-red sm:hidden"
          aria-label={
            showProgressBar && !progress?.completed ? t('actions.resume') : t('actions.play')
          }
        >
          <LuPlay size={16} />
        </Link>
        <Link
          to={`/watch/${episode.media_id}`}
          className="hidden items-center gap-2 rounded-full bg-white/10 px-4 py-2 text-sm font-medium text-white opacity-0 transition-all hover:bg-netflix-red group-hover:opacity-100 sm:flex"
        >
          <LuPlay size={16} />
          {showProgressBar && !progress?.completed ? t('actions.resume') : t('actions.play')}
        </Link>
        <ActionMenu items={menuItems} isAdmin={isAdmin} size={18} />
      </div>

      {/* Portalled to body: the card sets backdrop-blur, which would otherwise
          become the containing block for these modals' fixed overlay. */}
      {showSubtitleUpload &&
        createPortal(
          <SubtitleUploadModal
            mediaId={episode.media_id}
            position="fixed"
            onClose={() => setShowSubtitleUpload(false)}
            onSubtitleUploaded={() => {
              setShowSubtitleUpload(false)
              // The upload hook deliberately invalidates nothing — it is also used
              // from the player, where a refetch would reload the video. Here there
              // is no player, so refresh this title's tracks; otherwise the manager
              // opens on a cached list without the file just uploaded.
              queryClient.refetchQueries({
                queryKey: streamingKeys.playbackInfo(episode.media_id),
              })
            }}
          />,
          document.body,
        )}

      {/* Already portals itself, so it needs no wrapper here. */}
      {showSubtitleManager && (
        <SubtitleManagerModal
          mediaId={episode.media_id}
          onClose={() => setShowSubtitleManager(false)}
        />
      )}

      {showSubtitleSearch &&
        createPortal(
          <SubtitleSearchModal
            mediaId={episode.media_id}
            position="fixed"
            onClose={() => setShowSubtitleSearch(false)}
            onSubtitleDownloaded={() => setShowSubtitleSearch(false)}
          />,
          document.body,
        )}
    </div>
  )
}

function formatDuration(seconds: number): string {
  const hours = Math.floor(seconds / 3600)
  const mins = Math.floor((seconds % 3600) / 60)
  if (hours > 0) {
    return `${hours}h ${mins}m`
  }
  return `${mins}m`
}
