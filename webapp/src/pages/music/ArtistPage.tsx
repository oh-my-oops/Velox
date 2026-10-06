import { useState } from 'react'
import { useParams } from 'react-router'
import { LuMicVocal, LuShuffle } from 'react-icons/lu'
import { AlbumCard } from '@/components/music/MusicCards'
import { MusicCover } from '@/components/music/MusicCover'
import { CardGrid, SectionHead, playerButton } from '@/components/music/ui'
import { fetchMusicTracks, useMusicArtist } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { coverColor } from '@/lib/music/color'
import { useMusicStore } from '@/stores/music'
import { DetailPage, EmptyState, Spinner } from './components/shared'

// Playing an artist queues up to this many of their songs.
const ARTIST_QUEUE_SIZE = 500

export default function MusicArtistPage() {
  const { t } = useTranslation('music')
  const artistId = Number(useParams().id)
  const { data: artist, isLoading } = useMusicArtist(artistId)
  const playTracks = useMusicStore((s) => s.playTracks)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const current = useMusicStore((s) => s.queue[s.index]?.track.artist_id === artistId)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const [bioOpen, setBioOpen] = useState(false)

  if (isLoading) return <Spinner />
  if (!artist) {
    return (
      <div className="px-6 pt-6">
        <EmptyState icon={<LuMicVocal size={40} />} text={t('notFound')} />
      </div>
    )
  }

  const play = async (shuffle: boolean) => {
    const tracks = await fetchMusicTracks({
      artist_id: artist.id,
      sort: 'album',
      limit: ARTIST_QUEUE_SIZE,
    })
    playTracks(tracks, shuffle ? Math.floor(Math.random() * tracks.length) : 0, { shuffle })
  }

  return (
    <DetailPage
      kind={t('labels.artist')}
      title={artist.name}
      art={
        <MusicCover
          image={artist.image}
          alt={artist.name}
          sizes="232px"
          kind="artist"
          className="w-full shadow-[0_4px_60px_rgb(0_0_0/0.5)]"
        />
      }
      meta={[
        artist.album_count > 0 && t('count.albums', { count: artist.album_count }),
        artist.track_count > 0 && t('count.songs', { count: artist.track_count }),
      ]}
      color={coverColor(artist.image)}
      playing={current && isPlaying}
      onPlay={artist.track_count > 0 ? () => (current ? togglePlay() : play(false)) : undefined}
      actions={
        <button
          onClick={() => play(true)}
          disabled={artist.track_count === 0}
          aria-label={t('actions.shuffle')}
          title={t('actions.shuffle')}
          className={playerButton(false, 'h-9 w-9')}
        >
          <LuShuffle size={28} />
        </button>
      }
    >
      {artist.overview && (
        <section className="max-w-3xl">
          <SectionHead title={t('artist.about')} />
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
        </section>
      )}

      {artist.albums.length > 0 && (
        <section className="mt-7">
          <SectionHead title={t('artist.albums')} />
          <CardGrid>
            {artist.albums.map((album) => (
              <AlbumCard key={album.id} album={album} showArtist={false} />
            ))}
          </CardGrid>
        </section>
      )}

      {artist.appears_on.length > 0 && (
        <section className="mt-7">
          <SectionHead title={t('artist.appearsOn')} />
          <CardGrid>
            {artist.appears_on.map((album) => (
              <AlbumCard key={album.id} album={album} />
            ))}
          </CardGrid>
        </section>
      )}
    </DetailPage>
  )
}
