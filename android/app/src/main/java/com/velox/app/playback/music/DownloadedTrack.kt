package com.velox.app.playback.music

import androidx.annotation.Keep
import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.MusicReplayGain
import com.velox.app.domain.model.music.MusicTrack
import kotlinx.serialization.Serializable
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json

// A download keeps its song's details in the download request, so the
// Downloaded screen lists it without the server.
@Keep
@Serializable
internal data class DownloadedTrack(
    val id: Long,
    val title: String,
    val artistId: Long? = null,
    val artistName: String = "",
    val albumId: Long = 0,
    val albumTitle: String = "",
    val albumArtistName: String = "",
    val trackNumber: Int = 0,
    val discNumber: Int = 0,
    val durationSeconds: Double = 0.0,
    val container: String = "",
    val codec: String = "",
    val sampleRate: Int = 0,
    val bitDepth: Int = 0,
    val bitrate: Long = 0,
    val channels: Int = 0,
    val cover: DownloadedCover? = null,
    val replayGain: List<Float>? = null, // track gain, track peak, album gain, album peak
)

@Keep
@Serializable
internal data class DownloadedCover(
    val url: String,
    val srcset: Map<String, String> = emptyMap(),
    val type: String = "",
    val aspect: String = "",
    val width: Int? = null,
    val height: Int? = null,
    val blurhash: String? = null,
)

private val json = Json { ignoreUnknownKeys = true }

internal fun MusicTrack.toDownloadData(): ByteArray = json.encodeToString(
    DownloadedTrack(
        id = id,
        title = title,
        artistId = artistId,
        artistName = artistName,
        albumId = albumId,
        albumTitle = albumTitle,
        albumArtistName = albumArtistName,
        trackNumber = trackNumber,
        discNumber = discNumber,
        durationSeconds = durationSeconds,
        container = container,
        codec = codec,
        sampleRate = sampleRate,
        bitDepth = bitDepth,
        bitrate = bitrate,
        channels = channels,
        cover = cover?.let { DownloadedCover(it.url, it.srcset, it.type, it.aspect, it.width, it.height, it.blurhash) },
        replayGain = replayGain?.let { listOf(it.trackGain, it.trackPeak, it.albumGain, it.albumPeak) },
    ),
).toByteArray()

// Null when the data isn't a song's (or is from a version that can't be read).
internal fun ByteArray.toDownloadedTrack(): MusicTrack? {
    val t = runCatching { json.decodeFromString<DownloadedTrack>(decodeToString()) }.getOrNull() ?: return null
    return MusicTrack(
        id = t.id,
        title = t.title,
        artistId = t.artistId,
        artistName = t.artistName,
        albumId = t.albumId,
        albumTitle = t.albumTitle,
        albumArtistName = t.albumArtistName,
        trackNumber = t.trackNumber,
        discNumber = t.discNumber,
        durationSeconds = t.durationSeconds,
        container = t.container,
        codec = t.codec,
        sampleRate = t.sampleRate,
        bitDepth = t.bitDepth,
        bitrate = t.bitrate,
        channels = t.channels,
        cover = t.cover?.let { ImageResource(it.url, it.srcset, it.type, it.aspect, it.width, it.height, it.blurhash) },
        replayGain = t.replayGain?.takeIf { it.size == 4 }?.let { MusicReplayGain(it[0], it[1], it[2], it[3]) },
        playCount = 0,
    )
}
