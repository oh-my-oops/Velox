import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import { Channel, invoke } from '@tauri-apps/api/core'
import { getPlatform } from '@velox/shared/platform'
import { clearStreamKey, downloadExtension, streamUrl } from '@/lib/music/stream'
import { isTauri } from '@/platform'
import { useAuthStore } from '@/stores/auth'
import type { MusicTrack } from '@/types/music'

// Songs saved on this computer (desktop app only), to play without the
// server. A download belongs to the server and user it was made for: other
// accounts don't see it, and signing out keeps it for when its owner is back.
// The app saves the files (music_files.rs); the list of them lives here.

export type DownloadState = 'queued' | 'downloading' | 'done' | 'failed'

export interface MusicDownload {
  owner: string // "{user id}@{server}"
  track: MusicTrack
  state: DownloadState
  file: string // in the app's music folder; a new name for every attempt
  size: number // bytes, once done
}

interface DownloadsState {
  downloads: Record<string, MusicDownload> // by "{owner}#{track id}"
  offline: boolean // the app started without reaching the server
}

export const useMusicDownloads = create<DownloadsState>()(
  persist((): DownloadsState => ({ downloads: {}, offline: false }), {
    name: 'velox-music-downloads',
    storage: createJSONStorage(() => localStorage),
    partialize: (s) => ({ downloads: s.downloads }),
  }),
)

// How far each running download got (0–1), by id. Apart from the list, so
// it isn't saved twice a second.
export const useDownloadProgress = create<Record<string, number>>(() => ({}))

const PARALLEL = 2
const running = new Set<string>()
let ready = false // left-over files have been cleared
let filesUrl: string | null = null // where the app serves the files

const ownerOf = (userId: number) => `${userId}@${getPlatform().getApiBaseUrl()}`

// The signed-in user, as downloads name their owner; null when signed out.
function currentOwner(): string | null {
  const user = useAuthStore.getState().user
  return user ? ownerOf(user.id) : null
}

export const downloadId = (owner: string, trackId: number) => `${owner}#${trackId}`

function setDownloads(update: (downloads: Record<string, MusicDownload>) => void) {
  const downloads = { ...useMusicDownloads.getState().downloads }
  update(downloads)
  useMusicDownloads.setState({ downloads })
}

// The signed-in user's downloads, by track id.
export function useTrackDownloads(): Map<number, MusicDownload> {
  const downloads = useMusicDownloads((s) => s.downloads)
  const userId = useAuthStore((s) => s.user?.id)
  const owner = userId === undefined ? null : ownerOf(userId)
  const mine = new Map<number, MusicDownload>()
  for (const d of Object.values(downloads)) {
    if (d.owner === owner) mine.set(d.track.id, d)
  }
  return mine
}

// The signed-in user's download of a song.
export function useTrackDownload(trackId: number): MusicDownload | undefined {
  const userId = useAuthStore((s) => s.user?.id)
  const id = userId === undefined ? '' : downloadId(ownerOf(userId), trackId)
  return useMusicDownloads((s) => s.downloads[id])
}

// Saves songs on this computer. Songs saved or on their way already are left
// as they are; failed ones start again.
export function downloadTracks(tracks: MusicTrack[]) {
  const owner = currentOwner()
  if (!owner) return
  setDownloads((downloads) => {
    for (const track of tracks) {
      const id = downloadId(owner, track.id)
      if (downloads[id] && downloads[id].state !== 'failed') continue
      const file = `${track.id}-${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`
      downloads[id] = {
        owner,
        track,
        state: 'queued',
        file: `${file}.${downloadExtension(track)}`,
        size: 0,
      }
    }
  })
  pump()
}

// Deletes songs from this computer, stopping those still downloading.
export function removeDownloads(trackIds: number[]) {
  const owner = currentOwner()
  if (!owner) return
  const files: string[] = []
  setDownloads((downloads) => {
    for (const trackId of trackIds) {
      const id = downloadId(owner, trackId)
      const d = downloads[id]
      if (!d) continue
      if (running.has(id)) void invoke('music_download_cancel', { file: d.file })
      files.push(d.file)
      delete downloads[id]
    }
  })
  if (files.length > 0) void invoke('music_files_delete', { files })
}

