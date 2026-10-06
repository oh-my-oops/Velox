package com.velox.app.playback.music

import org.junit.Assert.assertEquals
import org.junit.Test

class CrossfaderTest {
    @Test
    fun crossfadeFollowsTheSetting() {
        assertEquals(6_000L, crossfadeMs(6, durationMs = 180_000, nextDurationMs = 200_000, sameAlbum = false))
        assertEquals(0L, crossfadeMs(0, durationMs = 180_000, nextDurationMs = 200_000, sameAlbum = false))
    }

    @Test
    fun albumTracksFollowOneAnotherAsTheyAre() {
        assertEquals(0L, crossfadeMs(12, durationMs = 180_000, nextDurationMs = 200_000, sameAlbum = true))
    }

    @Test
    fun shortTracksFadeForHalfTheirLength() {
        assertEquals(5_000L, crossfadeMs(12, durationMs = 10_000, nextDurationMs = 200_000, sameAlbum = false))
        assertEquals(4_000L, crossfadeMs(12, durationMs = 180_000, nextDurationMs = 8_000, sameAlbum = false))
        // The next track's length unknown: no crossfade.
        assertEquals(0L, crossfadeMs(12, durationMs = 180_000, nextDurationMs = 0, sameAlbum = false))
    }
}
