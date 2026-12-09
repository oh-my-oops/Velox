import { useState } from 'react'
import { useQueryClient } from '@tanstack/react-query'
import { useParams, Link } from 'react-router'
import {
  useMediaWithFiles,
  useToggleFavorite,
  useProgress,
  useUpdateProgress,
  useDismissProgress,
  useRefreshMetadata,
  useAutoDownloadSubtitle,
  useSubtitles,
  useEditMediaMetadata,
  useUploadMediaImage,
  useMediaGenres,
  useMediaCredits,
  useStreamUrl,
  useDownloadToNas,
  useRemoveDownloadFromNas,
  useCloudProbe,
  streamingKeys,
} from '@/hooks/stores/useMedia'
import { useAuthStore } from '@/stores/auth'
import { usePlayerStore } from '@/stores/player'
import {
  LuChevronLeft,
  LuFilm,
  LuStar,
  LuPlay,
  LuHeart,
  LuRefreshCw,
  LuCheck,
  LuPencil,
  LuLock,
  LuLink,
  LuDownload,
  LuLoaderCircle,
  LuScanSearch,
  LuSearch,
  LuTrash,
  LuUpload,
  LuCaptions,
} from 'react-icons/lu'

import { ActionMenu } from '@/components/ActionMenu'
import { SubtitleUploadModal } from '@/components/SubtitleUploadModal'
import { SubtitleSearchModal } from '@/components/SubtitleSearchModal'
import { SubtitleManagerModal } from '@/components/SubtitleManagerModal'
import type { ActionMenuItem } from '@/components/ActionMenu'
import { useToast } from '@/components/Toast'
import { copyTextToClipboard } from '@/lib/clipboard'
import { ResponsiveImage } from '@/components/ResponsiveImage'
import { Select } from '@/components/ui/Select'
import { MetadataEditor } from '@/components/metadata/MetadataEditor'
import { useTrailers } from '@/hooks/useCinemaMode'
import { YouTubeBackground } from '@/components/YouTubeBackground'
import { useTranslation } from '@/hooks/useTranslation'
import { errorText } from '@/lib/errors'
import { confirmed } from '@/lib/desktop/confirm'

