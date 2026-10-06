package com.velox.app.domain.model.music

import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.log10
import kotlin.math.pow
import kotlin.math.sin
import kotlin.math.sqrt

enum class EqFilterType { Peaking, LowShelf, HighShelf }

// One band of a parametric equalizer.
data class EqFilter(val type: EqFilterType, val freq: Float, val gain: Float, val q: Float)

// A headphone model with an EQ profile (AutoEq). A model measured by several
// sources is listed once per source.
data class Headphone(val name: String, val source: String, val rig: String?, val path: String)

data class HeadphoneProfile(val name: String, val preamp: Float, val filters: List<EqFilter>)

// The AutoEq profile of the headphones in use.
data class HeadphoneEq(
    val name: String,
    val source: String,
    val path: String,
    val preamp: Float, // dB; keeps the boosts from clipping
    val filters: List<EqFilter>,
)

enum class EqMode { Bands, Headphone }

// The crossfeed presets of bs2b (Bauer stereophonic-to-binaural): cut
// frequency (Hz) and feed level (dB; higher feeds less to the other ear).
// The web player uses the same.
enum class CrossfeedLevel(val cutHz: Double, val feedDb: Double) {
    Off(0.0, 0.0),
    Light(650.0, 9.5), // Jan Meier
    Medium(700.0, 6.0), // Chu Moy
    Strong(700.0, 4.5), // bs2b default
}

// The sound settings of one output (the speaker, wired headphones, each USB
// or Bluetooth device): each sounds different, so each has its own.
data class AudioLab(
    val eq: Boolean = false,
    val eqMode: EqMode = EqMode.Bands,
    val bands: List<Float> = Equalizer.FLAT, // dB, one per Equalizer.BANDS
    val headphone: HeadphoneEq? = null,
    val crossfeed: CrossfeedLevel = CrossfeedLevel.Off,
    val balance: Float = 0f, // -1 (left only) to 1 (right only)
    val mono: Boolean = false,
) {
    // What the equalizer plays: the bands or the headphone profile, with the
    // preamp that keeps its boosts from clipping.
    fun eqSettings(): EqSettings = when {
        eqMode == EqMode.Headphone -> headphone?.let { EqSettings(it.preamp, it.filters) } ?: EqSettings.NONE
        bands.all { it == 0f } -> EqSettings.NONE
        else -> Equalizer.bandFilters(bands).let { EqSettings(Equalizer.headroom(it), it) }
    }

    fun effects(): AudioEffects {
        val eq = if (eq) eqSettings() else EqSettings.NONE
        return AudioEffects(eq.preampDb, eq.filters, crossfeed, mono, balance)
    }
}

data class EqSettings(val preampDb: Float, val filters: List<EqFilter>) {
    companion object {
        val NONE = EqSettings(0f, emptyList())
    }
}

// The processing after each song's ReplayGain: equalizer, crossfeed, then
// mono and balance.
data class AudioEffects(
    val preampDb: Float = 0f,
    val filters: List<EqFilter> = emptyList(),
    val crossfeed: CrossfeedLevel = CrossfeedLevel.Off,
    val mono: Boolean = false,
    val balance: Float = 0f,
)

object Equalizer {
    // The bands of the graphic equalizer (Hz), an octave apart.
    val BANDS = listOf(31f, 62f, 125f, 250f, 500f, 1000f, 2000f, 4000f, 8000f, 16000f)
    const val MAX_BAND_DB = 12f

    // About an octave wide, so neighbouring bands blend into a smooth curve.
    private const val BAND_Q = 1.41f
    val FLAT: List<Float> = List(BANDS.size) { 0f }

    // Where the response curve is drawn and its peak looked for: 20 Hz–20 kHz,
    // evenly on a log scale.
    val CURVE_FREQS: List<Float> = List(121) { i -> 20f * 1000f.pow(i / 120f) }

    fun bandFilters(gains: List<Float>): List<EqFilter> =
        BANDS.mapIndexed { i, freq -> EqFilter(EqFilterType.Peaking, freq, gains.getOrElse(i) { 0f }, BAND_Q) }

    // The gain (dB) of the filters together at each of freqs.
    fun response(filters: List<EqFilter>, freqs: List<Float>, sampleRate: Int = 48_000): List<Float> {
        val coefficients = filters.map { it.biquad(sampleRate) }
        return freqs.map { freq -> coefficients.sumOf { it.magnitudeDb(freq, sampleRate) }.toFloat() }
    }

    // The preamp (dB) that keeps the biggest boost of the filters from clipping.
    fun headroom(filters: List<EqFilter>): Float {
        val peak = response(filters, CURVE_FREQS).max()
        return if (peak > 0) -peak else 0f
    }
}

// Coefficients of a biquad filter, divided by a0.
data class Biquad(val b0: Double, val b1: Double, val b2: Double, val a1: Double, val a2: Double) {
    fun magnitudeDb(freq: Float, sampleRate: Int): Double {
        val w = 2 * PI * freq / sampleRate
        val c1 = cos(w)
        val s1 = sin(w)
        val c2 = cos(2 * w)
        val s2 = sin(2 * w)
        val nr = b0 + b1 * c1 + b2 * c2
        val ni = b1 * s1 + b2 * s2
        val dr = 1 + a1 * c1 + a2 * c2
        val di = a1 * s1 + a2 * s2
        return 10 * log10((nr * nr + ni * ni) / (dr * dr + di * di))
    }
}

// The filter's coefficients by Robert Bristow-Johnson's Audio EQ Cookbook,
// which the web player's Web Audio follows too.
fun EqFilter.biquad(sampleRate: Int): Biquad {
    // At Nyquist and above the filter is unstable, and the file has no sound
    // up there anyway (a 16 kHz band on a 22.05 kHz file): pass it unchanged.
    if (freq >= sampleRate * 0.49) return Biquad(1.0, 0.0, 0.0, 0.0, 0.0)
    val a = 10.0.pow(gain / 40.0)
    val w0 = 2 * PI * freq / sampleRate
    val cos = cos(w0)
    val alpha = sin(w0) / (2 * q)
    val s = 2 * sqrt(a) * alpha
    val (b, den) = when (type) {
        EqFilterType.Peaking -> doubleArrayOf(1 + alpha * a, -2 * cos, 1 - alpha * a) to
            doubleArrayOf(1 + alpha / a, -2 * cos, 1 - alpha / a)
        EqFilterType.LowShelf -> doubleArrayOf(
            a * (a + 1 - (a - 1) * cos + s),
            2 * a * (a - 1 - (a + 1) * cos),
            a * (a + 1 - (a - 1) * cos - s),
        ) to doubleArrayOf(a + 1 + (a - 1) * cos + s, -2 * (a - 1 + (a + 1) * cos), a + 1 + (a - 1) * cos - s)
        EqFilterType.HighShelf -> doubleArrayOf(
            a * (a + 1 + (a - 1) * cos + s),
            -2 * a * (a - 1 + (a + 1) * cos),
            a * (a + 1 + (a - 1) * cos - s),
        ) to doubleArrayOf(a + 1 - (a - 1) * cos + s, 2 * (a - 1 - (a + 1) * cos), a + 1 - (a - 1) * cos - s)
    }
    return Biquad(b[0] / den[0], b[1] / den[0], b[2] / den[0], den[1] / den[0], den[2] / den[0])
}
