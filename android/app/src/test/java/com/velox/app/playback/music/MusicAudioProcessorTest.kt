package com.velox.app.playback.music

import androidx.media3.common.C
import androidx.media3.common.audio.AudioProcessor
import com.velox.app.domain.model.music.AudioEffects
import com.velox.app.domain.model.music.CrossfeedLevel
import com.velox.app.domain.model.music.EqFilter
import com.velox.app.domain.model.music.EqFilterType
import com.velox.app.domain.model.music.Equalizer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.math.PI
import kotlin.math.log10
import kotlin.math.roundToInt
import kotlin.math.sin
import kotlin.math.sqrt

class MusicAudioProcessorTest {
    private fun process(processor: MusicAudioProcessor, samples: ShortArray): ShortArray {
        val input = ByteBuffer.allocateDirect(samples.size * 2).order(ByteOrder.nativeOrder())
        samples.forEach { input.putShort(it) }
        input.flip()
        processor.queueInput(input)
        val output = processor.output
        return ShortArray(output.remaining() / 2) { output.getShort() }
    }

    private fun configured(effects: AudioEffects = AudioEffects()): MusicAudioProcessor = MusicAudioProcessor().apply {
        this.effects = effects
        configure(AudioProcessor.AudioFormat(RATE, 2, C.ENCODING_PCM_16BIT))
        flush()
    }

    // A second of stereo sine at freq, with the amplitude of each side.
    private fun sine(freq: Double, left: Double, right: Double): ShortArray = ShortArray(RATE * 2) { i ->
        val wave = sin(2 * PI * freq * (i / 2) / RATE)
        ((if (i % 2 == 0) left else right) * wave).roundToInt().toShort()
    }

    // The level of one side (0 = left) against a sine of AMPLITUDE, in dB,
    // once filters and easing have settled (after a quarter second).
    private fun levelDb(samples: ShortArray, channel: Int): Double {
        var sum = 0.0
        var count = 0
        for (frame in RATE / 4 until samples.size / 2) {
            val v = samples[frame * 2 + channel].toDouble()
            sum += v * v
            count++
        }
        return 20 * log10(sqrt(sum / count) / (AMPLITUDE / sqrt(2.0)))
    }

    @Test
    fun unityGainKeepsTheSamples() {
        val samples = ShortArray(960) { (it * 67 - 32_000).toShort() }
        assertEquals(samples.toList(), process(configured(), samples).toList())
    }

    @Test
    fun gainEasesInAndClips() {
        val processor = configured()
        processor.gain = 2f
        // 200 ms of stereo: well past the 10 ms easing.
        val out = process(processor, ShortArray(19_200) { 1_000 })
        assertEquals(1_000f, out[0].toFloat(), 5f) // a click-free start
        assertEquals(2_000, out.last().toInt())
        processor.gain = 4f
        assertEquals(32_767, process(processor, ShortArray(4_800) { 20_000 }).last().toInt())
    }

    @Test
    fun monoSongsComeOutStereo() {
        val processor = MusicAudioProcessor()
        val output = processor.configure(AudioProcessor.AudioFormat(RATE, 1, C.ENCODING_PCM_16BIT))
        processor.flush()
        assertEquals(2, output.channelCount)
        assertEquals(listOf<Short>(100, 100, -200, -200), process(processor, shortArrayOf(100, -200)).toList())
    }

    @Test
    fun equalizerFollowsItsCurve() {
        val filters = listOf(EqFilter(EqFilterType.Peaking, 1000f, 6f, 1.41f), EqFilter(EqFilterType.LowShelf, 105f, -4f, 0.7f))
        val processor = configured(AudioEffects(preampDb = -1f, filters = filters))
        for (freq in listOf(1000f, 100f, 5000f)) {
            val expected = Equalizer.response(filters, listOf(freq))[0] - 1f
            val out = process(processor, sine(freq.toDouble(), AMPLITUDE, AMPLITUDE))
            assertEquals("$freq Hz", expected.toDouble(), levelDb(out, 0), 0.05)
            assertEquals("$freq Hz", expected.toDouble(), levelDb(out, 1), 0.05)
        }
    }

    @Test
    fun crossfeedSendsTheLowsAcross() {
        val processor = configured(AudioEffects(crossfeed = CrossfeedLevel.Medium))
        // Centred lows keep their level...
        val centred = process(processor, sine(30.0, AMPLITUDE, AMPLITUDE))
        assertEquals(0.0, levelDb(centred, 0), 0.1)
        assertEquals(0.0, levelDb(centred, 1), 0.1)
        // ...lows on one side reach the other ear 6 dB down (the feed level)...
        val left = process(processor, sine(30.0, AMPLITUDE, 0.0))
        assertEquals(-3.53, levelDb(left, 0), 0.1)
        assertEquals(-9.53, levelDb(left, 1), 0.1)
        // ...and highs hardly.
        assertTrue(levelDb(process(processor, sine(10_000.0, AMPLITUDE, 0.0)), 1) < -25)
    }

    @Test
    fun monoAndBalance() {
        val mono = process(configured(AudioEffects(mono = true)), sine(1000.0, AMPLITUDE, 0.0))
        assertEquals(-6.02, levelDb(mono, 0), 0.05)
        assertEquals(-6.02, levelDb(mono, 1), 0.05)

        val right = process(configured(AudioEffects(balance = 0.5f)), sine(1000.0, AMPLITUDE, AMPLITUDE))
        assertEquals(-6.02, levelDb(right, 0), 0.05)
        assertEquals(0.0, levelDb(right, 1), 0.05)

        val leftOnly = process(configured(AudioEffects(balance = -1f)), sine(1000.0, AMPLITUDE, AMPLITUDE))
        assertTrue(levelDb(leftOnly, 1) < -90)
    }

    private companion object {
        const val RATE = 48_000
        const val AMPLITUDE = 8_000.0
    }
}
