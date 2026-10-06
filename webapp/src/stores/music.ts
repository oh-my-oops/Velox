import { create } from 'zustand'
import { persist, createJSONStorage } from 'zustand/middleware'
import { resolveImageUrl } from '@velox/shared/lib/image'
import * as audio from '@/lib/music/audio'
import * as history from '@/lib/music/history'
import { linear, replayGain, type AppliedGain } from '@/lib/music/replaygain'
import { clearStreamKey, needsTranscode, streamUrl } from '@/lib/music/stream'
import { audioEffects, useAudioSettings } from '@/stores/audioSettings'
import { useAuthStore } from '@/stores/auth'
import { localUrl } from '@/stores/musicDownloads'
import type { MusicTrack } from '@/types/music'

export type RepeatMode = 'off' | 'all' | 'one'
export type NowPlayingView = 'lyrics' | 'queue' | 'audio'
// The panel beside the music pages: what is playing, or the queue.
export type SidePanel = 'now' | 'queue'

// QueueEntry wraps a track with an id of its own: the same track can sit in
// the queue twice.
export interface QueueEntry {
  qid: number
  track: MusicTrack
}

interface MusicState {
  queue: QueueEntry[]
  index: number // current entry, -1 when the queue is empty
  unshuffled: QueueEntry[] | null // queue order before shuffling; null when not shuffled
  repeat: RepeatMode
  volume: number
  muted: boolean
  isPlaying: boolean
  buffering: boolean
  failed: boolean // the current track couldn't be played
  converted: boolean // the current track streams as the server's FLAC copy
  downloaded: boolean // the current track plays from its copy on this computer
  gain: AppliedGain | null // ReplayGain of the current track
  stopAfterTrack: boolean // sleep timer: pause when the current track ends
  nowPlaying: NowPlayingView | null // full-screen player, null when closed
  side: SidePanel | null // closed: null

  playTracks: (tracks: MusicTrack[], start?: number, opts?: { shuffle?: boolean }) => void
  playNext: (tracks: MusicTrack[]) => void
  addToQueue: (tracks: MusicTrack[]) => void
  jumpTo: (index: number) => void
  removeAt: (index: number) => void
  togglePlay: () => void
  next: () => void
  prev: () => void
  seek: (time: number) => void
  toggleShuffle: () => void
  cycleRepeat: () => void
  setVolume: (volume: number) => void
  toggleMute: () => void
  setNowPlaying: (view: NowPlayingView | null) => void
  setSide: (side: SidePanel | null) => void
  setStopAfterTrack: (on: boolean) => void
  reset: () => void
}

// Playback position changes several times a second; it lives apart from the
// persisted store so the queue isn't saved on every tick.
export const useMusicProgress = create<{ time: number; duration: number }>(() => ({
  time: 0,
  duration: 0,
}))

let nextQid = Date.now()
const toEntries = (tracks: MusicTrack[]) => tracks.map((track) => ({ qid: nextQid++, track }))

function shuffled<T>(items: T[]): T[] {
  const out = [...items]
  for (let i = out.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1))
    ;[out[i], out[j]] = [out[j], out[i]]
  }
  return out
}

