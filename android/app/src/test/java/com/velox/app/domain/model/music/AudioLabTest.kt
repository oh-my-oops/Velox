package com.velox.app.domain.model.music

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class AudioLabTest {
    private fun gainAt(filter: EqFilter, freq: Float): Float = Equalizer.response(listOf(filter), listOf(freq))[0]

    @Test
    fun filtersReachTheirGain() {
        // A peak at its centre, a shelf halfway at its corner.
        assertEquals(6f, gainAt(EqFilter(EqFilterType.Peaking, 1000f, 6f, 1.41f), 1000f), 0.01f)
        assertEquals(3f, gainAt(EqFilter(EqFilterType.LowShelf, 105f, 6f, 0.7f), 105f), 0.01f)
        assertEquals(-2f, gainAt(EqFilter(EqFilterType.HighShelf, 10_000f, -4f, 0.7f), 10_000f), 0.01f)
        assertTrue(gainAt(EqFilter(EqFilterType.LowShelf, 105f, 6f, 0.7f), 20f) > 5.5f)
    }

    @Test
    fun bandsAtNyquistPassTheSoundUnchanged() {
        // A 22.05 kHz file ends at 11 kHz: its 16 kHz band would be unstable.
        val identity = Biquad(1.0, 0.0, 0.0, 0.0, 0.0)
        val band = EqFilter(EqFilterType.Peaking, 16_000f, 6f, 1.41f)
        assertEquals(identity, band.biquad(22_050))
        assertEquals(identity, EqFilter(EqFilterType.HighShelf, 10_805f, -4f, 0.7f).biquad(22_050))
        // At 48 kHz the same band is a normal filter.
        assertEquals(6f, Equalizer.response(listOf(band), listOf(16_000f), 48_000)[0], 0.01f)
    }

    @Test
    fun headroomKeepsBoostsFromClipping() {
        val boosted = Equalizer.FLAT.mapIndexed { i, gain -> if (Equalizer.BANDS[i] == 1000f) 6f else gain }
        assertEquals(-6f, Equalizer.headroom(Equalizer.bandFilters(boosted)), 0.05f)
        val cut = Equalizer.FLAT.map { -3f }
        assertEquals(0f, Equalizer.headroom(Equalizer.bandFilters(cut)))
    }

    @Test
    fun effectsFollowTheSettings() {
        assertEquals(AudioEffects(), AudioLab().effects())
        // Flat bands change nothing, so they cost nothing.
        assertEquals(AudioEffects(), AudioLab(eq = true).effects())

        val bands = Equalizer.FLAT.mapIndexed { i, gain -> if (i == 5) 6f else gain }
        val eq = AudioLab(eq = true, bands = bands).effects()
        assertEquals(Equalizer.BANDS.size, eq.filters.size)
        assertEquals(-6f, eq.preampDb, 0.05f)

        // Off, the equalizer keeps its bands but plays none; the rest still apply.
        val off = AudioLab(eq = false, bands = bands, crossfeed = CrossfeedLevel.Medium, balance = -0.5f, mono = true).effects()
        assertEquals(AudioEffects(crossfeed = CrossfeedLevel.Medium, mono = true, balance = -0.5f), off)

        val profile = HeadphoneEq("HD 650", "oratory1990", "oratory1990/over-ear/HD 650", -6.6f, listOf(
            EqFilter(EqFilterType.LowShelf, 105f, 6.5f, 0.7f),
        ))
        assertEquals(AudioEffects(), AudioLab(eq = true, eqMode = EqMode.Headphone).effects())
        val headphone = AudioLab(eq = true, eqMode = EqMode.Headphone, bands = bands, headphone = profile).effects()
        assertEquals(AudioEffects(preampDb = -6.6f, filters = profile.filters), headphone)
    }
}
