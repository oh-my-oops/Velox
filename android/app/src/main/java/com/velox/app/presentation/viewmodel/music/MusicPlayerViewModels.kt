package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.data.api.AuthManager
import com.velox.app.data.local.AudioPrefsManager
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.AppliedGain
import com.velox.app.domain.model.music.AudioSettings
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.domain.model.music.ReplayGainMode
import com.velox.app.domain.model.music.replayGainFor
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.AudioOutput
import com.velox.app.playback.music.AudioOutputMonitor
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicDownloads
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicProgress
import com.velox.app.playback.music.MusicSleepTimer
import com.velox.app.playback.music.SleepTimer
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import javax.inject.Inject

// The app-wide music state: whether to show the Music tab, and the mini
// player above the tab bar.
@HiltViewModel
class MusicPlayerViewModel @Inject constructor(
    private val repository: MusicRepository,
    private val controller: MusicController,
    authManager: AuthManager,
) : ViewModel() {
    val state: StateFlow<MusicPlayerState> = controller.state
    val progress: StateFlow<MusicProgress> = controller.progress(MINI_PROGRESS_INTERVAL_MS)
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), MusicProgress(0, 0))

    private val _hasMusicLibrary = MutableStateFlow(false)
    val hasMusicLibrary: StateFlow<Boolean> = _hasMusicLibrary.asStateFlow()

    private var loggedIn = false

    init {
        viewModelScope.launch {
            authManager.isLoggedIn.distinctUntilChanged().collect {
                loggedIn = it
                if (it) checkLibraries() else _hasMusicLibrary.value = false
            }
        }
    }

    // Each time the app comes to the front: music may have started without
    // it (Android Auto), and an admin may have added or removed the library.
    fun onAppStart() {
        controller.reconnect()
        checkLibraries()
    }

    fun togglePlay() = controller.togglePlay()

    fun next() = controller.next()

    fun previous() = controller.previous()

    // Also called once the server is reached after the app started without it.
    fun checkLibraries() {
        if (!loggedIn) return
        viewModelScope.launch {
            repository.hasMusicLibrary().onSuccess { _hasMusicLibrary.value = it }
        }
    }

    private companion object {
        const val MINI_PROGRESS_INTERVAL_MS = 500L
    }
}

sealed interface LyricsState {
    data object Loading : LyricsState

    data object None : LyricsState

    data class Ready(val lyrics: MusicLyrics) : LyricsState

    // The lookup failed, as when the online lyrics service is down: not the
    // same as a song without lyrics, so the user can try again.
    data class Failed(val message: String) : LyricsState
}

// The full-screen player.
@OptIn(ExperimentalCoroutinesApi::class)
@HiltViewModel
class NowPlayingViewModel @Inject constructor(
    private val repository: MusicRepository,
    private val controller: MusicController,
    outputs: AudioOutputMonitor,
    private val sleepTimer: MusicSleepTimer,
    private val audioPrefs: AudioPrefsManager,
    downloads: MusicDownloads,
) : ViewModel() {
    val state: StateFlow<MusicPlayerState> = controller.state
    val output: StateFlow<AudioOutput> = outputs.current
    val sleep: StateFlow<SleepTimer> = sleepTimer.state
    val audio: StateFlow<AudioSettings> = audioPrefs.settings

    // The ReplayGain of the playing song, worked out as the player does.
    val appliedGain: StateFlow<AppliedGain?> = combine(controller.state, audioPrefs.settings) { state, settings ->
        state.current?.let { replayGainFor(it.replayGain, state.albumNearby(), settings) }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), null)
    val progress: StateFlow<MusicProgress> = controller.progress()
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), MusicProgress(0, 0))

    // Whether the playing song comes from a download on the device.
    val playingDownload: StateFlow<Boolean> = combine(controller.state, downloads.downloads) { state, list ->
        val id = state.current?.trackId
        list.any { it.track.id == id && it.state == MusicDownloadState.Done }
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), false)

    // Bumped by retryLyrics() to fetch the current track's lyrics again.
    private val lyricsAttempt = MutableStateFlow(0)

    // The current track's lyrics, fetched as the track changes.
    val lyrics: StateFlow<LyricsState> = combine(
        controller.state.map { it.current?.trackId }.distinctUntilChanged(),
        lyricsAttempt,
    ) { trackId, _ -> trackId }
        .flatMapLatest { trackId ->
            if (trackId == null) {
                flowOf<LyricsState>(LyricsState.None)
            } else {
                flow<LyricsState> {
                    emit(LyricsState.Loading)
                    emit(
                        when (val result = repository.getLyrics(trackId)) {
                            is DataResult.Success -> result.data?.let(LyricsState::Ready) ?: LyricsState.None
                            is DataResult.Error -> LyricsState.Failed(result.error.message)
                        },
                    )
                }
            }
        }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), LyricsState.Loading)

    fun setReplayGain(mode: ReplayGainMode) = audioPrefs.setReplayGain(mode)

    fun setPreamp(db: Float) = audioPrefs.setPreamp(db)

    fun setPreventClipping(on: Boolean) = audioPrefs.setPreventClipping(on)

    fun setCrossfade(seconds: Int) = audioPrefs.setCrossfade(seconds)

    fun startSleepTimer(minutes: Int) = sleepTimer.start(minutes)

    fun stopAfterTrack() = sleepTimer.stopAfterTrack()

    fun cancelSleepTimer() = sleepTimer.cancel()

    fun retryLyrics() {
        lyricsAttempt.value++
    }

    fun togglePlay() = controller.togglePlay()

    fun next() = controller.next()

    fun previous() = controller.previous()

    fun seekTo(positionMs: Long) = controller.seekTo(positionMs)

    fun toggleShuffle() = controller.toggleShuffle()

    fun cycleRepeat() = controller.cycleRepeat()

    fun jumpTo(index: Int) = controller.jumpTo(index)

    fun removeAt(index: Int) = controller.removeAt(index)
}

// Whether the song before or after the current one, in play order, is from
// the same album (ReplayGain's auto mode).
private fun MusicPlayerState.albumNearby(): Boolean {
    val albumId = current?.albumId ?: return false
    val at = playOrder.indexOf(currentIndex)
    if (at < 0) return false
    return listOf(at - 1, at + 1).any { i -> playOrder.getOrNull(i)?.let { queue[it].albumId == albumId } == true }
}
