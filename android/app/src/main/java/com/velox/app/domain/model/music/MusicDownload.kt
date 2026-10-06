package com.velox.app.domain.model.music

import com.velox.app.domain.model.ImageResource

// A song saved on this device, to play without the server.
data class MusicDownload(
    val track: MusicTrack,
    val state: MusicDownloadState,
    val percent: Float, // of the file; below 0 until its size is known
    val bytes: Long, // saved so far
)

enum class MusicDownloadState { Queued, Downloading, Done, Failed }

// The downloads of one album, as the Downloaded screen shows them.
data class DownloadedAlbum(
    val albumId: Long,
    val title: String,
    val artist: String,
    val cover: ImageResource?,
    val downloads: List<MusicDownload>, // in album order
)

fun List<MusicDownload>.byAlbum(): List<DownloadedAlbum> =
    groupBy { it.track.albumId }
        .map { (albumId, downloads) ->
            val first = downloads.first().track
            DownloadedAlbum(
                albumId = albumId,
                title = first.albumTitle,
                artist = first.albumArtistName.ifEmpty { first.artistName },
                cover = first.cover,
                downloads = downloads.sortedWith(compareBy({ it.track.discNumber }, { it.track.trackNumber }, { it.track.title })),
            )
        }
        .sortedWith(compareBy({ it.title.lowercase() }, { it.albumId }))

// Where a set of songs (an album, a playlist) stands, for its download button.
sealed interface DownloadStatus {
    // Some or all of the songs aren't on the device (or failed to download).
    data object None : DownloadStatus

    data class Downloading(val done: Int, val total: Int) : DownloadStatus

    data object Done : DownloadStatus
}

fun downloadStatus(trackIds: Collection<Long>, downloads: Map<Long, MusicDownload>): DownloadStatus {
    if (trackIds.isEmpty()) return DownloadStatus.None
    val states = trackIds.map { downloads[it]?.state }
    val done = states.count { it == MusicDownloadState.Done }
    return when {
        done == trackIds.size -> DownloadStatus.Done
        states.any { it == MusicDownloadState.Queued || it == MusicDownloadState.Downloading } ->
            DownloadStatus.Downloading(done, trackIds.size)
        else -> DownloadStatus.None
    }
}
