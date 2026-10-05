package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicAlbumDetail
import com.velox.app.domain.model.music.MusicArtistDetail
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.MusicController
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

@HiltViewModel
class MusicAlbumViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val repository: MusicRepository,
    controller: MusicController,
) : MusicPlaybackViewModel(controller) {
    private val albumId: Long = checkNotNull(savedStateHandle["albumId"])

    private val _state = MutableStateFlow<MusicDetailState<MusicAlbumDetail>>(MusicDetailState.Loading)
    val state: StateFlow<MusicDetailState<MusicAlbumDetail>> = _state.asStateFlow()

    init {
        load()
    }

    fun load() {
        _state.value = MusicDetailState.Loading
        viewModelScope.launch { _state.value = repository.getAlbum(albumId).toDetailState() }
    }
}

@HiltViewModel
class MusicArtistViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val repository: MusicRepository,
    controller: MusicController,
) : MusicPlaybackViewModel(controller) {
    private val artistId: Long = checkNotNull(savedStateHandle["artistId"])

    private val _state = MutableStateFlow<MusicDetailState<MusicArtistDetail>>(MusicDetailState.Loading)
    val state: StateFlow<MusicDetailState<MusicArtistDetail>> = _state.asStateFlow()

    init {
        load()
    }

    fun load() {
        _state.value = MusicDetailState.Loading
        viewModelScope.launch { _state.value = repository.getArtist(artistId).toDetailState() }
    }

    // Queues up to ARTIST_QUEUE_SIZE of the artist's songs, album by album.
    fun playArtist(shuffle: Boolean) {
        viewModelScope.launch {
            when (val result = repository.getTracks(null, "album", artistId, ARTIST_QUEUE_SIZE, 0)) {
                is DataResult.Success -> if (shuffle) shuffle(result.data) else play(result.data)
                is DataResult.Error -> message()
            }
        }
    }

    private companion object {
        const val ARTIST_QUEUE_SIZE = 500
    }
}
