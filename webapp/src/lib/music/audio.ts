/**
 * Music playback engine: two <audio> elements living outside React. One plays,
 * the other preloads the next track, so moving on when a track ends doesn't
 * wait for the network (near-gapless). A crossfade plays both for a while,
 * the one fading out as the other fades in.
 *
 * Sound processing (ReplayGain, equalizer and the other effects) goes through
 * Web Audio, which the elements are routed into the first time it is needed.
 * Until then they play the plain way: Web Audio can't be undone for an
 * element, and the Linux desktop app (WebKitGTK) is safest without it.
 */

import {
  createEffects,
  hasEffects,
  NO_EFFECTS,
  type AudioEffects,
  type EffectsChain,
} from './effects'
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
// The volume change (linear) for the track each element holds.
const gains = [1, 1]
let effects = NO_EFFECTS
let graph: { ctx: AudioContext; gains: GainNode[]; effects: EffectsChain } | null = null
let volume = 1
let muted = false
// How loud each element plays within the volume: below 1 during a crossfade.
const levels = [1, 1]
// The crossfade running: the element fading out, and the timer that steps it.
let fading: { from: number; timer: ReturnType<typeof setInterval> } | null = null
// What the standby element is to hold; a crossfade uses it until it ends.
let upcoming: { url: string | null; gain: number } = { url: null, gain: 1 }
// WebKitGTK (the Linux desktop app) starts an element that buffered without
// playing only after as long as it sat buffered, so it gets no preloading.
const canPreload = !(isTauri() && navigator.platform.startsWith('Linux'))
const FADE_STEP_MS = 50

function init() {
  if (players.length) return
  players = [new Audio(), new Audio()]
  players.forEach((el, i) => {
    el.preload = 'auto'
    // Web Audio hears a stream from another origin (the desktop app's
    // server) only through CORS; without it, it gets silence.
    el.crossOrigin = 'anonymous'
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

// startGraph routes the elements through Web Audio once a volume change or
// an effect needs it.
function startGraph() {
  if (graph || (gains.every((g) => g === 1) && !hasEffects(effects))) return
  const ctx = new AudioContext()
  const chain = createEffects(ctx)
  chain.update(effects)
  graph = {
    ctx,
    effects: chain,
    gains: players.map((el, j) => {
      const node = ctx.createGain()
      node.gain.value = gains[j]
      ctx.createMediaElementSource(el).connect(node).connect(chain.input)
      return node
    }),
  }
  // A playing element is silent from now on until Web Audio runs.
  resume()
}

// setElementGain sets the volume change of one element's track. Smooth
// changes avoid a click in music that is playing.
function setElementGain(i: number, gain: number, smooth = false) {
  gains[i] = gain
  startGraph()
  if (!graph) return
  const param = graph.gains[i].gain
  const now = graph.ctx.currentTime
  param.cancelScheduledValues(now)
  if (smooth) param.setTargetAtTime(gain, now, 0.03)
  else param.setValueAtTime(gain, now)
}

// setGain changes the volume of the playing track (ReplayGain settings).
export function setGain(gain: number) {
  init()
  setElementGain(active, gain, true)
}

// setEffects changes the sound processing (equalizer and the rest).
export function setEffects(e: AudioEffects) {
  effects = e
  // Before the first track the elements don't exist; load starts the graph.
  if (!players.length) return
  startGraph()
  graph?.effects.update(e)
}

// resume wakes Web Audio, which browsers start suspended until the user
// interacts with the page.
function resume() {
  if (graph?.ctx.state === 'suspended') graph.ctx.resume().catch(() => {})
}

// load starts url at startAt seconds, with a volume change (linear). When the
// standby element already holds url, it takes over with its buffered data.
// With crossfade (seconds), the track playing fades out as url fades in.
export function load(url: string, startAt = 0, autoplay = true, gain = 1, crossfade = 0) {
  init()
  endFade()
  const from = active
  const standby = 1 - active
  if (!crossfade) players[active].pause()
  if (loaded[standby] === url && !players[standby].error) {
    active = standby
  } else {
    // The element playing keeps on while it fades out.
    if (crossfade) active = standby
    players[active].src = url
    loaded[active] = url
    events?.onBuffering(true)
  }

  const el = players[active]
  setElementGain(active, gain)
  el.currentTime = startAt
  events?.onTime(startAt, Number.isFinite(el.duration) ? el.duration : 0)
  if (crossfade) startFade(from, crossfade)
  if (autoplay) {
    resume()
    // Autoplay can be refused until the user interacts with the page.
    el.play().catch(() => events?.onPlayState(false))
  } else {
    events?.onPlayState(false)
  }
}

// startFade fades the element from out and the active one in, over seconds.
// Equal-power curves keep the loudness even through the fade.
function startFade(from: number, seconds: number) {
  const start = performance.now()
  const step = () => {
    const t = Math.min(1, (performance.now() - start) / (seconds * 1000))
    levels[active] = Math.sin((t * Math.PI) / 2)
    levels[from] = Math.cos((t * Math.PI) / 2)
    applyVolume()
    if (t === 1) endFade()
  }
  fading = { from, timer: setInterval(step, FADE_STEP_MS) }
  step()
}

// endFade stops a crossfade: the track fading out stops at once, the other
// plays on at full volume.
function endFade() {
  if (!fading) return
  clearInterval(fading.timer)
  players[fading.from].pause()
  fading = null
  levels.fill(1)
  applyVolume()
  fillStandby()
}

// preload buffers url in the standby element, to play with a volume change
// (linear); null frees it.
export function preload(url: string | null, gain = 1) {
  upcoming = { url, gain }
  if (!fading) fillStandby()
}

function fillStandby() {
  if (!canPreload) return
  init()
  const { url, gain } = upcoming
  const standby = 1 - active
  setElementGain(standby, gain)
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
  resume()
  players[active]?.play().catch(() => events?.onPlayState(false))
}

export function pause() {
  endFade()
  players[active]?.pause()
}

export function seek(time: number) {
  endFade()
  const el = players[active]
  if (el) el.currentTime = time
}

export function currentTime(): number {
  return players[active]?.currentTime ?? 0
}

export function setVolume(v: number, m: boolean) {
  init()
  volume = v
  muted = m
  applyVolume()
}

function applyVolume() {
  for (const [i, el] of players.entries()) {
    el.volume = volume * levels[i]
    el.muted = muted
  }
}

// stop pauses and unloads both elements.
export function stop() {
  endFade()
  for (const [i, el] of players.entries()) {
    el.pause()
    el.removeAttribute('src')
    el.load()
    loaded[i] = null
  }
  events?.onBuffering(false)
}
