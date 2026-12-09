package com.velox.app.playback.music

import android.content.Context
import android.os.Handler
import androidx.annotation.OptIn
import androidx.media3.common.C
import androidx.media3.common.Format
import androidx.media3.common.Player
import androidx.media3.common.Timeline
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.DefaultRenderersFactory
import androidx.media3.exoplayer.Renderer
import androidx.media3.exoplayer.audio.AudioRendererEventListener
import androidx.media3.exoplayer.audio.AudioSink
import androidx.media3.exoplayer.audio.DefaultAudioSink
import androidx.media3.exoplayer.audio.MediaCodecAudioRenderer
import androidx.media3.exoplayer.mediacodec.MediaCodecAdapter
import androidx.media3.exoplayer.mediacodec.MediaCodecSelector
import androidx.media3.exoplayer.source.MediaSource
import com.velox.app.domain.model.music.AudioSettings
import com.velox.app.domain.model.music.MusicReplayGain
import com.velox.app.domain.model.music.replayGainFor
import java.nio.ByteBuffer
import kotlin.math.pow

// MusicRenderersFactory builds the music player's audio path: the decoder,
// then MusicAudioProcessor, which the renderer tells which song it plays.
@OptIn(UnstableApi::class)
internal class MusicRenderersFactory(
    context: Context,
    private val processor: MusicAudioProcessor,
    private val replayGain: ReplayGainControl,
) : DefaultRenderersFactory(context) {

    override fun buildAudioSink(
        context: Context,
        enableFloatOutput: Boolean,
        enableAudioTrackPlaybackParams: Boolean,
    ): AudioSink = DefaultAudioSink.Builder(context)
        .setEnableFloatOutput(enableFloatOutput)
        .setEnableAudioTrackPlaybackParams(enableAudioTrackPlaybackParams)
        .setAudioProcessors(arrayOf(processor))
        .build()

    override fun buildAudioRenderers(
        context: Context,
        extensionRendererMode: Int,
        mediaCodecSelector: MediaCodecSelector,
        enableDecoderFallback: Boolean,
        audioSink: AudioSink,
        eventHandler: Handler,
        eventListener: AudioRendererEventListener,
        out: ArrayList<Renderer>,
    ) {
        out += MusicAudioRenderer(
            context, codecAdapterFactory, mediaCodecSelector, enableDecoderFallback,
            eventHandler, eventListener, audioSink, replayGain,
        )
    }
}

// MusicAudioRenderer sets the gain of each song right before its first audio
// goes through the processor. On the song change the player reports, the
// processor is already half a second into the next song (the sink buffers
// ahead), whose start would play with the previous song's gain.
@OptIn(UnstableApi::class)
internal class MusicAudioRenderer(
    context: Context,
    codecAdapterFactory: MediaCodecAdapter.Factory,
    mediaCodecSelector: MediaCodecSelector,
    enableDecoderFallback: Boolean,
    eventHandler: Handler?,
    eventListener: AudioRendererEventListener?,
    audioSink: AudioSink,
    private val replayGain: ReplayGainControl,
) : MediaCodecAudioRenderer(
    context, codecAdapterFactory, mediaCodecSelector, enableDecoderFallback, eventHandler, eventListener, audioSink,
) {
    // The stream whose gain the processor has. Reset where the renderer can
    // change streams without moving to a later one (seeks).
    private var gainStreamOffsetUs = C.TIME_UNSET

    override fun onStreamChanged(
        formats: Array<out Format>,
        startPositionUs: Long,
        offsetUs: Long,
        mediaPeriodId: MediaSource.MediaPeriodId,
    ) {
        super.onStreamChanged(formats, startPositionUs, offsetUs, mediaPeriodId)
        replayGain.addStream(offsetUs, timeline, mediaPeriodId.periodUid)
        if (offsetUs == gainStreamOffsetUs) gainStreamOffsetUs = C.TIME_UNSET
    }

    override fun onPositionReset(positionUs: Long, joining: Boolean, sampleStreamIsResetToKeyFrame: Boolean) {
        super.onPositionReset(positionUs, joining, sampleStreamIsResetToKeyFrame)
        gainStreamOffsetUs = C.TIME_UNSET
    }

    override fun processOutputBuffer(
        positionUs: Long,
        elapsedRealtimeUs: Long,
        codec: MediaCodecAdapter?,
        buffer: ByteBuffer?,
        bufferIndex: Int,
        bufferFlags: Int,
        sampleCount: Int,
        bufferPresentationTimeUs: Long,
        isDecodeOnlyBuffer: Boolean,
        isLastBuffer: Boolean,
        format: Format,
    ): Boolean {
        if (outputStreamOffsetUs != gainStreamOffsetUs) {
            gainStreamOffsetUs = outputStreamOffsetUs
            replayGain.startStream(gainStreamOffsetUs)
        }
        return super.processOutputBuffer(
            positionUs, elapsedRealtimeUs, codec, buffer, bufferIndex, bufferFlags, sampleCount,
            bufferPresentationTimeUs, isDecodeOnlyBuffer, isLastBuffer, format,
        )
    }
}

// ReplayGainControl knows which song each audio stream of the player is, and
// gives the processor the gain of the one going through it.
@OptIn(UnstableApi::class)
internal class ReplayGainControl(
    private val processor: MusicAudioProcessor,
    private val settings: () -> AudioSettings,
) {
    private class Stream(val replayGain: MusicReplayGain?, val albumNearby: Boolean)

    // By stream offset. Used on the playback thread only.
    private val streams = HashMap<Long, Stream>()

    @Volatile private var current: Stream? = null

    // Whether the queue plays shuffled, for what comes before and after a
    // song (auto mode). Set from the player's thread.
    @Volatile var shuffled = false

    fun addStream(offsetUs: Long, timeline: Timeline, periodUid: Any) {
        val windowIndex = timeline.getPeriodByUid(periodUid, Timeline.Period()).windowIndex
        val window = Timeline.Window()
        val item = timeline.getWindow(windowIndex, window).mediaItem
        val albumId = item.albumId()
        val albumNearby = albumId != 0L && listOf(
            timeline.getPreviousWindowIndex(windowIndex, Player.REPEAT_MODE_OFF, shuffled),
            timeline.getNextWindowIndex(windowIndex, Player.REPEAT_MODE_OFF, shuffled),
        ).any { it != C.INDEX_UNSET && timeline.getWindow(it, window).mediaItem.albumId() == albumId }
        streams[offsetUs] = Stream(item.mediaMetadata.extras?.replayGain(), albumNearby)
    }

    // The renderer moved on to the stream at offsetUs.
    fun startStream(offsetUs: Long) {
        current = streams[offsetUs]
        streams.keys.removeAll { it < offsetUs }
        apply()
    }

    // Applies the settings to the song going through the processor.
    fun apply() {
        val stream = current
        val gain = replayGainFor(stream?.replayGain, stream?.albumNearby ?: false, settings())
        processor.gain = gain?.let { 10f.pow(it.db / 20) } ?: 1f
    }
}
