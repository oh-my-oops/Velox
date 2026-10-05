package com.velox.app.presentation.viewmodel.music

import androidx.compose.runtime.Immutable
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.MusicController
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

enum class MusicTab { Albums, Artists, Songs, Playlists }

// One tab's list, loaded a page at a time.
@Immutable
data class MusicList<T>(
    val items: List<T> = emptyList(),
    val loaded: Boolean = false, // the first page arrived
    val loading: Boolean = false, // the first page (or a refresh) is on its way
    val loadingMore: Boolean = false,
    val endReached: Boolean = false,
    val failed: Boolean = false,
)

@Immutable
data class MusicUiState(
    val tab: MusicTab = MusicTab.Albums,
    val query: String = "", // as typed
    val search: String = "", // what the lists show, once typing pauses
    val albumSort: String = "title",
    val songSort: String = "title",
    val albums: MusicList<MusicAlbum> = MusicList(),
    val artists: MusicList<MusicArtist> = MusicList(),
    val songs: MusicList<MusicTrack> = MusicList(),
    val playlists: MusicList<MusicPlaylist> = MusicList(),
)

@OptIn(FlowPreview::class)
@HiltViewModel
class MusicViewModel @Inject constructor(
    private val repository: MusicRepository,
    controller: MusicController,
) : MusicPlaybackViewModel(controller) {

    private val _state = MutableStateFlow(MusicUiState())
    val state: StateFlow<MusicUiState> = _state.asStateFlow()

    private val jobs = mutableMapOf<MusicTab, Job>()

    init {
        // Typing reloads the lists once it pauses.
        viewModelScope.launch {
            _state.map { it.query.trim() }
                .distinctUntilChanged()
                .debounce(SEARCH_DEBOUNCE_MS)
                .collect { search ->
                    if (search == _state.value.search) return@collect
                    _state.update {
                        it.copy(search = search, albums = MusicList(), artists = MusicList(), songs = MusicList())
                    }
                    load(_state.value.tab)
                }
        }
        load(MusicTab.Albums)
    }

    fun setQuery(query: String) = _state.update { it.copy(query = query) }

    fun selectTab(tab: MusicTab) {
        _state.update { it.copy(tab = tab) }
        val list = _state.value.list(tab)
        // Playlists change on other screens: reload them on every visit.
        if (tab == MusicTab.Playlists || (!list.loaded && !list.loading)) load(tab)
    }

    fun setAlbumSort(sort: String) {
        if (sort == _state.value.albumSort) return
        _state.update { it.copy(albumSort = sort, albums = MusicList()) }
        load(MusicTab.Albums)
    }

    fun setSongSort(sort: String) {
        if (sort == _state.value.songSort) return
        _state.update { it.copy(songSort = sort, songs = MusicList()) }
        load(MusicTab.Songs)
    }

    fun refresh() = load(_state.value.tab)

    // Back from a playlist that was renamed, emptied or deleted.
    fun onResume() {
        if (_state.value.tab == MusicTab.Playlists && _state.value.playlists.loaded) load(MusicTab.Playlists)
    }

    fun loadMore() = load(_state.value.tab, more = true)

    // Shuffle-all plays a random sample, so the queue stays a sane size.
    fun shuffleAll() {
        viewModelScope.launch {
            when (val result = repository.getTracks(searchOrNull(), "random", null, SHUFFLE_ALL_SIZE, 0)) {
                is DataResult.Success -> controller.playTracks(result.data, 0, shuffle = true)
                is DataResult.Error -> message()
            }
        }
    }

    private fun searchOrNull() = _state.value.search.ifEmpty { null }

    private fun load(tab: MusicTab, more: Boolean = false) {
        when (tab) {
            MusicTab.Albums -> page(tab, more, { it.albums }, { copy(albums = it) }) { offset ->
                repository.getAlbums(searchOrNull(), _state.value.albumSort, PAGE_SIZE, offset)
            }
            MusicTab.Artists -> page(tab, more, { it.artists }, { copy(artists = it) }) { offset ->
                repository.getArtists(searchOrNull(), null, PAGE_SIZE, offset)
            }
            MusicTab.Songs -> page(tab, more, { it.songs }, { copy(songs = it) }) { offset ->
                repository.getTracks(searchOrNull(), _state.value.songSort, null, PAGE_SIZE, offset)
            }
            // Playlists come in one piece.
            MusicTab.Playlists -> page(tab, more, { it.playlists }, { copy(playlists = it) }) { offset ->
                if (offset > 0) DataResult.success(emptyList()) else repository.getPlaylists()
            }
        }
    }

    // Fetches the first page of a list (replacing it once it arrives), or the
    // next one when more is set.
    private fun <T> page(
        tab: MusicTab,
        more: Boolean,
        get: (MusicUiState) -> MusicList<T>,
        set: MusicUiState.(MusicList<T>) -> MusicUiState,
        fetch: suspend (offset: Int) -> DataResult<List<T>>,
    ) {
        val list = get(_state.value)
        if (more) {
            if (!list.loaded || list.loading || list.loadingMore || list.endReached || list.failed) return
        } else {
            jobs[tab]?.cancel()
        }
        _state.update { it.set(if (more) list.copy(loadingMore = true) else list.copy(loading = true, failed = false)) }
        jobs[tab] = viewModelScope.launch {
            val result = fetch(if (more) list.items.size else 0)
            _state.update { s ->
                val current = get(s)
                s.set(
                    when (result) {
                        is DataResult.Success -> current.copy(
                            items = if (more) current.items + result.data else result.data,
                            loaded = true,
                            loading = false,
                            loadingMore = false,
                            endReached = result.data.size < PAGE_SIZE,
                        )
                        // Shown as an error only without items; with items it
                        // just stops paging until a refresh.
                        is DataResult.Error -> current.copy(loading = false, loadingMore = false, failed = true)
                    },
                )
            }
        }
    }

    private fun MusicUiState.list(tab: MusicTab): MusicList<*> = when (tab) {
        MusicTab.Albums -> albums
        MusicTab.Artists -> artists
        MusicTab.Songs -> songs
        MusicTab.Playlists -> playlists
    }

    private companion object {
        const val PAGE_SIZE = 50
        const val SHUFFLE_ALL_SIZE = 500
        const val SEARCH_DEBOUNCE_MS = 300L
    }
}
