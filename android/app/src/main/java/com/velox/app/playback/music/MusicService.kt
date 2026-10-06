package com.velox.app.playback.music

import android.app.PendingIntent
import android.content.Intent
import android.os.Bundle
import android.os.SystemClock
import androidx.annotation.OptIn
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.session.DefaultMediaNotificationProvider
import androidx.media3.session.MediaLibraryService
import androidx.media3.session.MediaSession
import com.velox.app.MainActivity
import com.velox.app.R
import com.velox.app.data.api.ServerPrefsManager
import com.velox.app.data.local.AudioPrefsManager
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.repository.music.MusicRepository
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import javax.inject.Inject

// MusicService plays music in the background with its own players (two, for
// crossfades), apart from the video player, and serves the library to
// Android Auto. Downloaded songs play from the device; others stream through
// the app's OkHttp client, so the access token is attached and refreshed the
// same way as for API calls.
@OptIn(UnstableApi::class)
@AndroidEntryPoint
class MusicService : MediaLibraryService() {

    @Inject lateinit var repository: MusicRepository

    @Inject lateinit var serverPrefsManager: ServerPrefsManager

    @Inject lateinit var downloads: MusicDownloads

    @Inject lateinit var sleepTimer: MusicSleepTimer

    @Inject lateinit var audioPrefs: AudioPrefsManager

    @Inject lateinit var outputs: AudioOutputMonitor

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private var session: MediaLibrarySession? = null
    private lateinit var decks: List<MusicDeck>
    private lateinit var crossfader: Crossfader

    override fun onCreate() {
        super.onCreate()
        isRunning = true
        decks = listOf(buildDeck(), buildDeck())
        crossfader = Crossfader(decks, scope, { audioPrefs.settings.value.crossfadeSeconds }) { from, to ->
            // The UI, the notification and Android Auto follow the session.
            session?.player = to.player
            from.exo.removeListener(endOfTrackStop)
            to.exo.addListener(endOfTrackStop)
        }
        crossfader.current.exo.addListener(endOfTrackStop)
        // Changed settings apply to the playing song right away.
        scope.launch { audioPrefs.settings.collect { decks.forEach { it.replayGain.apply() } } }
        // The Audio Lab settings of the output playing, also when it changes.
        scope.launch {
            combine(outputs.current, audioPrefs.labs) { output, labs -> labs[output.key] ?: AudioLab() }
                .distinctUntilChanged()
                .collect { lab -> decks.forEach { it.processor.effects = lab.effects() } }
        }
        scope.launch { sleepTimer.state.collectLatest(::runSleepTimer) }

        session = MediaLibrarySession.Builder(
            this,
            crossfader.current.player,
            MusicLibraryCallback(this, repository, downloads, { serverPrefsManager.getServerUrlSync() }, scope),
        )
            // The video player's session uses the default id.
            .setId(SESSION_ID)
            .setSessionActivity(openPlayerIntent())
            .build()

        setMediaNotificationProvider(
            DefaultMediaNotificationProvider.Builder(this)
                .setNotificationId(NOTIFICATION_ID)
                .setChannelId(CHANNEL_ID)
                .setChannelName(R.string.music_notification_channel)
                .build(),
        )
    }

    override fun onGetSession(controllerInfo: MediaSession.ControllerInfo): MediaLibrarySession? = session

    // Swiping the app away keeps the music going; a stopped queue goes away.
    override fun onTaskRemoved(rootIntent: Intent?) {
        val player = crossfader.current.player
        if (!player.playWhenReady || player.mediaItemCount == 0 || player.playbackState == Player.STATE_ENDED) {
            stopSelf()
        }
    }

    override fun onDestroy() {
        isRunning = false
        sleepTimer.cancel()
        session?.release()
        session = null
        crossfader.release()
        scope.cancel()
        super.onDestroy()
    }