export default function MediaDetailPage() {
  const { id } = useParams<{ id: string }>()
  const mediaId = Number(id)
  const { t } = useTranslation('media')
  const queryClient = useQueryClient()

  const { data: media, isLoading } = useMediaWithFiles(mediaId)
  const { data: progress } = useProgress(mediaId)
  const { mutate: toggleFavorite } = useToggleFavorite()
  const { mutate: updateProgress } = useUpdateProgress()
  const { mutate: dismissProgress } = useDismissProgress()
  const { mutate: refreshMetadata, isPending: isRefreshing } = useRefreshMetadata(mediaId)
  const { mutate: cloudProbe, isPending: isProbing } = useCloudProbe(mediaId)
  const { mutate: downloadToNas, isPending: isDownloadingToNas } = useDownloadToNas(mediaId)
  const { mutate: removeDownloadFromNas, isPending: isRemovingDownload } =
    useRemoveDownloadFromNas(mediaId)
  const { mutate: autoDownloadSub, isPending: isDownloadingSub } = useAutoDownloadSubtitle(mediaId)
  const { mutate: editMetadata, isPending: isSaving } = useEditMediaMetadata(mediaId)
  const { mutate: uploadImage, isPending: isUploadingImage } = useUploadMediaImage(mediaId)
  const { data: mediaGenres = [] } = useMediaGenres(mediaId)
  const { data: mediaCredits = [] } = useMediaCredits(mediaId)
  const { success: showToastSuccess, error: showToastError } = useToast()
  const { mutate: getStreamUrl } = useStreamUrl(mediaId, {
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
  const { youtubeKey } = useTrailers(mediaId)

  const { user } = useAuthStore()
  const { subtitleLanguage, setSubtitleLanguage } = usePlayerStore()
  const { data: subtitles = [] } = useSubtitles(mediaId)
  const [showEditor, setShowEditor] = useState(false)
  const [showSubtitleUpload, setShowSubtitleUpload] = useState(false)
  const [showSubtitleSearch, setShowSubtitleSearch] = useState(false)
  const [showSubtitleManager, setShowSubtitleManager] = useState(false)

  if (isLoading) {
    return (
      <div className="flex h-screen items-center justify-center">
        <div className="h-8 w-8 animate-spin rounded-full border-2 border-netflix-red border-t-transparent" />
      </div>
    )
  }

  if (!media) {
    return (
      <div className="flex h-screen flex-col items-center justify-center">
        <h1 className="mb-4 text-4xl font-bold text-white">404</h1>
        <p className="mb-8 text-xl text-gray-400">Media not found</p>
        <Link to="/" className="text-netflix-blue hover:underline">
          Go back home
        </Link>
      </div>
    )
  }

  const primaryFile = media.files.find((f) => f.is_primary) || media.files[0]
  const hasCloudFile = media.files.some(
    (f) => f.file_path.includes('://') && !f.file_path.startsWith('http'),
  )
  const isDownloaded = media.files.some(
    (f) => !f.file_path.includes('://') && f.file_path.includes('library/downloads'),
  )
  const duration = primaryFile?.duration || media.media.duration || 0
  const progressPercent =
    progress && duration > 0 ? Math.min(100, (progress.position / duration) * 100) : 0
  const canResume = !!progress && progress.position > 0 && !progress.completed

  const handleToggleWatched = () => {
    if (progress?.completed) {
      dismissProgress(mediaId)
      return
    }

    updateProgress({
      mediaId,
      data: {
        position: duration > 0 ? duration : 0,
        completed: true,
      },
    })
  }

  return (
    <div className="min-h-screen bg-netflix-black">
      {/* Backdrop — YouTube trailer or static image */}
      {(youtubeKey || media.media.backdrop) && (
        <div className="fixed inset-0 h-screen">
          {youtubeKey ? (
            <YouTubeBackground videoId={youtubeKey} muted className="absolute inset-0" />
          ) : media.media.backdrop ? (
            <ResponsiveImage
              data={media.media.backdrop}
              sizes="100vw"
              alt={media.media.title}
              className="h-full w-full"
              loading="eager"
            />
          ) : null}
          <div className="absolute inset-0 bg-gradient-to-t from-netflix-black via-netflix-black/80 to-netflix-black/30" />
          <div className="absolute inset-0 bg-gradient-to-r from-netflix-black via-netflix-black/50 to-transparent" />
        </div>
      )}

      {/* Content */}
      <div className="relative z-10 min-h-screen">
        {/* Back button */}
        <Link
          to="/"
          className="fixed left-4 top-20 z-20 flex items-center gap-2 rounded-full bg-black/50 p-3 text-white backdrop-blur-sm transition-colors hover:bg-black/70"
        >
          <LuChevronLeft size={20} />
        </Link>

        <div className="container mx-auto px-4 py-24 lg:px-8">
          <div className="flex flex-col gap-8 lg:flex-row">
            {/* Poster */}
            <div className="mx-auto flex-shrink-0 lg:mx-0">
              {media.media.poster ? (
                <div className="w-64 lg:w-80 rounded-lg shadow-2xl overflow-hidden shrink-0">
                  <ResponsiveImage
                    data={media.media.poster}
                    sizes="(max-width: 768px) 342px, 500px"
                    alt={media.media.title}
                    loading="eager"
                  />
                </div>
              ) : (
                <div className="flex h-96 w-64 items-center justify-center rounded-lg bg-netflix-dark lg:w-80">
                  <LuFilm size={64} className="text-gray-600" />
                </div>
              )}
            </div>

            {/* Info */}
            <div className="flex-1">
              <h1 className="mb-2 text-3xl font-bold text-white lg:text-5xl">
                {media.media.title}
              </h1>

              {/* Year · Duration · Ends at · Ratings */}
              <div className="mb-4 flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-400">
                {media.media.release_date && (
                  <span>{new Date(media.media.release_date).getFullYear()}</span>
                )}
                {primaryFile && primaryFile.duration > 0 && (
                  <span>{formatDuration(primaryFile.duration)}</span>
                )}
                {duration > 0 && (
                  <span>Ends at {getEndTime(duration - (progress?.position || 0))}</span>
                )}
                {media.media.rating > 0 && (
                  <span className="flex items-center gap-1">
                    <LuStar size={14} className="text-yellow-500" />
                    {media.media.rating.toFixed(1)}
                  </span>
                )}
                {media.media.imdb_rating > 0 && (
                  <span className="rounded bg-yellow-500/20 px-1.5 py-0.5 text-xs font-medium text-yellow-400">
                    IMDb {media.media.imdb_rating.toFixed(1)}
                  </span>
                )}
                {media.media.rt_score > 0 && (
                  <span className="rounded bg-red-500/20 px-1.5 py-0.5 text-xs font-medium text-red-400">
                    RT {media.media.rt_score}%
                  </span>
                )}
                {media.media.metacritic_score > 0 && (
                  <span className="rounded bg-blue-500/20 px-1.5 py-0.5 text-xs font-medium text-blue-400">
                    MC {media.media.metacritic_score}
                  </span>
                )}
              </div>

              {/* Media info line */}
              {primaryFile &&
                (primaryFile.video_codec ||
                  primaryFile.audio_codec ||
                  primaryFile.file_size > 0) && (
                  <div className="mb-5 flex flex-wrap items-center gap-x-5 gap-y-1 text-sm">
                    {primaryFile.video_codec && (
                      <span>
                        <span className="text-gray-500">Video</span>{' '}
                        <span className="text-gray-300">
                          {primaryFile.height > 0 ? `${primaryFile.height}p ` : ''}
                          {primaryFile.video_codec.toUpperCase()}
                        </span>
                      </span>
                    )}
                    {primaryFile.audio_codec && (
                      <span>
                        <span className="text-gray-500">Audio</span>{' '}
                        <span className="text-gray-300">
                          {primaryFile.audio_codec.toUpperCase()}
                        </span>
                      </span>
                    )}
                    {primaryFile.container && (
                      <span>
                        <span className="text-gray-500">Container</span>{' '}
                        <span className="text-gray-300">{primaryFile.container.toUpperCase()}</span>
                      </span>
                    )}
                    {primaryFile.file_size > 0 && (
                      <span>
                        <span className="text-gray-500">Size</span>{' '}
                        <span className="text-gray-300">
                          {formatFileSize(primaryFile.file_size)}
                        </span>
                      </span>
                    )}
                  </div>
                )}

              {media.media.overview && (
                <p className="mb-6 max-w-2xl text-base leading-relaxed text-gray-300">
                  {media.media.overview}
                </p>
              )}

              {/* Actions */}
              <div className="mb-6 flex flex-wrap items-center gap-3">
                {/* Primary action */}
                {canResume ? (
                  <>
                    <Link
                      to={`/watch/${mediaId}`}
                      className="flex items-center gap-2 rounded bg-netflix-red px-6 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-red-700"
                    >
                      <LuPlay size={18} className="fill-current" />
                      {t('actions.resume')}
                    </Link>
                    <Link
                      to={`/watch/${mediaId}?t=0`}
                      className="flex items-center gap-2 rounded bg-white/10 px-5 py-2.5 text-sm font-medium text-white transition-colors hover:bg-white/20"
                    >
                      <LuPlay size={16} />
                      {t('actions.fromBeginning')}
                    </Link>
                  </>
                ) : (
                  <Link
                    to={`/watch/${mediaId}`}
                    className="flex items-center gap-2 rounded bg-netflix-red px-6 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-red-700"
                  >
                    <LuPlay size={18} className="fill-current" />
                    {t('actions.play')}
                  </Link>
                )}

                {/* Icon actions */}
                <button
                  onClick={handleToggleWatched}
                  className={`p-2 transition-colors ${
                    progress?.completed ? 'text-green-500' : 'text-gray-400 hover:text-white'
                  }`}
                  title={progress?.completed ? 'Mark as unwatched' : 'Mark as watched'}
                >
                  <LuCheck size={22} />
                </button>

                <button
                  onClick={() => toggleFavorite(mediaId)}
                  className={`p-2 transition-colors ${
                    progress?.is_favorite ? 'text-pink-500' : 'text-gray-400 hover:text-white'
                  }`}
                  title={progress?.is_favorite ? 'Unfavorite' : 'Favorite'}
                >
                  <LuHeart size={22} className={progress?.is_favorite ? 'fill-current' : ''} />
                </button>

                {media.media.metadata_locked && (
                  <span
                    className="flex items-center gap-1 rounded-full bg-amber-600/20 px-2 py-1 text-xs text-amber-400"
                    title="Metadata locked — rescan won't override"
                  >
                    <LuLock size={12} /> Locked
                  </span>
                )}

                <ActionMenu
                  isAdmin={user?.is_admin}
                  items={
                    [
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
                        label: 'Edit metadata',
                        icon: <LuPencil size={16} />,
                        onClick: () => setShowEditor(true),
                        adminOnly: true,
                        separator: true,
                      },
                      {
                        label: 'Refresh metadata',
                        icon: (
                          <LuRefreshCw size={16} className={isRefreshing ? 'animate-spin' : ''} />
                        ),
                        onClick: () => refreshMetadata(),
                        disabled: isRefreshing,
                        adminOnly: true,
                      },
                      ...(!isDownloaded && hasCloudFile
                        ? [
                            {
                              label: isDownloadingToNas
                                ? t('actions.downloading', 'Đang tải...')
                                : t('actions.downloadEpisodeToNas', 'Tải phim này về NAS'),
                              icon: isDownloadingToNas ? (
                                <LuLoaderCircle size={16} className="animate-spin" />
                              ) : (
                                <LuDownload size={16} />
                              ),
                              onClick: () => {
                                downloadToNas(undefined, {
                                  onSuccess: () =>
                                    showToastSuccess(
                                      t(
                                        'detail.downloadInitiated',
                                        'Đã thêm vào hàng đợi tải xuống NAS',
                                      ),
                                    ),
                                  onError: (error) =>
                                    showToastError(
                                      t('detail.downloadError', 'Tải xuống thất bại'),
                                      errorText(error, ''),
                                    ),
                                })
                              },
                              disabled: isDownloadingToNas,
                              adminOnly: true,
                            },
                          ]
                        : []),
                      ...(isDownloaded
                        ? [
                            {
                              label: isRemovingDownload
                                ? t('actions.deleting', 'Đang xoá...')
                                : t('actions.deleteLocalDownload', 'Xoá bản tải về Local'),
                              icon: isRemovingDownload ? (
                                <LuLoaderCircle size={16} className="animate-spin" />
                              ) : (
                                <LuTrash size={16} className="text-red-400" />
                              ),
                              onClick: async () => {
                                if (
                                  await confirmed(
                                    t(
                                      'actions.confirmDeleteDownload',
                                      'Bạn có chắc muốn xoá bản phim dưới Local này không?',
                                    ),
                                  )
                                ) {
                                  removeDownloadFromNas(undefined, {
                                    onSuccess: () =>
                                      showToastSuccess(
                                        t(
                                          'actions.deleteDownloadSuccess',
                                          'Đã xoá bản Local thành công!',
                                        ),
                                      ),
                                    onError: (err) =>
                                      showToastError(
                                        t('actions.deleteDownloadFailed', 'Xoá file thất bại.'),
                                        errorText(err, ''),
                                      ),
                                  })
                                }
                              },
                              disabled: isRemovingDownload,
                              adminOnly: true,
                            },
                          ]
                        : []),
                      ...(hasCloudFile
                        ? [
                            {
                              label: 'Extract cloud subtitles',
                              icon: isProbing ? (
                                <LuLoaderCircle size={16} className="animate-spin" />
                              ) : (
                                <LuScanSearch size={16} />
                              ),
                              onClick: () => {
                                cloudProbe(undefined, {
                                  onSuccess: () =>
                                    showToastSuccess('Cloud probe complete — subtitles extracted!'),
                                  onError: () => showToastError('Failed to probe cloud file.'),
                                })
                              },
                              disabled: isProbing,
                              adminOnly: true,
                            },
                          ]
                        : []),
                    ] satisfies ActionMenuItem[]
                  }
                />

                {/* Subtitle selector */}
                {subtitles.length > 0 && (
                  <div className="flex items-center gap-3">
                    <span className="text-sm text-gray-400">Subtitles</span>
                    <Select
                      value={subtitleLanguage ?? ''}
                      onChange={(e) => setSubtitleLanguage(e.target.value || null, null)}
                      className="rounded-full bg-[#2a2a2a] pl-4 pr-10 py-2 border-transparent hover:bg-[#333]"
                    >
                      <option value="">Off</option>
                      {subtitles
                        .filter((s) => !s.is_image)
                        .map((s) => (
                          <option key={s.id} value={s.language} className="bg-[#2a2a2a] text-white">
                            {s.label || `${s.language} (${s.format.toUpperCase()})`}
                          </option>
                        ))}
                    </Select>
                  </div>
                )}
              </div>

              {/* Progress bar */}
              {progress != null && progress.position > 0 && (
                <div className="mb-8 max-w-md">
                  <div className="flex items-center gap-3">
                    <div className="h-1 flex-1 rounded-full bg-gray-700">
                      <div
                        className="h-1 rounded-full bg-green-500"
                        style={{ width: `${progressPercent}%` }}
                      />
                    </div>
                    {progress.completed ? (
                      <span className="shrink-0 text-sm text-gray-400">Watched</span>
                    ) : duration > 0 ? (
                      <span className="shrink-0 text-sm text-gray-400">
                        {`${formatDuration(Math.max(0, duration - progress.position))} remaining`}
                      </span>
                    ) : (
                      <span className="shrink-0 text-sm text-gray-400">
                        {`${formatDuration(progress.position)} watched`}
                      </span>
                    )}
                  </div>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>

      {/* Subtitle upload */}
      {showSubtitleUpload && (
        <SubtitleUploadModal
          mediaId={mediaId}
          position="fixed"
          onClose={() => setShowSubtitleUpload(false)}
          onSubtitleUploaded={() => {
            setShowSubtitleUpload(false)
            // The upload hook deliberately invalidates nothing — it is also used
            // from the player, where a refetch would reload the video. Here there
            // is no player, so refresh this title's tracks; otherwise the manager
            // opens on a cached list without the file just uploaded.
            queryClient.refetchQueries({ queryKey: streamingKeys.playbackInfo(mediaId) })
          }}
        />
      )}

      {showSubtitleManager && (
        <SubtitleManagerModal mediaId={mediaId} onClose={() => setShowSubtitleManager(false)} />
      )}

      {/* Subtitle search */}
      {showSubtitleSearch && (
        <SubtitleSearchModal
          mediaId={mediaId}
          position="fixed"
          onClose={() => setShowSubtitleSearch(false)}
          onSubtitleDownloaded={() => setShowSubtitleSearch(false)}
        />
      )}

      {/* Metadata Editor Panel */}
      {showEditor && media && (
        <MetadataEditor
          type="media"
          media={media.media}
          genres={mediaGenres.map((g) => g.name)}
          credits={mediaCredits}
          onSave={(req) => {
            editMetadata(req, {
              onSuccess: () => setShowEditor(false),
            })
          }}
          onUploadImage={(imageType, file) => {
            uploadImage({ imageType, file })
          }}
          isSaving={isSaving}
          isUploadingImage={isUploadingImage}
          onClose={() => setShowEditor(false)}
        />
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

function getEndTime(remainingSeconds: number): string {
  const end = new Date(Date.now() + remainingSeconds * 1000)
  return end.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
}

function formatFileSize(bytes: number): string {
  const gb = bytes / (1024 * 1024 * 1024)
  if (gb >= 1) {
    return `${gb.toFixed(2)} GB`
  }
  const mb = bytes / (1024 * 1024)
  return `${mb.toFixed(2)} MB`
}
