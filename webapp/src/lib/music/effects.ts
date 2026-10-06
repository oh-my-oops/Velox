import type { EqFilter } from '@/types/music'

export type CrossfeedLevel = 'off' | 'light' | 'medium' | 'strong'

// AudioEffects is the sound processing after each track's own volume change
// (ReplayGain): equalizer, crossfeed, then mono and balance.
export interface AudioEffects {
  preamp: number // dB, room for the equalizer's boosts
  filters: EqFilter[]
  crossfeed: CrossfeedLevel
  mono: boolean
  balance: number // -1 (left only) to 1 (right only)
}

export const NO_EFFECTS: AudioEffects = {
  preamp: 0,
  filters: [],
  crossfeed: 'off',
  mono: false,
  balance: 0,
}

export function hasEffects(e: AudioEffects): boolean {
  return (
    e.preamp !== 0 || e.filters.length > 0 || e.crossfeed !== 'off' || e.mono || e.balance !== 0
  )
}

// The crossfeed presets of bs2b (Bauer stereophonic-to-binaural): cut
// frequency (Hz) and feed level (dB; higher feeds less to the other ear).
// The Android app uses the same.
const CROSSFEED = {
  light: { fcut: 650, feed: 9.5 }, // Jan Meier
  medium: { fcut: 700, feed: 6 }, // Chu Moy
  strong: { fcut: 700, feed: 4.5 }, // bs2b default
}

// Volume changes ease in over a few milliseconds, so they don't click.
const EASE_SECONDS = 0.01

export interface EffectsChain {
  input: AudioNode
  update: (e: AudioEffects) => void
}

// createEffects builds the processing in ctx: input → EQ filters → crossfeed
// → mono → balance → speakers. Sliders only change values; other changes
// rebuild the part between input and mono.
export function createEffects(ctx: AudioContext): EffectsChain {
  const input = ctx.createGain()
  // Down-mixes to one channel while mono is on...
  const mono = ctx.createGain()
  mono.channelCountMode = 'explicit'
  mono.channelInterpretation = 'speakers'
  mono.channelCount = 2
  // ...and back to two, so a mono track reaches both sides.
  const stereo = ctx.createGain()
  stereo.channelCountMode = 'explicit'
  stereo.channelInterpretation = 'speakers'
  stereo.channelCount = 2
  const split = ctx.createChannelSplitter(2)
  const left = ctx.createGain()
  const right = ctx.createGain()
  const merge = ctx.createChannelMerger(2)
  mono.connect(stereo).connect(split)
  split.connect(left, 0).connect(merge, 0, 0)
  split.connect(right, 1).connect(merge, 0, 1)
  merge.connect(ctx.destination)

  let filters: BiquadFilterNode[] = []
  let crossfeed: AudioNode[] = []
  let shape = ''

  const ease = (param: AudioParam, value: number) => {
    param.cancelScheduledValues(ctx.currentTime)
    param.setTargetAtTime(value, ctx.currentTime, EASE_SECONDS)
  }

  return {
    input,
    update(e) {
      const next = JSON.stringify([e.filters.map((f) => f.type), e.crossfeed])
      if (next !== shape) {
        shape = next
        input.disconnect()
        for (const node of [...filters, ...crossfeed]) node.disconnect()
        filters = e.filters.map((f) => {
          const node = ctx.createBiquadFilter()
          node.type = f.type
          return node
        })
        let last: AudioNode = input
        for (const node of filters) last = last.connect(node)
        crossfeed = []
        if (e.crossfeed !== 'off') {
          const block = createCrossfeed(ctx, CROSSFEED[e.crossfeed])
          crossfeed = block.nodes
          last.connect(block.input)
          last = block.output
        }
        last.connect(mono)
      }
      e.filters.forEach((f, i) => {
        filters[i].frequency.value = f.freq
        filters[i].Q.value = f.q
        ease(filters[i].gain, f.gain)
      })
      ease(input.gain, 10 ** (e.preamp / 20))
      mono.channelCount = e.mono ? 1 : 2
      ease(left.gain, e.balance > 0 ? 1 - e.balance : 1)
      ease(right.gain, e.balance < 0 ? 1 + e.balance : 1)
    },
  }
}

// createCrossfeed builds bs2b's crossfeed: each ear also hears the other
// channel's lows, a little later, as from speakers across a room. Without it
// a hard-panned instrument sounds only in one ear, which tires on headphones.
function createCrossfeed(ctx: AudioContext, { fcut, feed }: { fcut: number; feed: number }) {
  const gbLo = (feed * -5) / 6 - 3
  const gbHi = feed / 6 - 3
  const gLo = 10 ** (gbLo / 20)
  const gHi = 1 - 10 ** (gbHi / 20)
  const fcHi = fcut * 2 ** ((gbLo - 20 * Math.log10(gHi)) / 12)
  const xLo = Math.exp((-2 * Math.PI * fcut) / ctx.sampleRate)
  const xHi = Math.exp((-2 * Math.PI * fcHi) / ctx.sampleRate)

  // Both channels, also of a mono track.
  const input = ctx.createGain()
  input.channelCountMode = 'explicit'
  input.channelInterpretation = 'speakers'
  input.channelCount = 2
  // The same ear, its highs lifted a little...
  const direct = ctx.createIIRFilter([1 - gHi * (1 - xHi), -xHi], [1, -xHi])
  // ...plus the lows of the other ear's channel.
  const cross = ctx.createIIRFilter([gLo * (1 - xLo)], [1, -xLo])
  const split = ctx.createChannelSplitter(2)
  const swap = ctx.createChannelMerger(2)
  const output = ctx.createGain()
  output.gain.value = 1 / (1 - gHi + gLo)
  input.connect(direct).connect(output)
  input.connect(cross).connect(split)
  split.connect(swap, 0, 1)
  split.connect(swap, 1, 0)
  swap.connect(output)
  return { input, output, nodes: [input, direct, cross, split, swap, output] }
}
