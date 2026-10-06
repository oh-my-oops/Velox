package com.velox.app.presentation.ui.screens.music.components

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FormatInfoTest {

    @Test
    fun `audioFormat shows depth and rate for lossless, bitrate for lossy`() {
        assertEquals("FLAC · 24-bit / 96 kHz", audioFormat("flac", 24, 96_000, 3_000_000))
        assertEquals("FLAC · 16-bit / 44.1 kHz", audioFormat("flac", 16, 44_100, 900_000))
        assertEquals("PCM · 24-bit / 48 kHz", audioFormat("pcm_s24le", 24, 48_000, 0))
        assertEquals("MP3 · 320 kbps", audioFormat("mp3", 0, 44_100, 320_000))
        assertEquals("Opus", audioFormat("opus", 0, 48_000, 0))
        assertEquals("DSD128", audioFormat("dsd_lsbf_planar", 1, 705_600, 0))
    }

    @Test
    fun `hi-res means lossless above CD quality`() {
        assertTrue(isHiRes("flac", 24, 44_100))
        assertTrue(isHiRes("alac", 16, 96_000))
        assertTrue(isHiRes("dsd_lsbf_planar", 0, 352_800))
        assertFalse(isHiRes("flac", 16, 48_000))
        assertFalse(isHiRes("opus", 0, 96_000))
        assertTrue(isLossless("wavpack"))
        assertFalse(isLossless("aac"))
    }
}
