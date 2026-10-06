import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { api, nextPageOffset, type Page } from '@velox/shared/api'
import { useLibraries } from '@/hooks/stores/useMedia'
import type {
  Headphone,
  HeadphoneProfile,
  MusicAlbum,
  MusicAlbumDetail,
  MusicArtist,
  MusicArtistDetail,
  MusicListParams,
  MusicLyrics,
  MusicPlaylist,
  MusicPlaylistDetail,
  MusicTrack,
} from '@/types/music'

const PAGE_SIZE = 100

// useHasMusicLibrary tells whether the server has a music library, to show
// the Music section only when there is something in it.
export function useHasMusicLibrary() {
  const { data: libraries } = useLibraries()
  return libraries?.some((lib) => lib.type === 'music') ?? false
}

function listQuery(params: MusicListParams) {
  const q = new URLSearchParams()
  for (const [key, value] of Object.entries(params)) {
    if (value !== undefined && value !== '') q.append(key, String(value))
  }
  const s = q.toString()
  return s ? `?${s}` : ''
}

const musicApi = {
  albums: (p: MusicListParams) => api.getPage<MusicAlbum>(`/music/albums${listQuery(p)}`),
  album: (id: number) => api.get<MusicAlbumDetail>(`/music/albums/${id}`),
  artists: (p: MusicListParams) => api.getPage<MusicArtist>(`/music/artists${listQuery(p)}`),
  artist: (id: number) => api.get<MusicArtistDetail>(`/music/artists/${id}`),
  tracks: (p: MusicListParams) => api.getPage<MusicTrack>(`/music/tracks${listQuery(p)}`),
  lyrics: (id: number) => api.get<MusicLyrics | null>(`/music/tracks/${id}/lyrics`),
  playlists: () => api.get<MusicPlaylist[]>('/music/playlists'),
  playlist: (id: number) => api.get<MusicPlaylistDetail>(`/music/playlists/${id}`),
  headphones: (search: string) =>
    api.get<Headphone[]>(`/music/autoeq?search=${encodeURIComponent(search)}`),
  headphoneProfile: (path: string) =>
    api.get<HeadphoneProfile>(`/music/autoeq/profile?path=${encodeURIComponent(path)}`),
}

export const musicKeys = {
  all: ['music'] as const,
  albums: (p: MusicListParams) => [...musicKeys.all, 'albums', p] as const,
  album: (id: number) => [...musicKeys.all, 'album', id] as const,
  artists: (p: MusicListParams) => [...musicKeys.all, 'artists', p] as const,
  artist: (id: number) => [...musicKeys.all, 'artist', id] as const,
  tracks: (p: MusicListParams) => [...musicKeys.all, 'tracks', p] as const,
  lyrics: (id: number) => [...musicKeys.all, 'lyrics', id] as const,
  playlists: () => [...musicKeys.all, 'playlists'] as const,
  playlist: (id: number) => [...musicKeys.all, 'playlist', id] as const,
  headphones: (search: string) => [...musicKeys.all, 'headphones', search] as const,
  headphoneProfile: (path: string) => [...musicKeys.all, 'headphoneProfile', path] as const,
}

function nextOffset<T>(lastPage: Page<T>, allPages: Page<T>[]) {
  return nextPageOffset(lastPage, allPages, PAGE_SIZE)
}

export function useMusicAlbums(params: MusicListParams = {}) {
  return useInfiniteQuery({
    queryKey: musicKeys.albums(params),
    queryFn: ({ pageParam }) => musicApi.albums({ ...params, offset: pageParam, limit: PAGE_SIZE }),
    initialPageParam: 0,
    getNextPageParam: nextOffset,
    staleTime: 60 * 1000,
  })
}

export function useMusicArtists(params: MusicListParams = {}) {
  return useInfiniteQuery({
    queryKey: musicKeys.artists(params),
    queryFn: ({ pageParam }) =>
      musicApi.artists({ ...params, offset: pageParam, limit: PAGE_SIZE }),
    initialPageParam: 0,
    getNextPageParam: nextOffset,
    staleTime: 60 * 1000,
  })
}

export function useMusicTracks(params: MusicListParams = {}) {
  return useInfiniteQuery({
    queryKey: musicKeys.tracks(params),
    queryFn: ({ pageParam }) => musicApi.tracks({ ...params, offset: pageParam, limit: PAGE_SIZE }),
    initialPageParam: 0,
    getNextPageParam: nextOffset,
    staleTime: 60 * 1000,
  })
}

// useMusicHistory lists the tracks the user played, most recent or most
// played first. It refetches on every visit: plays are added while listening.
export function useMusicHistory(sort: 'recent' | 'most_played') {
  return useInfiniteQuery({
    queryKey: musicKeys.tracks({ sort }),
    queryFn: ({ pageParam }) => musicApi.tracks({ sort, offset: pageParam, limit: PAGE_SIZE }),
    initialPageParam: 0,
    getNextPageParam: nextOffset,
    staleTime: 0,
  })
}

