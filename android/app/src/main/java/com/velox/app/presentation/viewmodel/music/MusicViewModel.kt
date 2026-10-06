package com.velox.app.presentation.viewmodel.music

import androidx.compose.runtime.Immutable
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicQuality
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicDownloads
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.Job
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

enum class MusicTab { All, Albums, Artists, Songs, Playlists, History }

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
    val tab: MusicTab = MusicTab.All,
    val query: String = "", // as typed
    val search: String = "", // what the lists show, once typing pauses
    val albumSort: String = "title",
    val songSort: String = "title",
    val artistSort: String = "name", // or "added"
    val playlistSort: String = "updated", // or "name"; sorted on the device
    val albumQuality: MusicQuality? = null, // null: every format
    val songQuality: MusicQuality? = null,
    val historySort: String = "recent", // or "most_played"
    val albums: MusicList<MusicAlbum> = MusicList(),
    val artists: MusicList<MusicArtist> = MusicList(),
    val songs: MusicList<MusicTrack> = MusicList(),
    val playlists: MusicList<MusicPlaylist> = MusicList(),
    val history: MusicList<MusicTrack> = MusicList(),
    val home: MusicHome = MusicHome(),
)

// What the Music tab's lists ask of MusicViewModel.
interface MusicLibraryActions {
    fun setQuery(query: String)

    fun seeAll(tab: MusicTab)

    fun setAlbumSort(sort: String)

    fun setAlbumQuality(quality: MusicQuality?)

    fun setArtistSort(sort: String)

    fun setSongSort(sort: String)

    fun setSongQuality(quality: MusicQuality?)

    fun setPlaylistSort(sort: String)

    fun setHistorySort(sort: String)

    fun clearHistory()

    fun shuffleAll()

    fun loadMore()

    fun refresh()
}

