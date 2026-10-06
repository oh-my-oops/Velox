package com.velox.app.playback.music

import android.os.SystemClock
import androidx.annotation.OptIn
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.ExoPlayer
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.CoroutineStart
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.launch
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin

// One of the two music players: an ExoPlayer with its own sound path.
internal class MusicDeck(
    val exo: ExoPlayer,
    val player: MusicPlayer,
    val processor: MusicAudioProcessor,
    val replayGain: ReplayGainControl,
) {
    var level = 1f // its share of the volume during a crossfade
}

// How long a track and the next overlap, one fading into the other (ms): the
// setting, but at most half of either track. 0 when they follow one another
// as they are, as tracks of one album do: a live or classical album runs on.
internal fun crossfadeMs(seconds: Int, durationMs: Long, nextDurationMs: Long, sameAlbum: Boolean): Long =
    if (sameAlbum) 0 else minOf(seconds * 1000L, durationMs / 2, nextDurationMs / 2).coerceAtLeast(0)

// Crossfader plays the queue on one deck, the session's player. When a track
// is about to end by itself, the other deck takes over the queue at the next
// track and fades in as the first fades out, and the session moves to it at
// once: a pause or skip then acts on the track coming in, and ends the
// crossfade. Each track plays on one deck from start to end.
@OptIn(UnstableApi::class)
internal class Crossfader(
    private val decks: List<MusicDeck>,
    private val scope: CoroutineScope,
    private val seconds: () -> Int,
    private val onSwitch: (from: MusicDeck, to: MusicDeck) -> Unit,
) {
    var current = decks.first()
        private set

    // The sleep timer's volume, over the crossfade's.
    var volume = 1f
        set(value) {
            field = value
            applyVolume()
        }

    private class Fade(val from: MusicDeck, val to: MusicDeck, val job: Job)

    private var fade: Fade? = null
    private val playing = MutableStateFlow(false)

    private val playingListener = object : Player.Listener {
        override fun onIsPlayingChanged(isPlaying: Boolean) {
            playing.value = isPlaying
        }
    }

    // A pause, seek or new queue on the deck fading in, or a call taking the
    // audio focus from it.
    private val interruption = object : Player.Listener {
        override fun onPlayWhenReadyChanged(playWhenReady: Boolean, reason: Int) {
            if (!playWhenReady) finish()
        }

        override fun onPositionDiscontinuity(oldPosition: Player.PositionInfo, newPosition: Player.PositionInfo, reason: Int) {
            if (reason == Player.DISCONTINUITY_REASON_SEEK || reason == Player.DISCONTINUITY_REASON_REMOVE) finish()
        }

        override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
            if (reason == Player.MEDIA_ITEM_TRANSITION_REASON_PLAYLIST_CHANGED) finish()
        }

        override fun onPlaybackStateChanged(playbackState: Int) {
            if (playbackState == Player.STATE_IDLE) finish()
        }

        override fun onPlaybackSuppressionReasonChanged(playbackSuppressionReason: Int) {
            if (playbackSuppressionReason != Player.PLAYBACK_SUPPRESSION_REASON_NONE) finish()
        }
    }

    init {
        current.exo.addListener(playingListener)
        // Watches for the end of the track while one plays.
        scope.launch {
            playing.collectLatest { isPlaying ->
                while (isPlaying) {
                    startIfEnding()
                    delay(POLL_MS)
                }
            }
        }
    }

    fun release() {
        finish()
        decks.forEach { it.player.release() }
    }

    private fun startIfEnding() {
        val exo = current.exo
        if (fade != null || !exo.isPlaying) return
        // The sleep timer stops after this track, or the track repeats.
        if (exo.pauseAtEndOfMediaItems || exo.repeatMode == Player.REPEAT_MODE_ONE) return
        val next = exo.nextMediaItemIndex
        val item = exo.currentMediaItem
        if (next == C.INDEX_UNSET || item == null || exo.duration == C.TIME_UNSET) return
        val upcoming = exo.getMediaItemAt(next)
        val length = crossfadeMs(seconds(), exo.duration, upcoming.mediaMetadata.durationMs ?: 0, item.albumId() == upcoming.albumId())
        val left = exo.duration - exo.currentPosition
        if (left in 1..length) start(next, left)
    }

    private fun start(next: Int, fadeMs: Long) {
        val from = current
        val to = decks.first { it !== from }
        // The deck coming in takes the audio focus; the one going out mustn't
        // pause for losing it, nor move on past its track.
        from.exo.setAudioAttributes(from.exo.audioAttributes, false)
        from.exo.pauseAtEndOfMediaItems = true
        to.player.takeQueue(from.player, next)
        to.exo.setAudioAttributes(to.exo.audioAttributes, true)
        to.level = 0f
        applyVolume()
        to.exo.prepare()
        to.exo.play()
        to.exo.addListener(interruption)

        current = to
        from.exo.removeListener(playingListener)
        to.exo.addListener(playingListener)
        playing.value = to.exo.isPlaying
        onSwitch(from, to)

        // Started once fade is set, which finish() needs.
        val job = scope.launch(start = CoroutineStart.LAZY) {
            val startMs = SystemClock.elapsedRealtime()
            do {
                val t = ((SystemClock.elapsedRealtime() - startMs).toFloat() / fadeMs).coerceAtMost(1f)
                // Equal-power curves keep the loudness even through the fade.
                to.level = sin(t * PI.toFloat() / 2)
                from.level = cos(t * PI.toFloat() / 2)
                applyVolume()
                delay(FADE_STEP_MS)
            } while (t < 1f)
            finish()
        }
        fade = Fade(from, to, job)
        job.start()
    }

    // Ends a crossfade: the deck going out stops at once, the other plays on
    // at full volume.
    private fun finish() {
        val f = fade ?: return
        fade = null
        f.job.cancel()
        f.to.exo.removeListener(interruption)
        f.from.exo.stop()
        f.from.exo.clearMediaItems()
        f.from.exo.pauseAtEndOfMediaItems = false
        f.from.level = 1f
        f.to.level = 1f
        applyVolume()
    }

    private fun applyVolume() = decks.forEach { it.exo.volume = it.level * volume }

    private companion object {
        const val POLL_MS = 250L
        const val FADE_STEP_MS = 50L
    }
}
