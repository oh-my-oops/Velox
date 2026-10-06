package com.velox.app.domain.model.music

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ReplayGainTest {
    private val rg = MusicReplayGain(trackGain = -7f, trackPeak = 0.5f, albumGain = -5f, albumPeak = 0.9f)

    @Test
    fun modes() {
        assertNull(replayGainFor(rg, albumNearby = true, AudioSettings(ReplayGainMode.Off)))
        assertNull(replayGainFor(null, albumNearby = true, AudioSettings(ReplayGainMode.Track)))
        assertEquals(AppliedGain(album = false, db = -7f), replayGainFor(rg, true, AudioSettings(ReplayGainMode.Track)))
        assertEquals(AppliedGain(album = true, db = -5f), replayGainFor(rg, false, AudioSettings(ReplayGainMode.Album)))
        // Auto: the album gain among the album's songs, the track gain alone.
        assertEquals(true, replayGainFor(rg, true, AudioSettings(ReplayGainMode.Auto))?.album)
        assertEquals(false, replayGainFor(rg, false, AudioSettings(ReplayGainMode.Auto))?.album)
    }

    @Test
    fun preampClippingAndLimit() {
        // -7 dB + 15 dB preamp would take a 0.5 peak past full scale: held at +6 dB.
        val loud = replayGainFor(rg, false, AudioSettings(ReplayGainMode.Track, preampDb = 15f))!!
        assertEquals(6.02f, loud.db, 0.01f)
        val clipping = replayGainFor(rg, false, AudioSettings(ReplayGainMode.Track, preampDb = 15f, preventClipping = false))!!
        assertEquals(8f, clipping.db, 0.001f)
        // Never more than +15 dB, and an unknown peak doesn't hold it back.
        val quiet = MusicReplayGain(trackGain = 30f, trackPeak = 0f, albumGain = 30f, albumPeak = 0f)
        assertEquals(15f, replayGainFor(quiet, false, AudioSettings(ReplayGainMode.Track))!!.db, 0.001f)
    }
}