    // A deck: an ExoPlayer with its own sound path (Crossfader uses two).
    private fun buildDeck(): MusicDeck {
        val processor = MusicAudioProcessor()
        val replayGain = ReplayGainControl(processor) { audioPrefs.settings.value }
        val exo = ExoPlayer.Builder(this, MusicRenderersFactory(this, processor, replayGain))
            .setMediaSourceFactory(DefaultMediaSourceFactory(downloads.playbackSource))
            .setAudioAttributes(
                AudioAttributes.Builder()
                    .setUsage(C.USAGE_MEDIA)
                    .setContentType(C.AUDIO_CONTENT_TYPE_MUSIC)
                    .build(),
                true,
            )
            .setHandleAudioBecomingNoisy(true)
            .setWakeMode(C.WAKE_MODE_NETWORK)
            .build()
        val player = MusicPlayer(exo)
        exo.addListener(flacFallback(player))
        exo.addListener(
            object : Player.Listener {
                override fun onShuffleModeEnabledChanged(shuffleModeEnabled: Boolean) {
                    replayGain.shuffled = shuffleModeEnabled
                }
            },
        )
        // Best effort: a lost play isn't worth bothering the listener about.
        exo.addListener(PlayReporter(scope) { repository.recordPlay(it) })
        return MusicDeck(exo, player, processor, replayGain)
    }

    // A device can list a decoder that still fails on a file. Like the web
    // player, retry once with the server's FLAC copy.
    private fun flacFallback(player: MusicPlayer) = object : Player.Listener {
        override fun onPlayerError(error: PlaybackException) {
            // A deck fading out stops in a moment anyway.
            if (player !== crossfader.current.player) return
            val index = player.currentMediaItemIndex
            val item = player.currentMediaItem ?: return
            val uri = item.localConfiguration?.uri ?: return
            if (uri.getQueryParameter("format") == MusicStream.FLAC) return
            val flac = uri.buildUpon().appendQueryParameter("format", MusicStream.FLAC).build()
            val extras = Bundle(item.mediaMetadata.extras ?: Bundle()).apply { putBoolean(EXTRA_CONVERTED, true) }
            val metadata = item.mediaMetadata.buildUpon().setExtras(extras).build()
            // From the server: a downloaded copy is the original file.
            val fallback = item.buildUpon().setUri(flac).setCustomCacheKey(null).setMediaMetadata(metadata).build()
            player.replaceKeepingOrder(index, fallback)
            player.prepare()
        }
    }

    // A timed stop fades the music out over its last seconds, then pauses.
    // "End of this song" lets ExoPlayer pause when the current item ends.
    private suspend fun runSleepTimer(timer: SleepTimer) {
        crossfader.current.exo.pauseAtEndOfMediaItems = timer == SleepTimer.EndOfTrack
        if (timer !is SleepTimer.At) return
        try {
            // Checks the clock every second: a delay stands still while the phone sleeps.
            while (true) {
                val wait = timer.endsAtMs - SLEEP_FADE_MS - SystemClock.elapsedRealtime()
                if (wait <= 0) break
                delay(minOf(wait, SLEEP_TICK_MS))
            }
            val fadeStart = SystemClock.elapsedRealtime()
            while (true) {
                val left = 1f - (SystemClock.elapsedRealtime() - fadeStart) / SLEEP_FADE_MS.toFloat()
                if (left <= 0f) break
                crossfader.volume = left
                delay(SLEEP_FADE_STEP_MS)
            }
            crossfader.current.exo.pause()
            sleepTimer.cancel()
        } finally {
            crossfader.volume = 1f
        }
    }

    private val endOfTrackStop = object : Player.Listener {
        override fun onPlayWhenReadyChanged(playWhenReady: Boolean, reason: Int) {
            if (reason == Player.PLAY_WHEN_READY_CHANGE_REASON_END_OF_MEDIA_ITEM) sleepTimer.cancel()
        }
    }

    private fun openPlayerIntent(): PendingIntent = PendingIntent.getActivity(
        this,
        0,
        Intent(this, MainActivity::class.java)
            .addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP)
            .putExtra(EXTRA_OPEN_PLAYER, true),
        PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
    )

    companion object {
        // Set by the notification: MainActivity opens the full-screen player.
        const val EXTRA_OPEN_PLAYER = "velox.open_music_player"

        private const val SESSION_ID = "music"
        private const val SLEEP_FADE_MS = 10_000L
        private const val SLEEP_FADE_STEP_MS = 200L
        private const val SLEEP_TICK_MS = 1_000L
        private const val NOTIFICATION_ID = 2001
        private const val CHANNEL_ID = "velox_music"

        // Lets the UI reconnect to a queue that outlived it (e.g. started from
        // Android Auto) without starting the service when there is none.
        @Volatile
        var isRunning = false
            private set
    }
}
