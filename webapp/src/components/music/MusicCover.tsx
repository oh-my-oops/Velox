import { LuDisc3, LuMicVocal } from 'react-icons/lu'
import { ResponsiveImage } from '@/components/ResponsiveImage'
import type { ImageResource } from '@/types/api'

interface MusicCoverProps {
  image: ImageResource | null | undefined
  alt: string
  sizes: string
  kind?: 'album' | 'artist'
  className?: string
}

// MusicCover is square album art, or a round artist photo, with an icon
// standing in when there is no image.
export function MusicCover({ image, alt, sizes, kind = 'album', className = '' }: MusicCoverProps) {
  const shape = kind === 'artist' ? 'rounded-full' : 'rounded-md'
  if (!image) {
    const Icon = kind === 'artist' ? LuMicVocal : LuDisc3
    return (
      <div
        className={`flex aspect-square items-center justify-center bg-ink-300 text-fog-500 ${shape} ${className}`}
      >
        <Icon className="h-1/3 w-1/3" />
      </div>
    )
  }
  return (
    <ResponsiveImage
      data={image}
      sizes={sizes}
      alt={alt}
      className={`aspect-square bg-ink-300 ${shape} ${className}`}
    />
  )
}
