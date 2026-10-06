package com.velox.app.data.repository.music

import com.velox.app.data.api.VeloxApi
import com.velox.app.data.api.VeloxApiProvider
import com.velox.app.data.dto.music.CreateMusicPlaylistRequest
import com.velox.app.data.dto.music.MusicPlaylistTracksRequest
import com.velox.app.data.dto.music.RenameMusicPlaylistRequest
import com.velox.app.data.dto.music.ReorderMusicPlaylistRequest
import com.velox.app.data.repository.safeApiCall
import com.velox.app.data.repository.safeMessageCall
import com.velox.app.data.repository.safeRawApiCall
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.Headphone
import com.velox.app.domain.model.music.HeadphoneProfile
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicAlbumDetail
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicArtistDetail
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicPlaylistDetail
import com.velox.app.domain.model.music.MusicQuality
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.domain.repository.music.MusicRepository
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class MusicRepositoryImpl @Inject constructor(
    private val apiProvider: VeloxApiProvider,
) : MusicRepository {

    private val api: VeloxApi
        get() = apiProvider.getApi()

    override suspend fun hasMusicLibrary(): DataResult<Boolean> =
        safeApiCall({ api.getLibraries() }) { libraries -> libraries.any { it.type == "music" } }

    override suspend fun getAlbums(
        search: String?,
        sort: String?,
        limit: Int,
        offset: Int,
        quality: MusicQuality?,
    ): DataResult<List<MusicAlbum>> =
        safeApiCall({ api.getMusicAlbums(search.orNullIfBlank(), sort, limit, offset, quality?.apiValue()) }) { list ->
            list.map { it.toDomain() }
        }

    override suspend fun getAlbum(albumId: Long): DataResult<MusicAlbumDetail> =
        safeApiCall({ api.getMusicAlbum(albumId) }) { it.toDomain() }

    override suspend fun getArtists(search: String?, sort: String?, limit: Int, offset: Int): DataResult<List<MusicArtist>> =
        safeApiCall({ api.getMusicArtists(search.orNullIfBlank(), sort, limit, offset) }) { list -> list.map { it.toDomain() } }

    override suspend fun getArtist(artistId: Long): DataResult<MusicArtistDetail> =
        safeApiCall({ api.getMusicArtist(artistId) }) { it.toDomain() }

    override suspend fun getTracks(
        search: String?,
        sort: String?,
        artistId: Long?,
        limit: Int,
        offset: Int,
        quality: MusicQuality?,
    ): DataResult<List<MusicTrack>> =
        safeApiCall({ api.getMusicTracks(search.orNullIfBlank(), sort, artistId, limit, offset, quality?.apiValue()) }) { list ->
            list.map { it.toDomain() }
        }

    override suspend fun getLyrics(trackId: Long): DataResult<MusicLyrics?> =
        safeRawApiCall({ api.getMusicLyrics(trackId) }) { it.data?.toDomain() }

    override suspend fun recordPlay(trackId: Long): DataResult<Unit> =
        safeMessageCall { api.recordMusicPlay(trackId) }

    override suspend fun clearPlays(): DataResult<Unit> = safeMessageCall { api.clearMusicPlays() }

    override suspend fun searchHeadphones(search: String): DataResult<List<Headphone>> =
        safeApiCall({ api.searchHeadphones(search) }) { list -> list.map { it.toDomain() } }

    override suspend fun getHeadphoneProfile(path: String): DataResult<HeadphoneProfile> =
        safeApiCall({ api.getHeadphoneProfile(path) }) { it.toDomain() }

    override suspend fun getPlaylists(): DataResult<List<MusicPlaylist>> =
        safeApiCall({ api.getMusicPlaylists() }) { list -> list.map { it.toDomain() } }

    override suspend fun getPlaylist(playlistId: Long): DataResult<MusicPlaylistDetail> =
        safeApiCall({ api.getMusicPlaylist(playlistId) }) { it.toDomain() }

    override suspend fun createPlaylist(name: String, trackIds: List<Long>): DataResult<MusicPlaylist> =
        safeApiCall({ api.createMusicPlaylist(CreateMusicPlaylistRequest(name, trackIds)) }) { it.toDomain() }

    override suspend fun renamePlaylist(playlistId: Long, name: String): DataResult<Unit> =
        safeMessageCall { api.renameMusicPlaylist(playlistId, RenameMusicPlaylistRequest(name)) }

    override suspend fun deletePlaylist(playlistId: Long): DataResult<Unit> =
        safeMessageCall { api.deleteMusicPlaylist(playlistId) }

    override suspend fun addToPlaylist(playlistId: Long, trackIds: List<Long>): DataResult<Unit> =
        safeMessageCall { api.addMusicPlaylistTracks(playlistId, MusicPlaylistTracksRequest(trackIds)) }

    override suspend fun reorderPlaylist(playlistId: Long, itemIds: List<Long>): DataResult<Unit> =
        safeMessageCall { api.reorderMusicPlaylist(playlistId, ReorderMusicPlaylistRequest(itemIds)) }

    override suspend fun removeFromPlaylist(playlistId: Long, itemId: Long): DataResult<Unit> =
        safeMessageCall { api.removeMusicPlaylistItem(playlistId, itemId) }

    private fun String?.orNullIfBlank(): String? = this?.trim()?.takeIf { it.isNotEmpty() }

    private fun MusicQuality.apiValue(): String = when (this) {
        MusicQuality.Lossless -> "lossless"
        MusicQuality.HiRes -> "hires"
    }
}
