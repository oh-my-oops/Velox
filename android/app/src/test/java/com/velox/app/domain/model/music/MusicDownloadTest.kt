package com.velox.app.domain.model.music

import org.junit.Assert.assertEquals
import org.junit.Test

class MusicDownloadTest {
    private fun track(id: Long, albumId: Long, album: String, number: Int, disc: Int = 1) = MusicTrack(
        id = id, title = "Song $id", artistId = 1, artistName = "Artist", albumId = albumId, albumTitle = album,
        albumArtistName = "", trackNumber = number, discNumber = disc, durationSeconds = 180.0, container = "flac",
        codec = "flac", sampleRate = 44100, bitDepth = 16, bitrate = 900_000, channels = 2, cover = null,
        replayGain = null, playCount = 0,
    )

    private fun download(track: MusicTrack, state: MusicDownloadState = MusicDownloadState.Done) =
        MusicDownload(track, state, percent = 100f, bytes = 1)

    @Test
    fun downloadsGroupByAlbumInAlbumOrder() {
        val albums = listOf(
            download(track(1, 2, "beta", 2)),
            download(track(2, 1, "Alpha", 1, disc = 2)),
            download(track(3, 2, "beta", 1)),
            download(track(4, 1, "Alpha", 3, disc = 1)),
        ).byAlbum()
        assertEquals(listOf("Alpha", "beta"), albums.map { it.title })
        assertEquals(listOf(4L, 2L), albums[0].downloads.map { it.track.id })
        assertEquals(listOf(3L, 1L), albums[1].downloads.map { it.track.id })
        // Without an album artist, the track's artist stands in.
        assertEquals("Artist", albums[0].artist)
    }

    @Test
    fun statusOfASetOfSongs() {
        val a = track(1, 1, "A", 1)
        val b = track(2, 1, "A", 2)
        val done = mapOf(1L to download(a), 2L to download(b))
        assertEquals(DownloadStatus.Done, downloadStatus(listOf(1, 2), done))
        val partly = mapOf(1L to download(a))
        assertEquals(DownloadStatus.None, downloadStatus(listOf(1, 2), partly))
        val going = mapOf(1L to download(a), 2L to download(b, MusicDownloadState.Downloading))
        assertEquals(DownloadStatus.Downloading(done = 1, total = 2), downloadStatus(listOf(1, 2), going))
        val failed = mapOf(1L to download(a), 2L to download(b, MusicDownloadState.Failed))
        assertEquals(DownloadStatus.None, downloadStatus(listOf(1, 2), failed))
        assertEquals(DownloadStatus.None, downloadStatus(emptyList(), done))
    }
}
