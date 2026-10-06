package com.velox.app.domain.model.music

import com.velox.app.domain.model.ImageResource

data class MusicArtist(
    val id: Long,
    val name: String,
    val overview: String,
    val albumCount: Int,
    val trackCount: Int,
    val image: ImageResource?,
)

data class MusicAlbum(
    val id: Long,
    val title: String,
    val artistId: Long?,
    val artistName: String,
    val year: Int,
    val genre: String,
    val trackCount: Int,
    val durationSeconds: Double,
    val cover: ImageResource?,
    val quality: MusicQuality? = null, // the best of its tracks
)

data class MusicTrack(
    val id: Long,
    val title: String,
    val artistId: Long?,
    val artistName: String,
    val albumId: Long,
    val albumTitle: String,
    val albumArtistName: String,
    val trackNumber: Int,
    val discNumber: Int,
    val durationSeconds: Double,
    val container: String,
    val codec: String,
    val sampleRate: Int,
    val bitDepth: Int,
    val bitrate: Long,
    val channels: Int,
    val cover: ImageResource?,
    val replayGain: MusicReplayGain?,
    val playCount: Int, // listening history lists only
    val createdAtMs: Long = 0, // when it joined the library; 0 when unknown
)

// Narrows album and song lists: lossless codecs, or Hi-Res (lossless above
// CD quality).
enum class MusicQuality { Lossless, HiRes }

data class MusicAlbumDetail(
    val album: MusicAlbum,
    val tracks: List<MusicTrack>,
)

data class MusicArtistDetail(
    val artist: MusicArtist,
    val albums: List<MusicAlbum>,
    val appearsOn: List<MusicAlbum>,
)

data class MusicPlaylist(
    val id: Long,
    val name: String,
    val trackCount: Int,
    val durationSeconds: Double,
    val covers: List<ImageResource>,
)

// One position in a playlist; itemId tells duplicates of a track apart.
data class MusicPlaylistItem(
    val itemId: Long,
    val track: MusicTrack,
)

data class MusicPlaylistDetail(
    val playlist: MusicPlaylist,
    val items: List<MusicPlaylistItem>,
)

data class MusicLyrics(
    val source: String, // "file" | "embedded" | "lrclib"
    val synced: Boolean,
    val lines: List<LyricsLine>,
)

data class LyricsLine(
    val timeSeconds: Double, // 0 when the lyrics aren't synced
    val text: String,
)
