package com.velox.app.playback.music

import android.app.PendingIntent
import android.content.Intent
import androidx.annotation.OptIn
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.okhttp.OkHttpDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.session.DefaultMediaNotificationProvider
import androidx.media3.session.MediaLibraryService
import androidx.media3.session.MediaSession
import com.velox.app.MainActivity
import com.velox.app.R
import com.velox.app.data.api.ServerPrefsManager
import com.velox.app.domain.repository.music.MusicRepository
import dagger.hilt.android.AndroidEntryPoint
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import okhttp3.OkHttpClient
import okhttp3.logging.HttpLoggingInterceptor
import javax.inject.Inject

// MusicService plays music in the background with its own ExoPlayer, apart
// from the video player, and serves the library to Android Auto. Streams go
// through the app's OkHttp client, so the access token is attached and
// refreshed the same way as for API calls.
@OptIn(UnstableApi::class)
@AndroidEntryPoint
class MusicService : MediaLibraryService() {

    @Inject lateinit var repository: MusicRepository

    @Inject lateinit var serverPrefsManager: ServerPrefsManager

    @Inject lateinit var okHttpClient: OkHttpClient

    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)
    private var session: MediaLibrarySession? = null
    private lateinit var player: MusicPlayer

    override fun onCreate() {
        super.onCreate()
        isRunning = true
        val exo = ExoPlayer.Builder(this)
            .setMediaSourceFactory(DefaultMediaSourceFactory(OkHttpDataSource.Factory(streamClient())))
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
        player = MusicPlayer(exo)
        exo.addListener(flacFallback)

        session = MediaLibrarySession.Builder(
            this,
            player,
            MusicLibraryCallback(this, repository, { serverPrefsManager.getServerUrlSync() }, scope),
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
        if (!player.playWhenReady || player.mediaItemCount == 0 || player.playbackState == Player.STATE_ENDED) {
            stopSelf()
        }
    }

    override fun onDestroy() {
        isRunning = false
        session?.release()
        session = null
        player.release()
        scope.cancel()
        super.onDestroy()
    }

    // A device can list a decoder that still fails on a file. Like the web
    // player, retry once with the server's FLAC copy.
    private val flacFallback = object : Player.Listener {
        override fun onPlayerError(error: PlaybackException) {
            val index = player.currentMediaItemIndex
            val item = player.currentMediaItem ?: return
            val uri = item.localConfiguration?.uri ?: return
            if (uri.getQueryParameter("format") == MusicStream.FLAC) return
            val flac = uri.buildUpon().appendQueryParameter("format", MusicStream.FLAC).build()
            player.replaceKeepingOrder(index, item.buildUpon().setUri(flac).build())
            player.prepare()
        }
    }

    // The app client logs whole bodies in debug builds, which would hold an
    // entire audio file in memory before playback starts.
    private fun streamClient(): OkHttpClient = okHttpClient.newBuilder()
        .apply { interceptors().removeAll { it is HttpLoggingInterceptor } }
        .build()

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
        private const val NOTIFICATION_ID = 2001
        private const val CHANNEL_ID = "velox_music"

        // Lets the UI reconnect to a queue that outlived it (e.g. started from
        // Android Auto) without starting the service when there is none.
        @Volatile
        var isRunning = false
            private set
    }
}
