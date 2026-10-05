package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.repository.music.MusicRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class AddToPlaylistUiState(
    val playlists: List<MusicPlaylist>? = null, // null while loading
    val busy: Boolean = false,
)

sealed interface AddToPlaylistResult {
    data class Added(val playlistName: String) : AddToPlaylistResult

    data object Failed : AddToPlaylistResult
}

// Adds tracks to an existing playlist or a new one.
@HiltViewModel
class MusicAddToPlaylistViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val repository: MusicRepository,
) : ViewModel() {
    private val trackIds: List<Long> = savedStateHandle.get<String>("trackIds").orEmpty()
        .split(',')
        .mapNotNull { it.toLongOrNull() }

    private val _state = MutableStateFlow(AddToPlaylistUiState())
    val state: StateFlow<AddToPlaylistUiState> = _state.asStateFlow()

    private val _results = Channel<AddToPlaylistResult>(Channel.BUFFERED)
    val results: Flow<AddToPlaylistResult> = _results.receiveAsFlow()

    init {
        viewModelScope.launch {
            // Without the list a new playlist can still be made.
            val playlists = (repository.getPlaylists() as? DataResult.Success)?.data.orEmpty()
            _state.update { it.copy(playlists = playlists) }
        }
    }

    fun create(name: String) = submit(name.trim()) { repository.createPlaylist(name.trim(), trackIds) }

    fun add(playlist: MusicPlaylist) = submit(playlist.name) { repository.addToPlaylist(playlist.id, trackIds) }

    private fun submit(playlistName: String, action: suspend () -> DataResult<*>) {
        if (_state.value.busy) return
        _state.update { it.copy(busy = true) }
        viewModelScope.launch {
            val result = action()
            _state.update { it.copy(busy = false) }
            _results.send(
                if (result is DataResult.Success) AddToPlaylistResult.Added(playlistName) else AddToPlaylistResult.Failed,
            )
        }
    }
}
