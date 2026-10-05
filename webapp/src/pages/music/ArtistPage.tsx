import { useState } from 'react'
import { useParams } from 'react-router'
import { LuMicVocal } from 'react-icons/lu'
import { AlbumCard } from '@/components/music/MusicCards'
import { MusicCover } from '@/components/music/MusicCover'
import { fetchMusicTracks, useMusicArtist } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { useMusicStore } from '@/stores/music'
import { DetailHeader, EmptyState, GRID, PlayButtons, Spinner } from './components/shared'

// Playing an artist queues up to this many of their songs.
const ARTIST_QUEUE_SIZE = 500

export default function MusicArtistPage() {
  const { t } = useTranslation('music')
  const artistId = Number(useParams().id)
  const { data: artist, isLoading } = useMusicArtist(artistId)
  const playTracks = useMusicStore((s) => s.playTracks)
  const [bioOpen, setBioOpen] = useState(false)

  if (isLoading) return <Spinner />
  if (!artist) return <EmptyState icon={<LuMicVocal size={40} />} text={t('notFound')} />

  const play = async (shuffle: boolean) => {
    const tracks = await fetchMusicTracks({
      artist_id: artist.id,
      sort: 'album',
      limit: ARTIST_QUEUE_SIZE,
    })
    playTracks(tracks, shuffle ? Math.floor(Math.random() * tracks.length) : 0, { shuffle })
  }

  return (
    <div className="space-y-10">
      <DetailHeader
        art={<MusicCover image={artist.image} alt={artist.name} sizes="224px" kind="artist" />}
        eyebrow={t('labels.artist')}
        title={artist.name}
        meta={[
          artist.album_count > 0 && t('count.albums', { count: artist.album_count }),
          artist.track_count > 0 && t('count.songs', { count: artist.track_count }),
        ]
          .filter(Boolean)
          .join(' · ')}
      >
        <PlayButtons
          onPlay={() => play(false)}
          onShuffle={() => play(true)}
          playLabel={t('actions.play')}
          shuffleLabel={t('actions.shuffle')}
        />
      </DetailHeader>

      {artist.overview && (
        <div className="max-w-3xl">
          <p
            className={`whitespace-pre-line text-sm leading-relaxed text-fog-700 ${bioOpen ? '' : 'line-clamp-4'}`}
          >
            {artist.overview}
          </p>
          <button
            onClick={() => setBioOpen(!bioOpen)}
            className="mt-1 text-sm font-semibold text-white hover:underline"
          >
            {bioOpen ? t('artist.showLess') : t('artist.readMore')}
          </button>
        </div>
      )}

      {artist.albums.length > 0 && (
        <section className="space-y-4">
          <h2 className="text-xl font-bold text-white">{t('artist.albums')}</h2>
          <div className={GRID}>
            {artist.albums.map((album) => (
              <AlbumCard key={album.id} album={album} showArtist={false} />
            ))}
          </div>
        </section>
      )}

      {artist.appears_on.length > 0 && (
        <section className="space-y-4">
          <h2 className="text-xl font-bold text-white">{t('artist.appearsOn')}</h2>
          <div className={GRID}>
            {artist.appears_on.map((album) => (
              <AlbumCard key={album.id} album={album} />
            ))}
          </div>
        </section>
      )}
    </div>
  )
}
