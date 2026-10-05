package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.data.api.AuthManager
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicProgress
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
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

    private fun checkLibraries() {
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
}

// The full-screen player.
@OptIn(ExperimentalCoroutinesApi::class)
@HiltViewModel
class NowPlayingViewModel @Inject constructor(
    private val repository: MusicRepository,
    private val controller: MusicController,
) : ViewModel() {
    val state: StateFlow<MusicPlayerState> = controller.state
    val progress: StateFlow<MusicProgress> = controller.progress()
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), MusicProgress(0, 0))

    // The current track's lyrics, fetched as the track changes.
    val lyrics: StateFlow<LyricsState> = controller.state
        .map { it.current?.trackId }
        .distinctUntilChanged()
        .flatMapLatest { trackId ->
            if (trackId == null) {
                flowOf<LyricsState>(LyricsState.None)
            } else {
                flow<LyricsState> {
                    emit(LyricsState.Loading)
                    val result = repository.getLyrics(trackId)
                    emit((result as? DataResult.Success)?.data?.let(LyricsState::Ready) ?: LyricsState.None)
                }
            }
        }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), LyricsState.Loading)

    fun togglePlay() = controller.togglePlay()

    fun next() = controller.next()

    fun previous() = controller.previous()

    fun seekTo(positionMs: Long) = controller.seekTo(positionMs)

    fun toggleShuffle() = controller.toggleShuffle()

    fun cycleRepeat() = controller.cycleRepeat()

    fun jumpTo(index: Int) = controller.jumpTo(index)

    fun removeAt(index: Int) = controller.removeAt(index)
}
