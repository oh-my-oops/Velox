/**
 * Music playback engine: two <audio> elements living outside React. One plays,
 * the other preloads the next track, so moving on when a track ends doesn't
 * wait for the network (near-gapless).
 */

import { isTauri } from '@/platform'

export interface AudioEvents {
  onTime: (time: number, duration: number) => void
  onPlayState: (playing: boolean) => void
  onBuffering: (buffering: boolean) => void
  onEnded: () => void
  onError: () => void
}

let events: AudioEvents | null = null
let players: HTMLAudioElement[] = []
let active = 0
// The URL each element holds; the src property can't be compared reliably.
const loaded: (string | null)[] = [null, null]
// WebKitGTK (the Linux desktop app) starts an element that buffered without
// playing only after as long as it sat buffered, so it gets no preloading.
const canPreload = !(isTauri() && navigator.platform.startsWith('Linux'))

function init() {
  if (players.length) return
  players = [new Audio(), new Audio()]
  players.forEach((el, i) => {
    el.preload = 'auto'
    const time = () =>
      events?.onTime(el.currentTime, Number.isFinite(el.duration) ? el.duration : 0)
    const on = (type: string, fn: () => void) =>
      el.addEventListener(type, () => {
        if (i === active) fn()
      })
    on('timeupdate', time)
    on('durationchange', time)
    on('play', () => events?.onPlayState(true))
    on('pause', () => events?.onPlayState(false))
    on('waiting', () => events?.onBuffering(true))
    on('playing', () => events?.onBuffering(false))
    on('canplay', () => events?.onBuffering(false))
    on('ended', () => events?.onEnded())
    on('error', () => {
      events?.onBuffering(false)
      events?.onError()
    })
  })
}

export function setAudioEvents(e: AudioEvents) {
  events = e
}

// load starts url at startAt seconds. When the standby element already holds
// url, it takes over with its buffered data.
export function load(url: string, startAt = 0, autoplay = true) {
  init()
  const standby = 1 - active
  players[active].pause()
  if (loaded[standby] === url && !players[standby].error) {
    active = standby
  } else {
    players[active].src = url
    loaded[active] = url
    events?.onBuffering(true)
  }

  const el = players[active]
  el.currentTime = startAt
  events?.onTime(startAt, Number.isFinite(el.duration) ? el.duration : 0)
  if (autoplay) {
    // Autoplay can be refused until the user interacts with the page.
    el.play().catch(() => events?.onPlayState(false))
  } else {
    events?.onPlayState(false)
  }
}

// preload buffers url in the standby element; null frees it.
export function preload(url: string | null) {
  if (!canPreload) return
  init()
  const standby = 1 - active
  if (loaded[standby] === url) return
  const el = players[standby]
  el.pause()
  if (url) {
    el.src = url
  } else {
    el.removeAttribute('src')
    el.load()
  }
  loaded[standby] = url
}

export function play() {
  players[active]?.play().catch(() => events?.onPlayState(false))
}

export function pause() {
  players[active]?.pause()
}

export function seek(time: number) {
  const el = players[active]
  if (el) el.currentTime = time
}

export function currentTime(): number {
  return players[active]?.currentTime ?? 0
}

export function setVolume(volume: number, muted: boolean) {
  init()
  for (const el of players) {
    el.volume = volume
    el.muted = muted
  }
}

// stop pauses and unloads both elements.
export function stop() {
  for (const [i, el] of players.entries()) {
    el.pause()
    el.removeAttribute('src')
    el.load()
    loaded[i] = null
  }
  events?.onBuffering(false)
}
