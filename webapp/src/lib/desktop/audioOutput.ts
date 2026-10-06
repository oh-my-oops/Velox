import { create } from 'zustand'
import { invoke } from '@tauri-apps/api/core'
import { listen, type UnlistenFn } from '@tauri-apps/api/event'
import { useAudioSettings } from '@/stores/audioSettings'

// The computer's sound output (audio_output.rs).
interface AudioOutput {
  key: string
  name: string
}

// The name of the output music plays through; null until the app knows it.
export const useAudioOutput = create<{ name: string | null }>(() => ({ name: null }))

function apply(output: AudioOutput | null) {
  if (!output) return
  useAudioOutput.setState({ name: output.name })
  useAudioSettings.getState().setOutput(output.key)
}

// watchAudioOutput follows the output, so each one (speakers, headphones, a
// USB DAC…) keeps its own Audio Lab. Desktop app only.
export async function watchAudioOutput(): Promise<UnlistenFn> {
  const unlisten = await listen<AudioOutput | null>('audio-output', (e) => apply(e.payload))
  apply(await invoke<AudioOutput | null>('audio_output'))
  return unlisten
}