export function useClearMusicHistory() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: () => api.delete('/music/plays'),
    onSuccess: () => {
      for (const sort of ['recent', 'most_played']) {
        queryClient.invalidateQueries({ queryKey: musicKeys.tracks({ sort }) })
      }
    },
  })
}

// fetchMusicTracks loads one page of tracks outside React (e.g. "shuffle all").
export async function fetchMusicTracks(params: MusicListParams) {
  return (await musicApi.tracks(params)).items
}

export function useMusicAlbum(id: number) {
  return useQuery({
    queryKey: musicKeys.album(id),
    queryFn: () => musicApi.album(id),
    enabled: id > 0,
    staleTime: 60 * 1000,
  })
}

// useFetchMusicAlbum loads an album (from cache when fresh) outside render,
// e.g. to play it from its card.
export function useFetchMusicAlbum() {
  const queryClient = useQueryClient()
  return (id: number) =>
    queryClient.fetchQuery({
      queryKey: musicKeys.album(id),
      queryFn: () => musicApi.album(id),
      staleTime: 60 * 1000,
    })
}

export function useMusicArtist(id: number) {
  return useQuery({
    queryKey: musicKeys.artist(id),
    queryFn: () => musicApi.artist(id),
    enabled: id > 0,
    staleTime: 60 * 1000,
  })
}

export function useMusicLyrics(trackId: number | undefined) {
  return useQuery({
    queryKey: musicKeys.lyrics(trackId ?? 0),
    queryFn: () => musicApi.lyrics(trackId!),
    enabled: !!trackId,
    staleTime: Infinity,
  })
}

// useHeadphones searches the headphones that have an EQ profile (AutoEq).
export function useHeadphones(search: string) {
  return useQuery({
    queryKey: musicKeys.headphones(search),
    queryFn: () => musicApi.headphones(search),
    enabled: search.length > 0,
    staleTime: 60 * 60 * 1000,
    placeholderData: (previous) => previous,
  })
}

// useFetchHeadphoneProfile loads the EQ profile of a headphone found by
// useHeadphones.
export function useFetchHeadphoneProfile() {
  const queryClient = useQueryClient()
  return (path: string) =>
    queryClient.fetchQuery({
      queryKey: musicKeys.headphoneProfile(path),
      queryFn: () => musicApi.headphoneProfile(path),
      staleTime: Infinity,
    })
}

export function useMusicPlaylists() {
  return useQuery({
    queryKey: musicKeys.playlists(),
    queryFn: musicApi.playlists,
    staleTime: 60 * 1000,
  })
}

export function useMusicPlaylist(id: number) {
  return useQuery({
    queryKey: musicKeys.playlist(id),
    queryFn: () => musicApi.playlist(id),
    enabled: id > 0,
  })
}

// useFetchMusicPlaylist loads a playlist outside render, e.g. to play it from
// its card.
export function useFetchMusicPlaylist() {
  const queryClient = useQueryClient()
  return (id: number) =>
    queryClient.fetchQuery({
      queryKey: musicKeys.playlist(id),
      queryFn: () => musicApi.playlist(id),
    })
}

// Every playlist write refreshes the list (counts, covers) and the playlist.
function usePlaylistMutation<V, R>(fn: (vars: V) => Promise<R>, playlistId?: (vars: V) => number) {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: fn,
    onSuccess: (_data, vars) => {
      queryClient.invalidateQueries({ queryKey: musicKeys.playlists() })
      if (playlistId)
        queryClient.invalidateQueries({ queryKey: musicKeys.playlist(playlistId(vars)) })
    },
  })
}

export function useCreateMusicPlaylist() {
  return usePlaylistMutation((v: { name: string; trackIds?: number[] }) =>
    api.post<MusicPlaylistDetail>('/music/playlists', { name: v.name, track_ids: v.trackIds }),
  )
}

export function useRenameMusicPlaylist() {
  return usePlaylistMutation(
    (v: { id: number; name: string }) =>
      api.patch<void>(`/music/playlists/${v.id}`, { name: v.name }),
    (v) => v.id,
  )
}

export function useDeleteMusicPlaylist() {
  return usePlaylistMutation((id: number) => api.delete(`/music/playlists/${id}`))
}

export function useAddToMusicPlaylist() {
  return usePlaylistMutation(
    (v: { id: number; trackIds: number[] }) =>
      api.post<void>(`/music/playlists/${v.id}/tracks`, { track_ids: v.trackIds }),
    (v) => v.id,
  )
}

export function useRemoveFromMusicPlaylist() {
  return usePlaylistMutation(
    (v: { id: number; itemId: number }) =>
      api.delete(`/music/playlists/${v.id}/tracks/${v.itemId}`),
    (v) => v.id,
  )
}

export function useReorderMusicPlaylist() {
  return usePlaylistMutation(
    (v: { id: number; itemIds: number[] }) =>
      api.put<void>(`/music/playlists/${v.id}/tracks`, { item_ids: v.itemIds }),
    (v) => v.id,
  )
}
