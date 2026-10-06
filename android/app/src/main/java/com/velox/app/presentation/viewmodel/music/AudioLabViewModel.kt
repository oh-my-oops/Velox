package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.data.local.AudioPrefsManager
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.model.music.Headphone
import com.velox.app.domain.model.music.HeadphoneEq
import com.velox.app.domain.repository.music.MusicRepository
import com.velox.app.playback.music.AudioOutputMonitor
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.FlowPreview
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.debounce
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

// Finding a headphone model to load its AutoEq profile.
data class HeadphoneSearch(
    val open: Boolean = false, // shown on its own while no headphone is chosen
    val query: String = "",
    val results: List<Headphone> = emptyList(),
    val searching: Boolean = false,
    val error: String? = null,
    val choosing: String? = null, // the path whose profile is loading
)

// What the Audio Lab sections can change: the settings (a change to them),
// and the headphone search.
interface AudioLabActions {
    fun update(change: (AudioLab) -> AudioLab)

    fun setSearchOpen(open: Boolean)

    fun setQuery(query: String)

    fun choose(headphone: Headphone)
}

// The Audio Lab of the sound panel: the settings of the output playing now.
@OptIn(FlowPreview::class)
@HiltViewModel
class AudioLabViewModel @Inject constructor(
    private val repository: MusicRepository,
    private val audioPrefs: AudioPrefsManager,
    outputs: AudioOutputMonitor,
) : ViewModel(), AudioLabActions {
    private val output = outputs.current

    val lab: StateFlow<AudioLab> = combine(output, audioPrefs.labs) { output, labs -> labs[output.key] ?: AudioLab() }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), AudioLab())

    private val _search = MutableStateFlow(HeadphoneSearch())
    val search: StateFlow<HeadphoneSearch> = _search.asStateFlow()

    init {
        // Searches once typing pauses.
        viewModelScope.launch {
            _search.map { it.query }.distinctUntilChanged().debounce(SEARCH_DELAY_MS).collectLatest { query ->
                if (query.isBlank()) {
                    _search.update { it.copy(results = emptyList()) }
                    return@collectLatest
                }
                val result = repository.searchHeadphones(query.trim())
                _search.update {
                    // Typing on while it ran starts another search.
                    if (it.query != query) return@update it
                    when (result) {
                        is DataResult.Success -> it.copy(results = result.data, searching = false)
                        is DataResult.Error -> it.copy(results = emptyList(), searching = false, error = result.error.message)
                    }
                }
            }
        }
    }

    // Shows the search, or closes it and forgets it.
    override fun setSearchOpen(open: Boolean) = _search.update { if (open) it.copy(open = true) else HeadphoneSearch() }

    override fun setQuery(query: String) = _search.update {
        if (query == it.query) it else it.copy(query = query, searching = query.isNotBlank(), error = null)
    }

    override fun choose(headphone: Headphone) {
        if (_search.value.choosing != null) return
        _search.update { it.copy(choosing = headphone.path, error = null) }
        viewModelScope.launch {
            when (val result = repository.getHeadphoneProfile(headphone.path)) {
                is DataResult.Success -> {
                    val profile = result.data
                    update {
                        it.copy(
                            headphone = HeadphoneEq(
                                profile.name,
                                headphone.source,
                                headphone.path,
                                profile.preamp,
                                profile.filters,
                            ),
                        )
                    }
                    _search.value = HeadphoneSearch()
                }
                is DataResult.Error -> _search.update { it.copy(choosing = null, error = result.error.message) }
            }
        }
    }

    // Changes the settings of the output playing now.
    override fun update(change: (AudioLab) -> AudioLab) = audioPrefs.updateLab(output.value.key, change)

    private companion object {
        const val SEARCH_DELAY_MS = 300L
    }
}
