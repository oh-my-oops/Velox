package com.velox.app.playback.music

import android.media.MediaCodecList
import android.net.Uri
import androidx.annotation.OptIn
import androidx.core.os.bundleOf
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.MimeTypes
import androidx.media3.common.util.UnstableApi
import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.MusicTrack

// Media ids. Tracks queued from the app are "track:{id}". Browse items for
// Android Auto also name their album or playlist ("album:{id}/track:{id}"),
// so tapping one queues the whole album or playlist from that track.
internal object MusicMediaId {
    const val ROOT = "root"
    const val ALBUMS = "albums"
    const val ARTISTS = "artists"
    const val PLAYLISTS = "playlists"

    fun track(trackId: Long) = "track:$trackId"
    fun album(albumId: Long) = "album:$albumId"
    fun artist(artistId: Long) = "artist:$artistId"
    fun playlist(playlistId: Long) = "playlist:$playlistId"
    fun albumTrack(albumId: Long, trackId: Long) = "${album(albumId)}/track:$trackId"
    fun playlistItem(playlistId: Long, itemId: Long) = "${playlist(playlistId)}/item:$itemId"

    // "album:3/track:7" → ("album", 3, 7); "album:3" → ("album", 3, null).
    fun parse(mediaId: String): Parsed? {
        val parts = mediaId.split('/')
        val kind = parts[0].substringBefore(':', "")
        val id = parts[0].substringAfter(':', "").toLongOrNull() ?: return null
        return Parsed(kind, id, parts.getOrNull(1)?.substringAfter(':')?.toLongOrNull())
    }

    data class Parsed(val kind: String, val id: Long, val childId: Long?)
}

internal const val EXTRA_TRACK_ID = "velox.track_id"
internal const val EXTRA_ALBUM_ID = "velox.album_id"
internal const val EXTRA_ARTIST_ID = "velox.artist_id"

internal object MusicStream {
    // Containers ExoPlayer's default extractors read, as ffprobe names them.
    private val containers = setOf("mp3", "flac", "ogg", "wav", "aac", "mov,mp4,m4a,3gp,3g2,mj2", "matroska,webm")

    // MIME types the device has a decoder for.
    private val decoders: Set<String> by lazy {
        MediaCodecList(MediaCodecList.ALL_CODECS).codecInfos
            .filterNot { it.isEncoder }
            .flatMapTo(HashSet()) { info -> info.supportedTypes.map { it.lowercase() } }
    }

    // Whether this device plays the original file. When it can't (ALAC on
    // most phones, APE, WavPack, DSD, WMA, AIFF), the server sends a FLAC copy.
    fun canPlayOriginal(track: MusicTrack): Boolean {
        if (track.container !in containers) return false
        // ExoPlayer reads PCM in WAV itself, without a MediaCodec.
        if (track.codec.startsWith("pcm_")) return track.container == "wav"
        val mime = when (track.codec) {
            "mp3" -> MimeTypes.AUDIO_MPEG
            "aac" -> MimeTypes.AUDIO_AAC
            "flac" -> MimeTypes.AUDIO_FLAC
            "opus" -> MimeTypes.AUDIO_OPUS
            "vorbis" -> MimeTypes.AUDIO_VORBIS
            "alac" -> MimeTypes.AUDIO_ALAC
            else -> return false
        }
        return mime in decoders
    }

    // serverUrl is the API base, ending in "/api/".
    fun uri(serverUrl: String, track: MusicTrack): Uri {
        val base = "${serverUrl}music/tracks/${track.id}/stream"
        return Uri.parse(if (canPlayOriginal(track)) base else "$base?format=$FLAC")
    }

    const val FLAC = "flac"
}

// The largest cover variant up to 800px: sharp in the full-screen player and
// the notification without fetching an original scan.
internal fun ImageResource.artworkUrl(): String =
    srcset.entries
        .mapNotNull { (width, url) -> width.toIntOrNull()?.let { it to url } }
        .filter { it.first <= 800 }
        .maxByOrNull { it.first }
        ?.second
        ?: url

@OptIn(UnstableApi::class)
internal fun MusicTrack.toMediaItem(mediaId: String, uri: Uri): MediaItem =
    MediaItem.Builder()
        .setMediaId(mediaId)
        .setUri(uri)
        // A MediaItem sent by a controller reaches the session without its
        // URI; the session reads it back from the request metadata.
        .setRequestMetadata(MediaItem.RequestMetadata.Builder().setMediaUri(uri).build())
        .setMediaMetadata(
            MediaMetadata.Builder()
                .setTitle(title)
                .setArtist(artistName)
                .setAlbumTitle(albumTitle)
                .setAlbumArtist(albumArtistName)
                .setTrackNumber(trackNumber.takeIf { it > 0 })
                .setDiscNumber(discNumber.takeIf { it > 0 })
                .setDurationMs((durationSeconds * 1000).toLong())
                .setArtworkUri(cover?.let { Uri.parse(it.artworkUrl()) })
                .setIsBrowsable(false)
                .setIsPlayable(true)
                .setMediaType(MediaMetadata.MEDIA_TYPE_MUSIC)
                .setExtras(
                    bundleOf(
                        EXTRA_TRACK_ID to id,
                        EXTRA_ALBUM_ID to albumId,
                        EXTRA_ARTIST_ID to (artistId ?: 0L),
                    ),
                )
                .build(),
        )
        .build()
