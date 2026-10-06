package com.velox.app.playback.music

import androidx.annotation.OptIn
import androidx.media3.common.C
import androidx.media3.common.audio.AudioProcessor
import androidx.media3.common.audio.BaseAudioProcessor
import androidx.media3.common.util.UnstableApi
import com.velox.app.domain.model.music.AudioEffects
import com.velox.app.domain.model.music.Biquad
import com.velox.app.domain.model.music.CrossfeedLevel
import com.velox.app.domain.model.music.biquad
import java.nio.ByteBuffer
import kotlin.math.PI
import kotlin.math.abs
import kotlin.math.exp
import kotlin.math.log10
import kotlin.math.pow
import kotlin.math.roundToInt

// MusicAudioProcessor changes the sound of the music player: its volume
// (ReplayGain), then the Audio Lab effects: equalizer, crossfeed, mono and
// balance. It works in floating point and hands 16-bit PCM on, which the
// speed changer after it needs. A mono song comes out as stereo, so balance
// applies to it; songs with more channels get the equalizer only. With no
// change, a 16-bit stream goes through unchanged.
@OptIn(UnstableApi::class)
class MusicAudioProcessor : BaseAudioProcessor() {
    // Linear; set from any thread. The audio eases toward it over a few
    // milliseconds, so a change in the middle of a song doesn't click.
    @Volatile var gain = 1f

    // Set from any thread; used from the next buffer on.
    @Volatile var effects = AudioEffects()

    private var easing = 1f
    private var current = 1f // the gain with the equalizer's preamp
    private var monoMix = 0f // 0 = stereo, 1 = mono
    private var leftGain = 1f
    private var rightGain = 1f

    // The effects the filters below were made for; null after a flush.
    private var applied: AudioEffects? = null
    private var filters = emptyArray<Biquad>()
    private var filterState = DoubleArray(0) // z1, z2 per channel and filter
    private var crossfeed: Crossfeed? = null
    private var frame = DoubleArray(2)

    override fun onConfigure(inputAudioFormat: AudioProcessor.AudioFormat): AudioProcessor.AudioFormat {
        val encoding = inputAudioFormat.encoding
        if (encoding != C.ENCODING_PCM_16BIT && encoding != C.ENCODING_PCM_FLOAT) {
            throw AudioProcessor.UnhandledAudioFormatException(inputAudioFormat)
        }
        easing = 1 - exp(-1 / (EASE_SECONDS * inputAudioFormat.sampleRate))
        val channels = if (inputAudioFormat.channelCount == 1) 2 else inputAudioFormat.channelCount
        return AudioProcessor.AudioFormat(inputAudioFormat.sampleRate, channels, C.ENCODING_PCM_16BIT)
    }

    override fun queueInput(inputBuffer: ByteBuffer) {
        val float = inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT
        val channels = inputAudioFormat.channelCount
        val outChannels = outputAudioFormat.channelCount
        val frames = inputBuffer.remaining() / ((if (float) 4 else 2) * channels)
        val output = replaceOutputBuffer(frames * outChannels * 2)
        val fx = effects
        if (fx !== applied) prepare(fx)
        val targetGain = gain * 10f.pow(fx.preampDb / 20)
        val targetMono = if (fx.mono) 1f else 0f
        val targetLeft = if (fx.balance > 0) 1 - fx.balance else 1f
        val targetRight = if (fx.balance < 0) 1 + fx.balance else 1f
        repeat(frames) {
            current = ease(current, targetGain)
            repeat(channels) { ch ->
                val sample = if (float) inputBuffer.getFloat() * 32768.0 else inputBuffer.getShort().toDouble()
                frame[ch] = filter(ch, sample * current)
            }
            if (outChannels == 2) {
                if (channels == 1) frame[1] = frame[0]
                crossfeed?.process(frame)
                monoMix = ease(monoMix, targetMono)
                leftGain = ease(leftGain, targetLeft)
                rightGain = ease(rightGain, targetRight)
                val mid = (frame[0] + frame[1]) / 2
                frame[0] = (frame[0] + (mid - frame[0]) * monoMix) * leftGain
                frame[1] = (frame[1] + (mid - frame[1]) * monoMix) * rightGain
            }
            repeat(outChannels) { ch ->
                output.putShort(frame[ch].roundToInt().coerceIn(-32768, 32767).toShort())
            }
        }
        output.flip()
    }

