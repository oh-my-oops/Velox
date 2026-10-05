import { useState } from 'react'
import { Link, useParams } from 'react-router'
import { LuDisc3, LuListEnd, LuListPlus, LuListStart } from 'react-icons/lu'
import { ActionMenu } from '@/components/ActionMenu'
import { AddToPlaylistModal } from '@/components/music/AddToPlaylistModal'
import { MusicCover } from '@/components/music/MusicCover'
import { TrackList } from '@/components/music/TrackList'
import { useMusicAlbum } from '@/hooks/stores/useMusic'
import { useTranslation } from '@/hooks/useTranslation'
import { formatTime } from '@/lib/music/format'
import { useMusicStore } from '@/stores/music'
import { DetailHeader, EmptyState, PlayButtons, Spinner } from './components/shared'

export default function MusicAlbumPage() {
  const { t } = useTranslation('music')
  const albumId = Number(useParams().id)
  const { data: album, isLoading } = useMusicAlbum(albumId)
  const playTracks = useMusicStore((s) => s.playTracks)
  const playNext = useMusicStore((s) => s.playNext)
  const addToQueue = useMusicStore((s) => s.addToQueue)
  const [adding, setAdding] = useState(false)

  if (isLoading) return <Spinner />
  if (!album) return <EmptyState icon={<LuDisc3 size={40} />} text={t('notFound')} />

  const tracks = album.tracks
  const meta = [
    album.year > 0 && String(album.year),
    t('count.songs', { count: album.track_count }),
    formatTime(album.duration),
    album.genre,
  ].filter((m): m is string => !!m)

  return (
    <div className="space-y-8">
      <DetailHeader
        art={<MusicCover image={album.cover} alt={album.title} sizes="224px" />}
        eyebrow={t('labels.album')}
        title={album.title}
        meta={
          <>
            {album.artist_id ? (
              <Link
                to={`/music/artists/${album.artist_id}`}
                className="font-semibold text-white hover:underline"
              >
                {album.artist_name}
              </Link>
            ) : (
              <span className="font-semibold text-white">{album.artist_name}</span>
            )}
            {meta.map((m) => (
              <span key={m}> · {m}</span>
            ))}
          </>
        }
      >
        <PlayButtons
          onPlay={() => playTracks(tracks)}
          onShuffle={() =>
            playTracks(tracks, Math.floor(Math.random() * tracks.length), { shuffle: true })
          }
          disabled={tracks.length === 0}
          playLabel={t('actions.play')}
          shuffleLabel={t('actions.shuffle')}
        />
        <ActionMenu
          items={[
            {
              label: t('actions.playNext'),
              icon: <LuListStart size={16} />,
              onClick: () => playNext(tracks),
            },
            {
              label: t('actions.addToQueue'),
              icon: <LuListEnd size={16} />,
              onClick: () => addToQueue(tracks),
            },
            {
              label: t('actions.addToPlaylist'),
              icon: <LuListPlus size={16} />,
              onClick: () => setAdding(true),
            },
          ]}
        />
      </DetailHeader>

      <TrackList variant="album" tracks={tracks} onPlay={(i) => playTracks(tracks, i)} />

      {adding && (
        <AddToPlaylistModal trackIds={tracks.map((tr) => tr.id)} onClose={() => setAdding(false)} />
      )}
    </div>
  )
}
