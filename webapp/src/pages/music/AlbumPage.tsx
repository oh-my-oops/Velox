import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import {
  LuCirclePlus,
  LuDisc3,
  LuListEnd,
  LuListStart,
  LuMicVocal,
  LuShuffle,
} from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { AddToPlaylistModal } from '@/components/music/AddToPlaylistModal'
import { DownloadButton } from '@/components/music/Downloads'
import { AlbumCard } from '@/components/music/MusicCards'
import { MusicCover } from '@/components/music/MusicCover'
import { TrackList } from '@/components/music/TrackList'
import { QualityBadge, SectionHead, Shelf, playerButton } from '@/components/music/ui'
import { useMusicAlbum, useMusicArtist } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { coverColor } from '@/lib/music/color'
import { audioFormat } from '@/lib/music/format'
import { isTauri } from '@/platform'
import { useMusicStore } from '@/stores/music'
import { DetailPage, EmptyState, Spinner } from './components/shared'

export default function MusicAlbumPage() {
  const { t } = useTranslation('music')
  const navigate = useNavigate()
  const albumId = Number(useParams().id)
  const { data: album, isLoading } = useMusicAlbum(albumId)
  const { data: artist } = useMusicArtist(album?.artist_id ?? 0)
  const playTracks = useMusicStore((s) => s.playTracks)
  const playNext = useMusicStore((s) => s.playNext)
  const addToQueue = useMusicStore((s) => s.addToQueue)
  const togglePlay = useMusicStore((s) => s.togglePlay)
  const current = useMusicStore((s) => s.queue[s.index]?.track.album_id === albumId)
  const isPlaying = useMusicStore((s) => s.isPlaying)
  const shuffled = useMusicStore((s) => s.unshuffled !== null)
  const [adding, setAdding] = useState(false)

  if (isLoading) return <Spinner />
  if (!album) {
    return (
      <div className="px-6 pt-6">
        <EmptyState icon={<LuDisc3 size={40} />} text={t('notFound')} />
      </div>
    )
  }

  const tracks = album.tracks
  const minutes = Math.floor(album.duration / 60)
  const more = artist?.albums.filter((a) => a.id !== album.id) ?? []
  const artistName = album.artist_id ? (
    <Link to={`/music/artists/${album.artist_id}`} className="hover:underline">
      {album.artist_name}
    </Link>
  ) : (
    album.artist_name
  )

  return (
    <DetailPage
      kind={
        <>
          {t('labels.album')} <QualityBadge quality={album.quality} />
        </>
      }
      title={album.title}
      art={
        <MusicCover
          image={album.cover}
          alt={album.title}
          sizes="232px"
          className="w-full shadow-[0_4px_60px_rgb(0_0_0/0.5)]"
        />
      }
      meta={[
        <span key="artist" className="inline-flex items-center gap-2 font-bold text-white">
          {artist?.image && (
            <MusicCover image={artist.image} alt="" sizes="24px" kind="artist" className="w-6" />
          )}
          {artistName}
        </span>,
        album.year > 0 && album.year,
        t('album.length', {
          songs: t('count.songs', { count: album.track_count }),
          minutes: Math.round(album.duration / 60),
        }),
        album.genre,
      ]}
      color={coverColor(album.cover)}
      playing={current && isPlaying}
      onPlay={tracks.length > 0 ? () => (current ? togglePlay() : playTracks(tracks)) : undefined}
      actions={
        <>
          <button
            onClick={() =>
              playTracks(tracks, Math.floor(Math.random() * tracks.length), { shuffle: true })
            }
            disabled={tracks.length === 0}
            aria-label={t('actions.shuffle')}
            title={t('actions.shuffle')}
            className={playerButton(current && shuffled, 'h-9 w-9')}
          >
            <LuShuffle size={28} />
          </button>
          <button
            onClick={() => setAdding(true)}
            aria-label={t('actions.addToPlaylist')}
            title={t('actions.addToPlaylist')}
            className={playerButton(false, 'h-9 w-9')}
          >
            <LuCirclePlus size={28} />
          </button>
          {isTauri() && <DownloadButton tracks={tracks} name={album.title} />}
          <button
            onClick={() => addToQueue(tracks)}
            aria-label={t('actions.addToQueue')}
            title={t('actions.addToQueue')}
            className={playerButton(false, 'h-9 w-9')}
          >
            <LuListEnd size={28} />
          </button>
          <ActionMenu
            size={24}
            items={[
              {
                label: t('actions.playNext'),
                icon: <LuListStart size={16} />,
                onClick: () => playNext(tracks),
              },
              ...(album.artist_id
                ? [
                    {
                      label: t('actions.goToArtist'),
                      icon: <LuMicVocal size={16} />,
                      onClick: () => navigate(`/music/artists/${album.artist_id}`),
                    },
                  ]
                : []),
            ]}
          />
        </>
      }
    >
      <TrackList variant="album" tracks={tracks} onPlay={(i) => playTracks(tracks, i)} />

      <div className="px-3 pt-8 text-[13px] leading-[1.7] text-fog-600">
        {album.year > 0 && (
          <strong className="block text-sm font-semibold text-white">
            {t('album.released', { year: album.year })}
          </strong>
        )}
        {[
          t('count.songs', { count: album.track_count }),
          t('album.duration', { minutes, seconds: Math.round(album.duration % 60) }),
          tracks[0] && audioFormat(tracks[0]),
        ]
          .filter(Boolean)
          .join(' · ')}
        {album.year > 0 && (
          <>
            <br />℗ {album.year} {album.artist_name}
          </>
        )}
      </div>

      {more.length > 0 && (
        <section className="mt-7">
          <SectionHead title={t('album.moreBy', { name: album.artist_name })} />
          <Shelf>
            {more.map((a) => (
              <AlbumCard key={a.id} album={a} />
            ))}
          </Shelf>
        </section>
      )}

      {adding && (
        <AddToPlaylistModal trackIds={tracks.map((tr) => tr.id)} onClose={() => setAdding(false)} />
      )}
    </DetailPage>
  )
}