export const useMusicStore = create<MusicState>()(
  persist(
    (set, get) => ({
      queue: [],
      index: -1,
      unshuffled: null,
      repeat: 'off',
      volume: 1,
      muted: false,
      isPlaying: false,
      buffering: false,
      failed: false,
      converted: false,
      downloaded: false,
      gain: null,
      stopAfterTrack: false,
      nowPlaying: null,
      // Below 1280px the page would be left too narrow beside it.
      side: window.matchMedia('(min-width: 1280px)').matches ? 'now' : null,

      playTracks: (tracks, start = 0, opts = {}) => {
        if (tracks.length === 0) return
        const entries = toEntries(tracks)
        if (opts.shuffle ?? get().unshuffled !== null) {
          const first = entries[start]
          set({
            queue: [first, ...shuffled(entries.filter((e) => e !== first))],
            index: 0,
            unshuffled: entries,
          })
        } else {
          set({ queue: entries, index: start, unshuffled: null })
        }
        loadCurrent()
      },

      playNext: (tracks) => {
        const { queue, index, unshuffled } = get()
        if (index < 0) return get().playTracks(tracks)
        const entries = toEntries(tracks)
        const current = queue[index]
        const insertAfter = (list: QueueEntry[]) => {
          const at = list.indexOf(current) + 1
          return [...list.slice(0, at), ...entries, ...list.slice(at)]
        }
        set({ queue: insertAfter(queue), unshuffled: unshuffled && insertAfter(unshuffled) })
        preloadNext()
      },

      addToQueue: (tracks) => {
        const { queue, index, unshuffled } = get()
        if (index < 0) return get().playTracks(tracks)
        const entries = toEntries(tracks)
        set({
          queue: [...queue, ...entries],
          unshuffled: unshuffled && [...unshuffled, ...entries],
        })
        preloadNext()
      },

      jumpTo: (index) => {
        set({ index })
        loadCurrent()
      },

      removeAt: (i) => {
        const { queue, index, unshuffled } = get()
        const removed = queue[i]
        if (!removed) return
        const rest = queue.filter((e) => e !== removed)
        const left = unshuffled && unshuffled.filter((e) => e.qid !== removed.qid)
        if (i !== index) {
          set({ queue: rest, index: i < index ? index - 1 : index, unshuffled: left })
          preloadNext()
          return
        }
        // Removing the current track moves on to the one that followed it.
        const wasPlaying = get().isPlaying
        set({ queue: rest, index: Math.min(index, rest.length - 1), unshuffled: left })
        loadCurrent(wasPlaying)
      },

      togglePlay: () => {
        const { queue, index, isPlaying } = get()
        if (index < 0) return
        if (loadedQid !== queue[index].qid || get().failed) loadCurrent()
        else if (isPlaying) audio.pause()
        else audio.play()
      },

      next: () => {
        const { queue, index, repeat } = get()
        if (index + 1 < queue.length) set({ index: index + 1 })
        else if (repeat !== 'off' && queue.length > 0) set({ index: 0 })
        else return
        loadCurrent()
      },

      prev: () => {
        const { queue, index, repeat } = get()
        // Like most players: past the first seconds, "previous" restarts the track.
        if (audio.currentTime() > 3 || (index === 0 && repeat === 'off')) {
          get().seek(0)
          return
        }
        set({ index: index > 0 ? index - 1 : queue.length - 1 })
        loadCurrent()
      },

      seek: (time) => {
        audio.seek(time)
        useMusicProgress.setState({ time })
      },

      toggleShuffle: () => {
        const { queue, index, unshuffled } = get()
        const current = queue[index]
        if (unshuffled) {
          const restored = unshuffled.findIndex((e) => e.qid === current?.qid)
          set({ queue: unshuffled, index: restored, unshuffled: null })
        } else if (current) {
          set({
            queue: [current, ...shuffled(queue.filter((e) => e !== current))],
            index: 0,
            unshuffled: queue,
          })
        }
        preloadNext()
      },

      cycleRepeat: () => {
        const order: RepeatMode[] = ['off', 'all', 'one']
        set({ repeat: order[(order.indexOf(get().repeat) + 1) % order.length] })
        preloadNext()
      },

      setVolume: (volume) => {
        set({ volume, muted: false })
        audio.setVolume(volume, false)
      },

      toggleMute: () => {
        const muted = !get().muted
        set({ muted })
        audio.setVolume(get().volume, muted)
      },

      setNowPlaying: (nowPlaying) => set({ nowPlaying }),

      setSide: (side) => set({ side }),

      setStopAfterTrack: (stopAfterTrack) => set({ stopAfterTrack }),

      reset: () => {
        loadSeq++
        loadedQid = null
        audio.stop()
        clearStreamKey()
        set({
          queue: [],
          index: -1,
          unshuffled: null,
          isPlaying: false,
          nowPlaying: null,
          stopAfterTrack: false,
        })
        useMusicProgress.setState({ time: 0, duration: 0 })
        if ('mediaSession' in navigator) navigator.mediaSession.metadata = null
      },
    }),
    {
      name: 'velox-music',
      storage: createJSONStorage(() => ({
        getItem: (key) => localStorage.getItem(key),
        setItem: (key, value) => {
          try {
            localStorage.setItem(key, value)
          } catch {
            // Over quota with a huge queue: keep playing, just don't save it.
          }
        },
        removeItem: (key) => localStorage.removeItem(key),
      })),
      partialize: (s) => ({
        queue: s.queue,
        index: s.index,
        unshuffled: s.unshuffled,
        repeat: s.repeat,
        volume: s.volume,
        muted: s.muted,
        side: s.side,
      }),
    },
  ),
)

