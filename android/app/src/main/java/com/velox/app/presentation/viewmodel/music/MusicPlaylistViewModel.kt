package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicPlaylistDetail
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicDownloads
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import javax.inject.Inject

@HiltViewModel
class MusicPlaylistViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val repository: MusicRepository,
    controller: MusicController,
    downloads: MusicDownloads,
) : MusicPlaybackViewModel(controller, downloads) {
    private val playlistId: Long = checkNotNull(savedStateHandle["playlistId"])

    private val _state = MutableStateFlow<MusicDetailState<MusicPlaylistDetail>>(MusicDetailState.Loading)
    val state: StateFlow<MusicDetailState<MusicPlaylistDetail>> = _state.asStateFlow()

    // Fires once the playlist is deleted, to leave its screen.
    private val _deleted = Channel<Unit>(Channel.CONFLATED)
    val deleted: Flow<Unit> = _deleted.receiveAsFlow()

    private var loadJob: Job? = null
    private val mutations = Mutex()
    private var pendingMutations = 0

    // Called on every resume: tracks may have been added from another
    // screen. The list stays up while it reloads.
    fun refresh() {
        if (_state.value !is MusicDetailState.Ready) _state.value = MusicDetailState.Loading
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            val result = repository.getPlaylist(playlistId).toDetailState()
            if (result is MusicDetailState.Ready || _state.value !is MusicDetailState.Ready) _state.value = result
        }
    }

    fun rename(name: String) = mutate { repository.renamePlaylist(playlistId, name.trim()) }

    fun delete() {
        viewModelScope.launch {
            when (repository.deletePlaylist(playlistId)) {
                is DataResult.Success -> _deleted.trySend(Unit)
                is DataResult.Error -> message()
            }
        }
    }

    fun remove(itemId: Long) = mutate { repository.removeFromPlaylist(playlistId, itemId) }

    // Moves an item while it's dragged; saveOrder stores the result.
    fun move(fromItemId: Long, toItemId: Long) {
        // A reload landing mid-drag would put the old order back.
        loadJob?.cancel()
        _state.update { state ->
            val detail = (state as? MusicDetailState.Ready)?.data ?: return@update state
            val items = detail.items.toMutableList()
            val from = items.indexOfFirst { it.itemId == fromItemId }
            val to = items.indexOfFirst { it.itemId == toItemId }
            if (from < 0 || to < 0) return@update state
            items.add(to, items.removeAt(from))
            MusicDetailState.Ready(detail.copy(items = items))
        }
    }

    fun saveOrder() {
        val items = (_state.value as? MusicDetailState.Ready)?.data?.items ?: return
        mutate { repository.reorderPlaylist(playlistId, items.map { it.itemId }) }
    }

    // Runs changes one at a time, then reloads once the last is through (an
    // earlier reload could undo a later drag). On failure the reload also
    // undoes what the screen already shows.
    private fun mutate(change: suspend () -> DataResult<Unit>) {
        pendingMutations++
        viewModelScope.launch {
            if (mutations.withLock { change() } is DataResult.Error) message()
            if (--pendingMutations == 0) refresh()
        }
    }
}
