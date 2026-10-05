package com.velox.app.data.dto.music

import androidx.annotation.Keep
import com.velox.app.data.model.ImageResourceDto
import com.velox.app.data.model.toDomain
import com.velox.app.domain.model.music.LyricsLine
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicAlbumDetail
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicArtistDetail
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicPlaylistDetail
import com.velox.app.domain.model.music.MusicPlaylistItem
import com.velox.app.domain.model.music.MusicTrack
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

@Keep
@Serializable
data class MusicArtistDto(
    @SerialName("id") val id: Long,
    @SerialName("name") val name: String,
    @SerialName("overview") val overview: String = "",
    @SerialName("album_count") val albumCount: Int = 0,
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("image") val image: ImageResourceDto? = null,
) {
    fun toDomain() = MusicArtist(
        id = id,
        name = name,
        overview = overview,
        albumCount = albumCount,
        trackCount = trackCount,
        image = image?.toDomain(),
    )
}

@Keep
@Serializable
data class MusicAlbumDto(
    @SerialName("id") val id: Long,
    @SerialName("title") val title: String,
    @SerialName("artist_id") val artistId: Long? = null,
    @SerialName("artist_name") val artistName: String = "",
    @SerialName("year") val year: Int = 0,
    @SerialName("genre") val genre: String = "",
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("duration") val duration: Double = 0.0,
    @SerialName("cover") val cover: ImageResourceDto? = null,
) {
    fun toDomain() = MusicAlbum(
        id = id,
        title = title,
        artistId = artistId,
        artistName = artistName,
        year = year,
        genre = genre,
        trackCount = trackCount,
        durationSeconds = duration,
        cover = cover?.toDomain(),
    )
}

// Also decodes playlist entries, which carry an item_id next to the track.
@Keep
@Serializable
data class MusicTrackDto(
    @SerialName("id") val id: Long,
    @SerialName("title") val title: String,
    @SerialName("artist_id") val artistId: Long? = null,
    @SerialName("artist_name") val artistName: String = "",
    @SerialName("album_id") val albumId: Long,
    @SerialName("album_title") val albumTitle: String = "",
    @SerialName("album_artist_name") val albumArtistName: String = "",
    @SerialName("track_number") val trackNumber: Int = 0,
    @SerialName("disc_number") val discNumber: Int = 0,
    @SerialName("duration") val duration: Double = 0.0,
    @SerialName("container") val container: String = "",
    @SerialName("codec") val codec: String = "",
    @SerialName("sample_rate") val sampleRate: Int = 0,
    @SerialName("bit_depth") val bitDepth: Int = 0,
    @SerialName("cover") val cover: ImageResourceDto? = null,
    @SerialName("item_id") val itemId: Long? = null,
) {
    fun toDomain() = MusicTrack(
        id = id,
        title = title,
        artistId = artistId,
        artistName = artistName,
        albumId = albumId,
        albumTitle = albumTitle,
        albumArtistName = albumArtistName,
        trackNumber = trackNumber,
        discNumber = discNumber,
        durationSeconds = duration,
        container = container,
        codec = codec,
        sampleRate = sampleRate,
        bitDepth = bitDepth,
        cover = cover?.toDomain(),
    )
}

@Keep
@Serializable
data class MusicAlbumDetailDto(
    @SerialName("id") val id: Long,
    @SerialName("title") val title: String,
    @SerialName("artist_id") val artistId: Long? = null,
    @SerialName("artist_name") val artistName: String = "",
    @SerialName("year") val year: Int = 0,
    @SerialName("genre") val genre: String = "",
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("duration") val duration: Double = 0.0,
    @SerialName("cover") val cover: ImageResourceDto? = null,
    @SerialName("tracks") val tracks: List<MusicTrackDto> = emptyList(),
) {
    fun toDomain() = MusicAlbumDetail(
        album = MusicAlbumDto(id, title, artistId, artistName, year, genre, trackCount, duration, cover).toDomain(),
        tracks = tracks.map { it.toDomain() },
    )
}

@Keep
@Serializable
data class MusicArtistDetailDto(
    @SerialName("id") val id: Long,
    @SerialName("name") val name: String,
    @SerialName("overview") val overview: String = "",
    @SerialName("album_count") val albumCount: Int = 0,
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("image") val image: ImageResourceDto? = null,
    @SerialName("albums") val albums: List<MusicAlbumDto> = emptyList(),
    @SerialName("appears_on") val appearsOn: List<MusicAlbumDto> = emptyList(),
) {
    fun toDomain() = MusicArtistDetail(
        artist = MusicArtistDto(id, name, overview, albumCount, trackCount, image).toDomain(),
        albums = albums.map { it.toDomain() },
        appearsOn = appearsOn.map { it.toDomain() },
    )
}

@Keep
@Serializable
data class MusicPlaylistDto(
    @SerialName("id") val id: Long,
    @SerialName("name") val name: String,
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("duration") val duration: Double = 0.0,
    @SerialName("covers") val covers: List<ImageResourceDto> = emptyList(),
) {
    fun toDomain() = MusicPlaylist(
        id = id,
        name = name,
        trackCount = trackCount,
        durationSeconds = duration,
        covers = covers.map { it.toDomain() },
    )
}

@Keep
@Serializable
data class MusicPlaylistDetailDto(
    @SerialName("id") val id: Long,
    @SerialName("name") val name: String,
    @SerialName("track_count") val trackCount: Int = 0,
    @SerialName("duration") val duration: Double = 0.0,
    @SerialName("covers") val covers: List<ImageResourceDto> = emptyList(),
    @SerialName("tracks") val tracks: List<MusicTrackDto> = emptyList(),
) {
    fun toDomain() = MusicPlaylistDetail(
        playlist = MusicPlaylistDto(id, name, trackCount, duration, covers).toDomain(),
        items = tracks.map { MusicPlaylistItem(itemId = it.itemId ?: 0, track = it.toDomain()) },
    )
}

@Keep
@Serializable
data class LyricsLineDto(
    @SerialName("time") val time: Double = 0.0,
    @SerialName("text") val text: String = "",
)

@Keep
@Serializable
data class MusicLyricsDto(
    @SerialName("source") val source: String = "",
    @SerialName("synced") val synced: Boolean = false,
    @SerialName("lines") val lines: List<LyricsLineDto> = emptyList(),
) {
    fun toDomain() = MusicLyrics(
        source = source,
        synced = synced,
        lines = lines.map { LyricsLine(timeSeconds = it.time, text = it.text) },
    )
}

// GET /music/tracks/{id}/lyrics answers {"data": null} when a track has none,
// which the generic DataWrapper<T> can't decode.
@Keep
@Serializable
data class MusicLyricsResponse(
    @SerialName("data") val data: MusicLyricsDto? = null,
)

@Keep
@Serializable
data class CreateMusicPlaylistRequest(
    @SerialName("name") val name: String,
    @SerialName("track_ids") val trackIds: List<Long>,
)

@Keep
@Serializable
data class RenameMusicPlaylistRequest(
    @SerialName("name") val name: String,
)

@Keep
@Serializable
data class MusicPlaylistTracksRequest(
    @SerialName("track_ids") val trackIds: List<Long>,
)

@Keep
@Serializable
data class ReorderMusicPlaylistRequest(
    @SerialName("item_ids") val itemIds: List<Long>,
)