// The downloaded copy of a song, as the player loads it; null when the song
// isn't saved on this computer.
export function localUrl(track: MusicTrack): string | null {
  const owner = currentOwner()
  const d = owner ? useMusicDownloads.getState().downloads[downloadId(owner, track.id)] : undefined
  return d?.state === 'done' && filesUrl ? filesUrl + d.file : null
}

// Whether the signed-in user has songs to play without the server.
export function hasDownloads(): boolean {
  const owner = currentOwner()
  return Object.values(useMusicDownloads.getState().downloads).some(
    (d) => d.owner === owner && d.state === 'done',
  )
}

// Whether the server answers.
export async function serverReachable(): Promise<boolean> {
  try {
    const res = await fetch(`${getPlatform().getApiBaseUrl()}/health`, {
      signal: AbortSignal.timeout(5000),
    })
    return res.ok
  } catch {
    return false
  }
}

// Starts queued downloads of the signed-in user, two at a time. Other
// users' wait, stopped, until their owner signs in again: they would be
// fetched with this user's key.
function pump() {
  const owner = currentOwner()
  if (!owner || !ready) return
  for (const [id, d] of Object.entries(useMusicDownloads.getState().downloads)) {
    if (running.size >= PARALLEL) return
    if (d.owner === owner && d.state === 'queued' && !running.has(id)) void run(id, d)
  }
}

interface Failure {
  kind: 'cancelled' | 'status' | 'failed'
  code?: number
}

type Progress = { bytes: number; total: number }

async function run(id: string, d: MusicDownload) {
  running.add(id)
  // Only the attempt this run is for: the song may be removed and queued
  // again (as a new file) meanwhile.
  const update = (change: Partial<MusicDownload>) =>
    setDownloads((downloads) => {
      if (downloads[id]?.file === d.file) downloads[id] = { ...downloads[id], ...change }
    })
  update({ state: 'downloading' })
  const progress = new Channel<Progress>()
  progress.onmessage = ({ bytes, total }) => {
    if (total > 0) useDownloadProgress.setState({ [id]: bytes / total })
  }
  try {
    update({ state: 'done', size: await save(d, progress) })
  } catch (e) {
    // Stopped: removed (then the update finds nothing), or its owner signed out.
    update({ state: (e as Failure).kind === 'cancelled' ? 'queued' : 'failed' })
  }
  running.delete(id)
  useDownloadProgress.setState((p) => {
    const rest = { ...p }
    delete rest[id]
    return rest
  }, true)
  pump()
}

async function save(
  d: MusicDownload,
  onProgress: Channel<Progress>,
  retried = false,
): Promise<number> {
  const url = await streamUrl(d.track)
  try {
    return await invoke<number>('music_download', { file: d.file, url, onProgress })
  } catch (e) {
    // The server forgets stream keys when it restarts.
    if (!retried && (e as Failure).kind === 'status' && (e as Failure).code === 401) {
      clearStreamKey()
      return save(d, onProgress, true)
    }
    throw e
  }
}

// Downloads left unfinished when the app closed start over; files without a
// finished download (or downloads without their file) are dropped. Nothing
// downloads until then.
async function resume() {
  setDownloads((downloads) => {
    for (const [id, d] of Object.entries(downloads)) {
      if (d.state === 'downloading') downloads[id] = { ...d, state: 'queued' }
    }
  })
  try {
    filesUrl = await invoke<string | null>('music_files_url')
    const files = new Set(await invoke<string[]>('music_files'))
    const keep = new Set<string>()
    setDownloads((downloads) => {
      for (const [id, d] of Object.entries(downloads)) {
        if (d.state === 'done' && !files.has(d.file)) delete downloads[id]
        else if (d.state === 'done') keep.add(d.file)
      }
    })
    const stale = [...files].filter((f) => !keep.has(f))
    if (stale.length > 0) await invoke('music_files_delete', { files: stale })
  } finally {
    ready = true
    pump()
  }
}

if (isTauri()) {
  void resume()
  // Signing in or out (or into another account) changes whose songs download.
  useAuthStore.subscribe((s, prev) => {
    if (s.user?.id === prev.user?.id) return
    const owner = currentOwner()
    for (const id of running) {
      const d = useMusicDownloads.getState().downloads[id]
      if (d && d.owner !== owner) void invoke('music_download_cancel', { file: d.file })
    }
    pump()
  })
}