    // Makes the filters for fx. A slider only changes their settings, so the
    // audio running through them is kept; other changes start them afresh.
    private fun prepare(fx: AudioEffects) {
        val last = applied
        val rate = inputAudioFormat.sampleRate
        val channels = inputAudioFormat.channelCount
        filters = Array(fx.filters.size) { fx.filters[it].biquad(rate) }
        if (last == null || last.filters.map { it.type } != fx.filters.map { it.type }) {
            filterState = DoubleArray(channels * filters.size * 2)
        }
        if (last == null || last.crossfeed != fx.crossfeed) {
            crossfeed = if (fx.crossfeed == CrossfeedLevel.Off) null else Crossfeed(fx.crossfeed, rate)
        }
        if (last == null) frame = DoubleArray(maxOf(channels, 2))
        applied = fx
    }

    // The filters one after another (biquads, transposed direct form II).
    private fun filter(channel: Int, input: Double): Double {
        var x = input
        var s = channel * filters.size * 2
        for (f in filters) {
            val y = f.b0 * x + filterState[s]
            filterState[s] = f.b1 * x - f.a1 * y + filterState[s + 1]
            filterState[s + 1] = f.b2 * x - f.a2 * y
            x = y
            s += 2
        }
        return x
    }

    private fun ease(value: Float, target: Float): Float {
        val next = value + (target - value) * easing
        return if (abs(target - next) < 1e-4f) target else next
    }

    // A seek or a new format: the audio before has nothing to do with what
    // comes next.
    override fun onFlush() {
        applied = null
    }

    override fun onReset() {
        val fx = effects
        current = gain * 10f.pow(fx.preampDb / 20)
        monoMix = if (fx.mono) 1f else 0f
        leftGain = if (fx.balance > 0) 1 - fx.balance else 1f
        rightGain = if (fx.balance < 0) 1 + fx.balance else 1f
    }

    private companion object {
        const val EASE_SECONDS = 0.01f
    }
}

// Crossfeed is bs2b's (Bauer stereophonic-to-binaural): each ear also hears
// the other channel's lows, a little later, as from speakers across a room.
// Without it a hard-panned instrument sounds only in one ear, which tires on
// headphones. Centred lows keep their level.
private class Crossfeed(level: CrossfeedLevel, sampleRate: Int) {
    private val loA: Double
    private val loB: Double
    private val hiA0: Double
    private val hiA1: Double
    private val hiB1: Double
    private var loLeft = 0.0
    private var loRight = 0.0
    private var hiLeft = 0.0
    private var hiRight = 0.0
    private var lastLeft = 0.0
    private var lastRight = 0.0

    init {
        val gbLo = level.feedDb * -5 / 6 - 3
        val gbHi = level.feedDb / 6 - 3
        val gLo = 10.0.pow(gbLo / 20)
        val gHi = 1 - 10.0.pow(gbHi / 20)
        val fcHi = level.cutHz * 2.0.pow((gbLo - 20 * log10(gHi)) / 12)
        val xLo = exp(-2 * PI * level.cutHz / sampleRate)
        val xHi = exp(-2 * PI * fcHi / sampleRate)
        val gain = 1 / (1 - gHi + gLo)
        // The other ear's channel, low-passed...
        loA = gLo * (1 - xLo) * gain
        loB = xLo
        // ...and the same ear's, its highs lifted a little.
        hiA0 = (1 - gHi * (1 - xHi)) * gain
        hiA1 = -xHi * gain
        hiB1 = xHi
    }

    fun process(frame: DoubleArray) {
        val left = frame[0]
        val right = frame[1]
        loLeft = loA * left + loB * loLeft
        loRight = loA * right + loB * loRight
        hiLeft = hiA0 * left + hiA1 * lastLeft + hiB1 * hiLeft
        hiRight = hiA0 * right + hiA1 * lastRight + hiB1 * hiRight
        lastLeft = left
        lastRight = right
        frame[0] = hiLeft + loRight
        frame[1] = hiRight + loLeft
    }
}
