package com.velox.app.domain.repository.music

import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicAlbumDetail
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicArtistDetail
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicPlaylistDetail
import com.velox.app.domain.model.music.MusicTrack

interface MusicRepository {
    // Whether the server has a music library, to show the Music section only then.
    suspend fun hasMusicLibrary(): DataResult<Boolean>

    suspend fun getAlbums(search: String?, sort: String?, limit: Int, offset: Int): DataResult<List<MusicAlbum>>

    suspend fun getAlbum(albumId: Long): DataResult<MusicAlbumDetail>

    suspend fun getArtists(search: String?, sort: String?, limit: Int, offset: Int): DataResult<List<MusicArtist>>

    suspend fun getArtist(artistId: Long): DataResult<MusicArtistDetail>

    suspend fun getTracks(
        search: String?,
        sort: String?,
        artistId: Long?,
        limit: Int,
        offset: Int,
    ): DataResult<List<MusicTrack>>

    // Success(null) when the track has no lyrics.
    suspend fun getLyrics(trackId: Long): DataResult<MusicLyrics?>

    suspend fun getPlaylists(): DataResult<List<MusicPlaylist>>

    suspend fun getPlaylist(playlistId: Long): DataResult<MusicPlaylistDetail>

    suspend fun createPlaylist(name: String, trackIds: List<Long>): DataResult<MusicPlaylist>

    suspend fun renamePlaylist(playlistId: Long, name: String): DataResult<Unit>

    suspend fun deletePlaylist(playlistId: Long): DataResult<Unit>

    suspend fun addToPlaylist(playlistId: Long, trackIds: List<Long>): DataResult<Unit>

    suspend fun reorderPlaylist(playlistId: Long, itemIds: List<Long>): DataResult<Unit>

    suspend fun removeFromPlaylist(playlistId: Long, itemId: Long): DataResult<Unit>
}