@OptIn(FlowPreview::class)
@HiltViewModel
class MusicViewModel @Inject constructor(
    private val repository: MusicRepository,
    controller: MusicController,
    downloads: MusicDownloads,
) : MusicPlaybackViewModel(controller, downloads), MusicLibraryActions {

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
                    // A list still loading for the old search mustn't fill in later.
                    listOf(MusicTab.Albums, MusicTab.Artists, MusicTab.Songs).forEach { jobs[it]?.cancel() }
                    _state.update {
                        it.copy(search = search, albums = MusicList(), artists = MusicList(), songs = MusicList())
                    }
                    load(_state.value.tab)
                }
        }
        load(MusicTab.All)
    }

    override fun setQuery(query: String) = _state.update { it.copy(query = query) }

    fun selectTab(tab: MusicTab) {
        _state.update { it.copy(tab = tab) }
        val list = _state.value.list(tab)
        val unloaded = list != null && !list.loaded && !list.loading
        if (tab.reloadsOnVisit() || unloaded) load(tab)
    }

    // "See all" on a shelf of the All tab: the tab, in the shelf's order.
    override fun seeAll(tab: MusicTab) {
        _state.update {
            when {
                tab == MusicTab.Albums && it.albumSort != "added" -> it.copy(albumSort = "added", albums = MusicList())
                tab == MusicTab.History && it.historySort != "most_played" ->
                    it.copy(historySort = "most_played", history = MusicList())
                else -> it
            }
        }
        selectTab(tab)
    }

    override fun setAlbumSort(sort: String) {
        if (sort == _state.value.albumSort) return
        _state.update { it.copy(albumSort = sort, albums = MusicList()) }
        load(MusicTab.Albums)
    }

    override fun setSongSort(sort: String) {
        if (sort == _state.value.songSort) return
        _state.update { it.copy(songSort = sort, songs = MusicList()) }
        load(MusicTab.Songs)
    }

    override fun setArtistSort(sort: String) {
        if (sort == _state.value.artistSort) return
        _state.update { it.copy(artistSort = sort, artists = MusicList()) }
        load(MusicTab.Artists)
    }

    override fun setPlaylistSort(sort: String) = _state.update { it.copy(playlistSort = sort) }

    override fun setHistorySort(sort: String) {
        if (sort == _state.value.historySort) return
        _state.update { it.copy(historySort = sort, history = MusicList()) }
        load(MusicTab.History)
    }

    override fun clearHistory() {
        viewModelScope.launch {
            when (repository.clearPlays()) {
                is DataResult.Success -> load(MusicTab.History)
                is DataResult.Error -> message()
            }
        }
    }

    override fun setAlbumQuality(quality: MusicQuality?) {
        if (quality == _state.value.albumQuality) return
        _state.update { it.copy(albumQuality = quality, albums = MusicList()) }
        load(MusicTab.Albums)
    }

    override fun setSongQuality(quality: MusicQuality?) {
        if (quality == _state.value.songQuality) return
        _state.update { it.copy(songQuality = quality, songs = MusicList()) }
        load(MusicTab.Songs)
    }

    override fun refresh() = load(_state.value.tab)

    // Back from a playlist that was renamed, emptied or deleted, or from the
    // player.
    fun onResume() {
        val state = _state.value
        val loaded = state.list(state.tab)?.loaded ?: state.home.loaded
        if (state.tab.reloadsOnVisit() && loaded) load(state.tab)
    }

    // Playlists change on other screens, and plays are added while listening.
    private fun MusicTab.reloadsOnVisit() = this == MusicTab.All || this == MusicTab.Playlists || this == MusicTab.History

    override fun loadMore() = load(_state.value.tab, more = true)

    // Shuffle-all plays a random sample, so the queue stays a sane size.
    override fun shuffleAll() {
        viewModelScope.launch {
            val quality = _state.value.songQuality
            when (val result = repository.getTracks(searchOrNull(), "random", null, SHUFFLE_ALL_SIZE, 0, quality)) {
                is DataResult.Success -> controller.playTracks(result.data, 0, shuffle = true)
                is DataResult.Error -> message()
            }
        }
    }

    private fun searchOrNull() = _state.value.search.ifEmpty { null }

    private fun load(tab: MusicTab, more: Boolean = false) {
        when (tab) {
            MusicTab.All -> if (!more) loadHome()
            MusicTab.Albums -> page(tab, more, { it.albums }, { copy(albums = it) }) { offset ->
                repository.getAlbums(searchOrNull(), _state.value.albumSort, PAGE_SIZE, offset, _state.value.albumQuality)
            }
            MusicTab.Artists -> page(tab, more, { it.artists }, { copy(artists = it) }) { offset ->
                repository.getArtists(searchOrNull(), _state.value.artistSort, PAGE_SIZE, offset)
            }
            MusicTab.Songs -> page(tab, more, { it.songs }, { copy(songs = it) }) { offset ->
                repository.getTracks(searchOrNull(), _state.value.songSort, null, PAGE_SIZE, offset, _state.value.songQuality)
            }
            // Playlists come in one piece.
            MusicTab.Playlists -> page(tab, more, { it.playlists }, { copy(playlists = it) }) { offset ->
                if (offset > 0) DataResult.success(emptyList()) else repository.getPlaylists()
            }
            MusicTab.History -> page(tab, more, { it.history }, { copy(history = it) }) { offset ->
                // A reload (as when back from the player) gets every row already
                // shown, so the list doesn't jump back to its first page.
                val limit = if (offset == 0) maxOf(PAGE_SIZE, _state.value.history.items.size) else PAGE_SIZE
                repository.getTracks(null, _state.value.historySort, null, limit, offset)
            }
        }
    }

    // Keeps showing the shelves already there while they reload.
    private fun loadHome() {
        jobs[MusicTab.All]?.cancel()
        _state.update { it.copy(home = it.home.copy(loading = true, failed = false)) }
        jobs[MusicTab.All] = viewModelScope.launch {
            val home = loadMusicHome(repository)
            _state.update { it.copy(home = home ?: it.home.copy(loading = false, failed = true)) }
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
            // A load replaced while waiting gets its cancellation back as an
            // error: it mustn't mark the new list as failed.
            ensureActive()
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

    // Null for the All tab, which has shelves instead of one list.
    private fun MusicUiState.list(tab: MusicTab): MusicList<*>? = when (tab) {
        MusicTab.All -> null
        MusicTab.Albums -> albums
        MusicTab.Artists -> artists
        MusicTab.Songs -> songs
        MusicTab.Playlists -> playlists
        MusicTab.History -> history
    }

    private companion object {
        const val PAGE_SIZE = 50
        const val SHUFFLE_ALL_SIZE = 500
        const val SEARCH_DEBOUNCE_MS = 300L
    }
}
