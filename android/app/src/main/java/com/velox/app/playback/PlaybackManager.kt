package com.velox.app.playback

import android.content.Context
import android.content.Intent
import android.net.Uri
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.Format
import androidx.media3.common.ForwardingPlayer
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.MimeTypes
import androidx.media3.common.Player
import androidx.media3.common.Timeline
import androidx.media3.datasource.DefaultDataSource
import androidx.media3.datasource.DefaultHttpDataSource
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.audio.AudioCapabilities
import androidx.media3.exoplayer.hls.HlsManifest
import androidx.media3.exoplayer.mediacodec.MediaCodecUtil
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import com.velox.app.domain.repository.MediaRepository
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import timber.log.Timber

data class PlaybackRuntimeState(
    val isPlaying: Boolean = false,
    val isBuffering: Boolean = false,
    val duration: Long = 0L,
    val currentPosition: Long = 0L,
    val videoWidth: Int = 0,
    val videoHeight: Int = 0,
    val playbackState: Int = Player.STATE_IDLE,
    val currentMediaUrl: String? = null,
    val currentMediaId: Int? = null,
)

data class PlaybackMetadata(
    val title: String? = null,
    val subtitle: String? = null,
    val artwork: com.velox.app.domain.model.ImageResource? = null,
)

@Singleton
@androidx.annotation.OptIn(androidx.media3.common.util.UnstableApi::class)
class PlaybackManager @Inject constructor(
    @ApplicationContext private val context: Context,
    private val mediaRepository: MediaRepository,
) {
    private val _state = MutableStateFlow(PlaybackRuntimeState())
    val state: StateFlow<PlaybackRuntimeState> = _state.asStateFlow()

    private val managerScope = CoroutineScope(SupervisorJob() + Dispatchers.IO)
    private var playerInternal: ExoPlayer? = null
    private var sessionPlayerInternal: Player? = null
    private var serviceStarted = false
    private val uiListeners = mutableSetOf<Player.Listener>()
    private var currentMediaId: Int? = null
    private var nextMediaHandler: (() -> Unit)? = null
    private var durationMs = 0L
    private val window = Timeline.Window()

    // Where the player's 0 sits on the movie's timeline (ms). Not 0 for an HLS session the server
    // started mid-movie: the player counts from the session's start.
    private var positionOffsetMs = 0L

    // Set by prepare() until the first HLS playlist with segments says where the session really
    // starts (applySessionStart), with the movie position prepare() was asked to start at.
    private var awaitingSessionStart = false
    private var requestedMoviePositionMs = 0L

    private val runtimeListener = object : Player.Listener {
        override fun onIsPlayingChanged(isPlaying: Boolean) {
            _state.update { it.copy(isPlaying = isPlaying) }
        }

        override fun onPlaybackStateChanged(playbackState: Int) {
            _state.update {
                it.copy(
                    playbackState = playbackState,
                    isBuffering = playbackState == Player.STATE_BUFFERING,
                    duration = playerInternal?.duration ?: it.duration,
                )
            }
        }

        override fun onPositionDiscontinuity(
            oldPosition: Player.PositionInfo,
            newPosition: Player.PositionInfo,
            reason: Int,
        ) {
            _state.update { it.copy(currentPosition = newPosition.positionMs) }
        }

        override fun onTimelineChanged(timeline: Timeline, reason: Int) {
            if (awaitingSessionStart) applySessionStart()
        }

        override fun onVideoSizeChanged(videoSize: androidx.media3.common.VideoSize) {
            _state.update {
                it.copy(
                    videoWidth = videoSize.width,
                    videoHeight = videoSize.height,
                )
            }
        }
    }

    val playerOrNull: ExoPlayer?
        get() = playerInternal

    val currentMediaIdOrNull: Int?
        get() = currentMediaId

    fun ensurePlayer(): ExoPlayer {
        playerInternal?.let { return it }

        return ExoPlayer.Builder(context)
            .setAudioAttributes(
                AudioAttributes.Builder()
                    .setUsage(C.USAGE_MEDIA)
                    .setContentType(C.AUDIO_CONTENT_TYPE_MOVIE)
                    .build(),
                true,
            )
            .setSeekBackIncrementMs(SEEK_INCREMENT_MS)
            .setSeekForwardIncrementMs(SEEK_INCREMENT_MS)
            .build()
            .apply {
                addListener(runtimeListener)
                trackSelectionParameters = trackSelectionParameters
                    .buildUpon()
                    .setTrackTypeDisabled(C.TRACK_TYPE_TEXT, true)
                    .build()
                playerInternal = this
            }
    }

    /**
     * The audio codecs this device can play, for the server to choose between the original file and
     * AAC. Many phones have no Dolby decoder, and ExoPlayer then plays the picture without sound. A
     * TV may also pass Dolby on to its speakers or receiver undecoded.
     */
    fun playableAudioCodecs(): List<String> {
        val attributes = ensurePlayer().audioAttributes
        val output = AudioCapabilities.getCapabilities(context, attributes, null)
        val dolby = mapOf("ac3" to MimeTypes.AUDIO_AC3, "eac3" to MimeTypes.AUDIO_E_AC3)
            .filterValues { mimeType ->
                val format = Format.Builder()
                    .setSampleMimeType(mimeType)
                    .setChannelCount(6)
                    .setSampleRate(48_000)
                    .build()
                output.isPassthroughPlaybackSupported(format, attributes) || hasDecoder(mimeType)
            }
        return listOf("aac", "opus", "mp3", "flac") + dolby.keys
    }

    private fun hasDecoder(mimeType: String): Boolean = try {
        MediaCodecUtil.getDecoderInfos(mimeType, false, false).isNotEmpty()
    } catch (e: MediaCodecUtil.DecoderQueryException) {
        Timber.w(e, "Listing decoders for %s failed", mimeType)
        false
    }

    fun buildSessionPlayer(): Player {
        sessionPlayerInternal?.let { return it }
        val base = ensurePlayer()
        return object : ForwardingPlayer(base) {
            override fun hasNextMediaItem(): Boolean =
                nextMediaHandler != null || super.hasNextMediaItem()

            override fun getAvailableCommands(): Player.Commands {
                val original = super.getAvailableCommands()
                return if (nextMediaHandler != null) {
                    original.buildUpon().add(Player.COMMAND_SEEK_TO_NEXT_MEDIA_ITEM).build()
                } else {
                    original
                }
            }

            override fun seekToNextMediaItem() {
                val handler = nextMediaHandler
                if (handler != null) {
                    handler.invoke()
                } else {
                    super.seekToNextMediaItem()
                }
            }
        }.also { sessionPlayerInternal = it }
    }

    fun setNextMediaHandler(handler: (() -> Unit)?) {
        nextMediaHandler = handler
    }

    // Identity-based clear: avoids a race during rapid nav (A→B) where the outgoing
    // screen's onCleared would otherwise wipe the incoming screen's freshly registered
    // handler. Only clears if the current handler reference matches `expected`.
    fun clearNextMediaHandlerIfMatches(expected: () -> Unit) {
        if (nextMediaHandler === expected) {
            nextMediaHandler = null
        }
    }

    fun attachUiPlayer(listener: Player.Listener): ExoPlayer {
        val player = ensurePlayer()
        if (uiListeners.add(listener)) {
            player.addListener(listener)
        }
        return player
    }

    fun detachUiPlayer(listener: Player.Listener) {
        if (uiListeners.remove(listener)) {
            playerInternal?.removeListener(listener)
        }
        releaseIfUnused()
    }

    fun ensureServiceStarted() {
        if (serviceStarted) return

        runCatching {
            context.startService(Intent(context, VeloxPlaybackService::class.java))
            serviceStarted = true
        }.onFailure { error ->
            Timber.e(error, "Failed to start playback service")
        }
    }

    fun markServiceStarted() {
        serviceStarted = true
    }

    fun markServiceStopped() {
        serviceStarted = false
        releaseIfUnused()
    }

    /**
     * [resumePosition] is a player position. [positionOffsetMs] places the player's 0 on the
     * movie's timeline, and [durationMs] is the movie's length, for the progress saved here.
     */
    fun prepare(
        mediaId: Int,
        url: String,
        resumePosition: Long = 0L,
        apiKey: String? = null,
        metadata: PlaybackMetadata? = null,
        positionOffsetMs: Long = 0L,
        durationMs: Long = 0L,
    ) {
        val previousMediaId = currentMediaId
        if (previousMediaId != null && previousMediaId != mediaId) {
            persistCurrentProgress()
        }

        val player = ensurePlayer()
        currentMediaId = mediaId
        this.positionOffsetMs = positionOffsetMs
        this.durationMs = durationMs
        awaitingSessionStart = true
        requestedMoviePositionMs = positionOffsetMs + resumePosition
        val authenticatedUrl = appendApiKey(url, apiKey)
        player.setMediaSource(buildMediaSource(mediaId, authenticatedUrl, metadata))
        if (resumePosition > 0) {
            player.seekTo(resumePosition)
        }
        player.prepare()
        player.playWhenReady = true
        _state.update {
            it.copy(
                currentMediaUrl = authenticatedUrl,
                currentMediaId = mediaId,
                currentPosition = resumePosition,
            )
        }
    }

    fun pause() {
        playerInternal?.pause()
    }

    fun persistCurrentProgress(completed: Boolean = false) {
        val mediaId = currentMediaId ?: return
        val position = (moviePositionMs ?: return) / 1000f
        val duration = movieDurationMs() / 1000f
        val isCompleted = completed || (duration > 0f && position / duration >= 0.95f)

        managerScope.launch {
            mediaRepository.updateProgress(mediaId, position, isCompleted)
                .onFailure { error ->
                    Timber.e(error, "Failed to persist playback progress for mediaId=%s", mediaId)
                }
        }
    }

    /**
     * The player's position on the movie's timeline (ms). Null without a player, or while the
     * player puts itself before its 0, which a changed HLS playlist can do.
     */
    val moviePositionMs: Long?
        get() {
            val player = playerInternal ?: return null
            val position = windowStartMs(player) + player.currentPosition
            return if (position < 0) null else positionOffsetMs + position
        }

    /** The movie's length (ms): the known one, or how far the player has loaded if that is more. */
    fun movieDurationMs(): Long = maxOf(durationMs, seekableMovieRange()?.last ?: 0L)

    /** The part of the movie the player can seek in (ms), or null while it doesn't know yet. */
    fun seekableMovieRange(): LongRange? {
        val player = playerInternal ?: return null
        if (player.duration == C.TIME_UNSET) return null
        val start = positionOffsetMs + windowStartMs(player)
        return start..start + player.duration
    }

    fun seekToMovie(positionMs: Long) {
        val player = playerInternal ?: return
        player.seekTo((positionMs - positionOffsetMs - windowStartMs(player)).coerceAtLeast(0L))
    }

    /**
     * A copied video can only be cut at its keyframes, so an HLS session the server starts mid-movie
     * begins at the keyframe before the segment asked for. The server names that time in the video
     * playlist; the player's 0 is there. Re-seeks to the asked position once it is known.
     */
    private fun applySessionStart() {
        val player = playerInternal ?: return
        val playlist = (player.currentManifest as? HlsManifest)?.mediaPlaylist
        if (playlist == null) {
            // Not HLS: nothing to wait for. HLS: the playlist hasn't loaded yet. Until a source
            // has loaded, the timeline is a placeholder with no manifest, whatever the source.
            val timeline = player.currentTimeline
            if (!timeline.isEmpty && !timeline.getWindow(player.currentMediaItemIndex, window).isPlaceholder &&
                player.currentManifest !is HlsManifest
            ) {
                awaitingSessionStart = false
            }
            return
        }
        val startMs = playlist.tags.firstNotNullOfOrNull { tag ->
            tag.removePrefix(SESSION_START_TAG).takeIf { it != tag }?.toDoubleOrNull()
        }?.let { (it * 1000).toLong() }
        // An empty first playlist (the server still encoding) may come without the tag.
        if (startMs == null && playlist.segments.isEmpty()) return
        awaitingSessionStart = false
        if (startMs == null) return
        val newOffset = startMs - windowStartMs(player)
        if (newOffset == positionOffsetMs) return
        Timber.d("HLS session starts at %d ms, not %d", newOffset, positionOffsetMs)
        positionOffsetMs = newOffset
        if (requestedMoviePositionMs > newOffset) seekToMovie(requestedMoviePositionMs)
    }

    // Where the window starts in its period. Not 0 once an HLS playlist dropped its first segments,
    // which happens when the server restarts its encoder: the period still counts from the start.
    private fun windowStartMs(player: Player): Long {
        val timeline = player.currentTimeline
        if (timeline.isEmpty) return 0L
        return timeline.getWindow(player.currentMediaItemIndex, window).positionInFirstPeriodMs
    }

    fun releaseIfUnused(force: Boolean = false) {
        val player = playerInternal ?: return
        if (!force && (serviceStarted || uiListeners.isNotEmpty() || player.isPlaying)) {
            return
        }
        releasePlayer()
    }

    fun releasePlayer() {
        persistCurrentProgress()
        playerInternal?.removeListener(runtimeListener)
        playerInternal?.release()
        playerInternal = null
        sessionPlayerInternal = null
        nextMediaHandler = null
        uiListeners.clear()
        currentMediaId = null
        positionOffsetMs = 0L
        awaitingSessionStart = false
        durationMs = 0L
        _state.value = PlaybackRuntimeState()
        stopPlaybackService()
    }

    private fun stopPlaybackService() {
        if (!serviceStarted) return
        runCatching {
            context.stopService(Intent(context, VeloxPlaybackService::class.java))
        }.onFailure { error ->
            Timber.w(error, "Failed to stop playback service")
        }
    }

    private fun appendApiKey(url: String, apiKey: String?): String {
        if (apiKey.isNullOrBlank()) return url
        val separator = if ('?' in url) '&' else '?'
        return "$url${separator}api_key=$apiKey"
    }

    private fun buildMediaSource(mediaId: Int, url: String, metadata: PlaybackMetadata?) =
        DefaultMediaSourceFactory(
            DefaultDataSource.Factory(
                context,
                DefaultHttpDataSource.Factory()
                    .setAllowCrossProtocolRedirects(true)
                    .setConnectTimeoutMs(45_000)
                    .setReadTimeoutMs(45_000),
            ),
        ).createMediaSource(
            MediaItem.Builder()
                .setMediaId(mediaId.toString())
                .setUri(url)
                .apply { metadata?.let { setMediaMetadata(buildMediaMetadata(it)) } }
                .build()
        )

    private fun buildMediaMetadata(metadata: PlaybackMetadata): MediaMetadata =
        MediaMetadata.Builder()
            .setTitle(metadata.title)
            .setArtist(metadata.subtitle)
            .setDisplayTitle(metadata.title)
            .setSubtitle(metadata.subtitle)
            .setIsBrowsable(false)
            .setIsPlayable(true)
            .setMediaType(MediaMetadata.MEDIA_TYPE_MOVIE)
            .apply {
                metadata.artwork?.url
                    ?.takeIf { it.isNotBlank() }
                    ?.let { setArtworkUri(Uri.parse(it)) }
            }
            .build()

    companion object {
        private const val SEEK_INCREMENT_MS = 10_000L
        private const val SESSION_START_TAG = "#EXT-X-VELOX-SESSION-START:"
    }
}
