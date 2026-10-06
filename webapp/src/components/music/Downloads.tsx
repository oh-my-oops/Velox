import { LuCircleAlert, LuCircleArrowDown } from 'react-icons/lu'
import { playerButton } from './ui'
import { useTranslation } from '@/hooks/useTranslation'
import { confirmed } from '@/lib/desktop/confirm'
import {
  downloadId,
  downloadTracks,
  removeDownloads,
  useDownloadProgress,
  useTrackDownloads,
  type MusicDownload,
} from '@/stores/musicDownloads'
import type { MusicTrack } from '@/types/music'

// A ring filled to value (0–1).
function ProgressRing({ value, size }: { value: number; size: number }) {
  const length = 2 * Math.PI * 9
  return (
    <svg viewBox="0 0 24 24" width={size} height={size} className="shrink-0 -rotate-90" aria-hidden>
      <circle
        cx="12"
        cy="12"
        r="9"
        fill="none"
        stroke="currentColor"
        strokeOpacity={0.25}
        strokeWidth="2.5"
      />
      <circle
        cx="12"
        cy="12"
        r="9"
        fill="none"
        stroke="currentColor"
        strokeWidth="2.5"
        strokeDasharray={length}
        strokeDashoffset={length * (1 - value)}
        strokeLinecap="round"
      />
    </svg>
  )
}

// DownloadMark tells where a song's download stands, next to its duration
// (desktop app).
export function DownloadMark({ download }: { download: MusicDownload }) {
  const { t } = useTranslation('music')
  const progress = useDownloadProgress((p) => p[downloadId(download.owner, download.track.id)] ?? 0)
  if (download.state === 'done') {
    return <LuCircleArrowDown size={16} title={t('downloads.done')} className="shrink-0" />
  }
  if (download.state === 'failed') {
    return (
      <LuCircleAlert
        size={16}
        title={t('downloads.failed')}
        className="shrink-0 text-crimson-500"
      />
    )
  }
  return (
    <span title={t('downloads.downloading')}>
      <ProgressRing value={progress} size={16} />
    </span>
  )
}

// DownloadButton saves the songs of an album or playlist on this computer,
// shows how far that got, and (once confirmed) removes them (desktop app).
export function DownloadButton({ tracks, name }: { tracks: MusicTrack[]; name: string }) {
  const { t } = useTranslation('music')
  const downloads = useTrackDownloads()
  const states = tracks.map((tr) => downloads.get(tr.id)?.state)
  const done = states.filter((s) => s === 'done').length
  const status =
    tracks.length > 0 && done === tracks.length
      ? 'done'
      : states.some((s) => s === 'queued' || s === 'downloading')
        ? 'downloading'
        : 'none'
  const label =
    status === 'done'
      ? t('downloads.done')
      : status === 'downloading'
        ? t('downloads.progress', { count: tracks.length - done })
        : t('actions.download')

  const click = async () => {
    if (status === 'none') downloadTracks(tracks)
    else if (await confirmed(t('downloads.removeConfirm', { name }))) {
      removeDownloads(tracks.map((tr) => tr.id))
    }
  }

  return (
    <button
      onClick={click}
      disabled={tracks.length === 0}
      aria-label={label}
      title={label}
      className={playerButton(status === 'done', 'h-9 w-9')}
    >
      {status === 'downloading' ? (
        <span className="text-crimson-500">
          <ProgressRing value={done / tracks.length} size={26} />
        </span>
      ) : (
        <LuCircleArrowDown size={28} />
      )}
    </button>
  )
}
