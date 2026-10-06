package com.velox.app.playback.music

import android.content.ComponentName
import android.content.Context
import androidx.annotation.OptIn
import androidx.core.content.ContextCompat
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.common.util.Util
import androidx.media3.session.MediaController
import androidx.media3.session.SessionToken
import com.google.common.util.concurrent.ListenableFuture
import com.velox.app.data.api.AuthManager
import com.velox.app.data.api.ServerPrefsManager
import com.velox.app.domain.model.music.MusicReplayGain
import com.velox.app.domain.model.music.MusicTrack
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.launch
import javax.inject.Inject
import javax.inject.Singleton

enum class MusicRepeatMode { Off, All, One }

// A queue entry as the UI shows it, read back from the session's media items.
data class MusicQueueItem(
    val trackId: Long,
    val albumId: Long,
    val artistId: Long?,
    val title: String,
    val artist: String,
    val album: String,
    val artworkUrl: String?,
    val durationMs: Long,
    val codec: String = "",
    val sampleRate: Int = 0,
    val bitDepth: Int = 0,
    val bitrate: Long = 0,
    val channels: Int = 0,
    val converted: Boolean = false, // streams the server's FLAC copy
    val replayGain: MusicReplayGain? = null,
    val blurhash: String? = null, // the cover's
)

data class MusicPlayerState(
    val queue: List<MusicQueueItem> = emptyList(),
    // Queue indices in the order they play, which differs while shuffled.
    val playOrder: List<Int> = emptyList(),
    val currentIndex: Int = C.INDEX_UNSET,
    // The play/pause button shows "pause" (also while buffering to play).
    val isPlaying: Boolean = false,
    val isBuffering: Boolean = false,
    val shuffle: Boolean = false,
    val repeat: MusicRepeatMode = MusicRepeatMode.Off,
    val failed: Boolean = false,
) {
    val current: MusicQueueItem? get() = queue.getOrNull(currentIndex)

    // What plays after the current track, as queue indices.
    val upNext: List<Int>
        get() = playOrder.indexOf(currentIndex).let { at -> if (at < 0) emptyList() else playOrder.drop(at + 1) }
}

data class MusicProgress(val positionMs: Long, val durationMs: Long)

