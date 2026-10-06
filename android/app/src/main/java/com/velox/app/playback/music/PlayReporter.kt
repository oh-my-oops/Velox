package com.velox.app.playback.music

import android.os.SystemClock
import androidx.annotation.OptIn
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

// PlayReporter adds a play to the listening history once a track has played
// for half its length or four minutes (Last.fm's rule). Only time spent
// playing counts, not seeking. Tracks under 30 seconds never count.
@OptIn(UnstableApi::class)
internal class PlayReporter(
    private val scope: CoroutineScope,
    private val report: suspend (trackId: Long) -> Unit,
) : Player.Listener {
    private var trackId = 0L
    private var durationMs = 0L
    private var listenedMs = 0L
    private var playingSince = 0L // elapsedRealtime, 0 while not playing
    private var reported = false
    private var job: Job? = null

    override fun onEvents(player: Player, events: Player.Events) {
        if (!events.containsAny(Player.EVENT_MEDIA_ITEM_TRANSITION, Player.EVENT_IS_PLAYING_CHANGED)) return
        stopCounting()
        // Also a repeat of the same track: that is a new play.
        if (events.contains(Player.EVENT_MEDIA_ITEM_TRANSITION)) {
            val metadata = player.currentMediaItem?.mediaMetadata
            trackId = metadata?.extras?.getLong(EXTRA_TRACK_ID) ?: 0L
            durationMs = metadata?.durationMs ?: 0L
            listenedMs = 0
            reported = false
        }
        if (player.isPlaying) startCounting()
    }

    private fun startCounting() {
        if (reported || trackId == 0L || durationMs < MIN_TRACK_MS) return
        playingSince = SystemClock.elapsedRealtime()
        val id = trackId
        job = scope.launch {
            delay(minOf(durationMs / 2, ENOUGH_MS) - listenedMs)
            reported = true
            report(id)
        }
    }

    private fun stopCounting() {
        job?.cancel()
        job = null
        if (playingSince > 0) listenedMs += SystemClock.elapsedRealtime() - playingSince
        playingSince = 0
    }

    private companion object {
        const val MIN_TRACK_MS = 30_000L
        const val ENOUGH_MS = 240_000L
    }
}
