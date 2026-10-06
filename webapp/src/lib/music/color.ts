import type { ImageResource } from '@/types/api'

// The music pages are tinted with the colour of the cover art.
export const DEFAULT_COVER_COLOR = '#535353'

const BASE83 = '0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz#$%*+,-.:;=?@[]^_{|}~'

// coverColor is the average colour of an image: the DC component of its
// blurhash, the 4 base83 digits after the size and the AC maximum.
export function coverColor(image: ImageResource | null | undefined): string {
  const hash = image?.blurhash
  if (!hash || hash.length < 6) return DEFAULT_COVER_COLOR
  let value = 0
  for (const c of hash.slice(2, 6)) {
    const digit = BASE83.indexOf(c)
    if (digit < 0) return DEFAULT_COVER_COLOR
    value = value * 83 + digit
  }
  return `#${value.toString(16).padStart(6, '0')}`
}