let loadSeq = 0 // invalidates loads still waiting for a stream URL
let loadedQid: number | null = null // queue entry the engine holds
let flacRetry = false // the current track already fell back to a FLAC copy

// loadCurrent sends the current queue entry to the audio engine. With
// crossfade (seconds), the track playing fades out as it fades in.
async function loadCurrent(autoplay = true, startAt = 0, forceFlac = false, crossfade = 0) {
  const { queue, index } = useMusicStore.getState()
  const entry = queue[index]
  const seq = ++loadSeq
  if (!entry) {
    loadedQid = null
    audio.stop()
    return
  }
  flacRetry = forceFlac
  useMusicStore.setState({ failed: false })
  // A song saved on this computer plays from there; its FLAC retry streams.
  const local = forceFlac ? null : localUrl(entry.track)
  let url: string
  try {
    url = local ?? (await streamUrl(entry.track, forceFlac))
  } catch {
    useMusicStore.setState({ failed: true, isPlaying: false })
    return
  }
  if (seq !== loadSeq) return
  if (loadedQid !== entry.qid) history.startListening(entry.track)
  loadedQid = entry.qid
  const gain = gainAt(index)
  useMusicStore.setState({
    converted: !local && (forceFlac || needsTranscode(entry.track)),
    downloaded: local !== null,
    gain,
  })
  const { volume, muted } = useMusicStore.getState()
  audio.setVolume(volume, muted)
  audio.load(url, startAt, autoplay, linear(gain), crossfade)
  updateMediaSession(entry.track)
  preloadNext()
}

// gainAt is the ReplayGain of the queue entry at index.
function gainAt(index: number): AppliedGain | null {
  const { queue } = useMusicStore.getState()
  return replayGain(queue[index].track, [queue[index - 1]?.track, queue[index + 1]?.track])
}

// upcomingIndex is the queue entry that plays when the current one ends,
// or -1 when none does.
function upcomingIndex(): number {
  const { queue, index, repeat } = useMusicStore.getState()
  if (repeat === 'one' || index < 0) return -1
  if (index + 1 < queue.length) return index + 1
  return repeat === 'all' ? 0 : -1
}

// preloadNext buffers the track that plays after the current one ends.
async function preloadNext() {
  const { queue } = useMusicStore.getState()
  const upcoming = upcomingIndex()
  const seq = loadSeq
  const track = queue[upcoming]?.track
  const url = track ? (localUrl(track) ?? (await streamUrl(track).catch(() => null))) : null
  if (seq === loadSeq) audio.preload(url, upcoming >= 0 ? linear(gainAt(upcoming)) : 1)
}

// crossfadeNearEnd moves on to the next track early, fading into it, when
// the track playing is about to end by itself. Tracks of one album follow
// one another as they are: a live or classical album runs on without a gap.
function crossfadeNearEnd(time: number, duration: number) {
  const seconds = useAudioSettings.getState().crossfade
  const { queue, index, isPlaying, stopAfterTrack } = useMusicStore.getState()
  // Not while the engine still waits for the current entry (just skipped to).
  if (!seconds || !isPlaying || stopAfterTrack || loadedQid !== queue[index]?.qid) return
  const upcoming = upcomingIndex()
  const next = queue[upcoming]?.track
  if (!next || next.album_id === queue[index].track.album_id) return
  // A short track fades for half its length at most.
  const length = Math.min(seconds, duration / 2, next.duration / 2)
  if (length <= 0 || duration - time > length) return
  useMusicStore.setState({ index: upcoming })
  loadCurrent(true, 0, false, duration - time)
}