// MusicController is the UI's handle on MusicService: it connects a
// MediaController on first use and mirrors the session's queue and playback
// state. Commands sent while connecting run once connected.
@Singleton
class MusicController @Inject constructor(
    @ApplicationContext private val context: Context,
    private val serverPrefsManager: ServerPrefsManager,
    authManager: AuthManager,
    sleepTimer: MusicSleepTimer,
) {
    private val _state = MutableStateFlow(MusicPlayerState())
    val state: StateFlow<MusicPlayerState> = _state.asStateFlow()

    private val scope = MainScope()
    private var controller: MediaController? = null
    private var connecting: ListenableFuture<MediaController>? = null
    private val pending = mutableListOf<(MediaController) -> Unit>()

    init {
        // Signing out leaves nothing playing for the next user.
        scope.launch {
            var wasLoggedIn = false
            authManager.isLoggedIn.distinctUntilChanged().collect { loggedIn ->
                if (wasLoggedIn && !loggedIn) {
                    controller?.run { stop(); clearMediaItems() }
                    sleepTimer.cancel()
                }
                wasLoggedIn = loggedIn
            }
        }
    }

    // Picks up a queue that outlived the UI, e.g. one started from Android Auto.
    fun reconnect() {
        if (MusicService.isRunning) withController { }
    }

    // Replaces the queue. shuffle = null keeps the current shuffle mode.
    fun playTracks(tracks: List<MusicTrack>, startIndex: Int = 0, shuffle: Boolean? = null) {
        if (tracks.isEmpty()) return
        withController { c ->
            shuffle?.let { c.shuffleModeEnabled = it }
            c.setMediaItems(tracks.map(::mediaItem), startIndex.coerceIn(0, tracks.lastIndex), 0)
            c.prepare()
            c.play()
        }
    }

    fun playNext(tracks: List<MusicTrack>) = withController { c ->
        if (c.mediaItemCount == 0) return@withController playTracks(tracks)
        c.addMediaItems(c.currentMediaItemIndex + 1, tracks.map(::mediaItem))
    }

    fun addToQueue(tracks: List<MusicTrack>) = withController { c ->
        if (c.mediaItemCount == 0) return@withController playTracks(tracks)
        c.addMediaItems(tracks.map(::mediaItem))
    }

    @OptIn(UnstableApi::class)
    fun togglePlay() = withController { c ->
        // Also restarts an ended queue and retries after an error.
        Util.handlePlayPauseButtonAction(c)
    }

    fun next() = withController { it.seekToNext() }

    // Past the first seconds, "previous" restarts the track.
    fun previous() = withController { it.seekToPrevious() }

    fun seekTo(positionMs: Long) = withController { it.seekTo(positionMs) }

    fun jumpTo(index: Int) = withController { c ->
        c.seekToDefaultPosition(index)
        c.prepare()
        c.play()
    }

    fun removeAt(index: Int) = withController { it.removeMediaItem(index) }

    fun toggleShuffle() = withController { it.shuffleModeEnabled = !it.shuffleModeEnabled }

    fun cycleRepeat() = withController { c ->
        c.repeatMode = when (c.repeatMode) {
            Player.REPEAT_MODE_OFF -> Player.REPEAT_MODE_ALL
            Player.REPEAT_MODE_ALL -> Player.REPEAT_MODE_ONE
            else -> Player.REPEAT_MODE_OFF
        }
    }

    // Position ticks for the progress bar and synced lyrics, while collected.
    fun progress(intervalMs: Long = 250): Flow<MusicProgress> = flow {
        while (true) {
            val c = controller
            emit(MusicProgress(c?.currentPosition ?: 0, c?.duration?.takeIf { it != C.TIME_UNSET } ?: 0))
            delay(intervalMs)
        }
    }

    private fun mediaItem(track: MusicTrack): MediaItem =
        track.toMediaItem(MusicMediaId.track(track.id), MusicStream.uri(serverPrefsManager.getServerUrlSync(), track))

    private fun withController(action: (MediaController) -> Unit) {
        controller?.let { return action(it) }
        pending += action
        if (connecting != null) return
        val token = SessionToken(context, ComponentName(context, MusicService::class.java))
        val future = MediaController.Builder(context, token)
            .setListener(
                object : MediaController.Listener {
                    // The service stopped (e.g. swiped away while paused); the
                    // next command starts it again.
                    override fun onDisconnected(controller: MediaController) {
                        this@MusicController.controller = null
                        _state.value = MusicPlayerState()
                    }
                },
            )
            .buildAsync()
        connecting = future
        future.addListener({
            connecting = null
            val c = runCatching { future.get() }.getOrNull()
            val actions = pending.toList()
            pending.clear()
            if (c == null) return@addListener
            controller = c
            c.addListener(listener)
            sync(c, queueChanged = true)
            actions.forEach { it(c) }
        }, ContextCompat.getMainExecutor(context))
    }

    private val listener = object : Player.Listener {
        override fun onEvents(player: Player, events: Player.Events) {
            sync(
                player,
                queueChanged = events.containsAny(
                    Player.EVENT_TIMELINE_CHANGED,
                    Player.EVENT_SHUFFLE_MODE_ENABLED_CHANGED,
                ),
            )
        }
    }

    @OptIn(UnstableApi::class)
    private fun sync(player: Player, queueChanged: Boolean) {
        val previous = _state.value
        val count = player.mediaItemCount
        _state.value = MusicPlayerState(
            queue = if (queueChanged) List(count) { player.getMediaItemAt(it).toQueueItem() } else previous.queue,
            playOrder = if (queueChanged) playOrder(player) else previous.playOrder,
            currentIndex = if (count == 0) C.INDEX_UNSET else player.currentMediaItemIndex,
            isPlaying = !Util.shouldShowPlayButton(player),
            isBuffering = player.playbackState == Player.STATE_BUFFERING,
            shuffle = player.shuffleModeEnabled,
            repeat = when (player.repeatMode) {
                Player.REPEAT_MODE_ALL -> MusicRepeatMode.All
                Player.REPEAT_MODE_ONE -> MusicRepeatMode.One
                else -> MusicRepeatMode.Off
            },
            failed = player.playerError != null,
        )
    }

    private fun playOrder(player: Player): List<Int> {
        val timeline = player.currentTimeline
        val order = ArrayList<Int>(timeline.windowCount)
        var i = if (timeline.isEmpty) C.INDEX_UNSET else timeline.getFirstWindowIndex(player.shuffleModeEnabled)
        while (i != C.INDEX_UNSET) {
            order += i
            i = timeline.getNextWindowIndex(i, Player.REPEAT_MODE_OFF, player.shuffleModeEnabled)
        }
        return order
    }

    @OptIn(UnstableApi::class)
    private fun MediaItem.toQueueItem(): MusicQueueItem {
        val extras = mediaMetadata.extras
        return MusicQueueItem(
            trackId = extras?.getLong(EXTRA_TRACK_ID) ?: 0,
            albumId = extras?.getLong(EXTRA_ALBUM_ID) ?: 0,
            artistId = extras?.getLong(EXTRA_ARTIST_ID)?.takeIf { it > 0 },
            title = mediaMetadata.title?.toString().orEmpty(),
            artist = mediaMetadata.artist?.toString().orEmpty(),
            album = mediaMetadata.albumTitle?.toString().orEmpty(),
            artworkUrl = mediaMetadata.artworkUri?.toString(),
            durationMs = mediaMetadata.durationMs ?: 0,
            codec = extras?.getString(EXTRA_CODEC).orEmpty(),
            sampleRate = extras?.getInt(EXTRA_SAMPLE_RATE) ?: 0,
            bitDepth = extras?.getInt(EXTRA_BIT_DEPTH) ?: 0,
            bitrate = extras?.getLong(EXTRA_BITRATE) ?: 0,
            channels = extras?.getInt(EXTRA_CHANNELS) ?: 0,
            converted = extras?.getBoolean(EXTRA_CONVERTED) ?: false,
            replayGain = extras?.replayGain(),
            blurhash = extras?.getString(EXTRA_BLURHASH),
        )
    }
}
