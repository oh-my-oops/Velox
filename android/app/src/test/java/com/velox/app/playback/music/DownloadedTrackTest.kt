package com.velox.app.playback.music

import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.MusicReplayGain
import com.velox.app.domain.model.music.MusicTrack
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DownloadedTrackTest {
    @Test
    fun aTrackComesBackAsItWasSaved() {
        val track = MusicTrack(
            id = 7, title = "Night Drive", artistId = 3, artistName = "Test Artist", albumId = 2,
            albumTitle = "Velox Test Album", albumArtistName = "Test Artist", trackNumber = 3, discNumber = 1,
            durationSeconds = 180.5, container = "ogg", codec = "opus", sampleRate = 48000, bitDepth = 0,
            bitrate = 85_000, channels = 2,
            cover = ImageResource("/c.jpg", mapOf("300" to "/c-300.jpg"), "cover", "1:1", 500, 500, "LKO2"),
            replayGain = MusicReplayGain(-6.5f, 0.9f, -7f, 0.95f), playCount = 4,
        )
        // The play count belongs to the history list, not the download.
        assertEquals(track.copy(playCount = 0), track.toDownloadData().toDownloadedTrack())
    }

    @Test
    fun otherDataIsNoTrack() {
        assertNull("not json".toByteArray().toDownloadedTrack())
    }
}
