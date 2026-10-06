package com.velox.app.presentation.viewmodel.music

import androidx.annotation.StringRes
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.R
import com.velox.app.domain.model.DataError
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicDownloads
import com.velox.app.playback.music.MusicPlayerState
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch

// The queueing and download actions every music screen offers on its rows,
// cards and headers, plus one-shot messages (shown as toasts).
abstract class MusicPlaybackViewModel(
    protected val controller: MusicController,
    protected val downloads: MusicDownloads,
) : ViewModel() {
    val player: StateFlow<MusicPlayerState> = controller.state

    // The user's downloads, by track id.
    val downloaded: StateFlow<Map<Long, MusicDownload>> = downloads.downloads
        .map { list -> list.associateBy { it.track.id } }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), emptyMap())

    private val _messages = Channel<Int>(Channel.BUFFERED)
    val messages: Flow<Int> = _messages.receiveAsFlow()

    // Keeps the current shuffle mode, like the web player.
    fun play(tracks: List<MusicTrack>, startIndex: Int = 0) = controller.playTracks(tracks, startIndex)

    // Starts at a random track with the rest shuffled after it.
    fun shuffle(tracks: List<MusicTrack>) {
        if (tracks.isNotEmpty()) controller.playTracks(tracks, tracks.indices.random(), shuffle = true)
    }

    fun playNext(tracks: List<MusicTrack>) = controller.playNext(tracks)

    // The play button of the page whose music is playing pauses it.
    fun togglePlay() = controller.togglePlay()

    fun toggleShuffle() = controller.toggleShuffle()

    fun addToQueue(tracks: List<MusicTrack>) = controller.addToQueue(tracks)

    fun download(tracks: List<MusicTrack>) {
        viewModelScope.launch { downloads.download(tracks) }
    }

    fun removeDownloads(trackIds: Collection<Long>) {
        viewModelScope.launch { downloads.remove(trackIds) }
    }

    protected fun message(@StringRes text: Int = R.string.music_action_failed) {
        _messages.trySend(text)
    }
}

// The state of a screen that shows one album, artist or playlist.
sealed interface MusicDetailState<out T> {
    data object Loading : MusicDetailState<Nothing>

    data class Ready<T>(val data: T) : MusicDetailState<T>

    data object NotFound : MusicDetailState<Nothing>

    data object Failed : MusicDetailState<Nothing>
}

fun <T> DataResult<T>.toDetailState(): MusicDetailState<T> = when (this) {
    is DataResult.Success -> MusicDetailState.Ready(data)
    is DataResult.Error ->
        if (error.kind == DataError.Kind.NotFound) MusicDetailState.NotFound else MusicDetailState.Failed
}