// Changed sound settings apply to the playing track right away.
audio.setEffects(audioEffects(useAudioSettings.getState()))
useAudioSettings.subscribe((s, prev) => {
  audio.setEffects(audioEffects(s))
  if (
    s.replayGain === prev.replayGain &&
    s.preamp === prev.preamp &&
    s.preventClipping === prev.preventClipping
  ) {
    return
  }
  const { index } = useMusicStore.getState()
  if (index < 0 || loadedQid === null) return
  const gain = gainAt(index)
  useMusicStore.setState({ gain })
  audio.setGain(linear(gain))
  preloadNext()
})

audio.setAudioEvents({
  onTime: (time, duration) => {
    useMusicProgress.setState({ time, duration })
    if (useMusicStore.getState().isPlaying) history.heard(time)
    crossfadeNearEnd(time, duration)
    if ('mediaSession' in navigator && duration > 0 && time <= duration) {
      navigator.mediaSession.setPositionState({ duration, position: time, playbackRate: 1 })
    }
  },
  onPlayState: (isPlaying) => {
    useMusicStore.setState({ isPlaying })
    if ('mediaSession' in navigator) {
      navigator.mediaSession.playbackState = isPlaying ? 'playing' : 'paused'
    }
  },
  onBuffering: (buffering) => useMusicStore.setState({ buffering }),
  onEnded: () => {
    const { queue, index, repeat, stopAfterTrack } = useMusicStore.getState()
    // The queue already moved on (a skip or a crossfade) and its track loads.
    if (loadedQid !== queue[index]?.qid) return
    if (stopAfterTrack) {
      // Sleep timer: stop here, ready to go on with what comes next.
      useMusicStore.setState({ stopAfterTrack: false })
      if (repeat !== 'one' && (index + 1 < queue.length || repeat === 'all')) {
        useMusicStore.setState({ index: (index + 1) % queue.length })
        loadCurrent(false)
      } else {
        audio.seek(0)
      }
      return
    }
    if (repeat === 'one') {
      history.startListening(queue[index].track)
      audio.seek(0)
      audio.play()
    } else if (index + 1 < queue.length || repeat === 'all') {
      useMusicStore.setState({ index: (index + 1) % queue.length })
      loadCurrent()
    } else {
      // End of the queue: stay on the last track, rewound.
      audio.seek(0)
    }
  },
  onError: () => {
    // The browser may claim a format it can't decode, or the stream key may
    // have expired: retry once with a new key and a FLAC copy.
    if (!flacRetry) {
      clearStreamKey()
      loadCurrent(true, audio.currentTime(), true)
      return
    }
    useMusicStore.setState({ failed: true, isPlaying: false })
  },
})

// The video player clears the Media Session when it closes, so the handlers
// are set again with every track.
function updateMediaSession(track: MusicTrack) {
  if (!('mediaSession' in navigator)) return
  const cover = resolveImageUrl(track.cover?.url)
  navigator.mediaSession.metadata = new MediaMetadata({
    title: track.title,
    artist: track.artist_name,
    album: track.album_title,
    artwork: cover ? [{ src: cover, sizes: '500x500' }] : [],
  })
  const s = useMusicStore.getState()
  navigator.mediaSession.setActionHandler('play', () => audio.play())
  navigator.mediaSession.setActionHandler('pause', () => audio.pause())
  navigator.mediaSession.setActionHandler('previoustrack', () => s.prev())
  navigator.mediaSession.setActionHandler('nexttrack', () => s.next())
  navigator.mediaSession.setActionHandler('seekto', (d) => s.seek(d.seekTime ?? 0))
  navigator.mediaSession.setActionHandler('seekbackward', null)
  navigator.mediaSession.setActionHandler('seekforward', null)
}

// A signed-out session leaves nothing behind for the next user.
useAuthStore.subscribe((state, prev) => {
  if (prev.isAuthenticated && !state.isAuthenticated) useMusicStore.getState().reset()
})
