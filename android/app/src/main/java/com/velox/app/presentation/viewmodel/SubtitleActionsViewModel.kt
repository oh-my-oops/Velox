package com.velox.app.presentation.viewmodel

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.PlaybackInfoParams
import com.velox.app.domain.repository.MediaRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class SubtitleActionsUiState(
    /** Which media the sheet is acting on; null when nothing is open. */
    val mediaId: Int? = null,
    val showSearch: Boolean = false,
    val isSearching: Boolean = false,
    val results: List<SubtitleSearchResultUi> = emptyList(),
    val lang: String = "vi",
    val isDownloading: Boolean = false,
    val isUploading: Boolean = false,
    val error: String? = null,
    // Subtitle manager
    val showManager: Boolean = false,
    val isLoadingSubtitles: Boolean = false,
    val subtitles: List<ManagedSubtitleUi> = emptyList(),
    /** Id currently being deleted, so only that row shows progress. */
    val deletingId: Int? = null,
    /**
     * Why the last delete failed, shown inside the manager itself. The manager is a
     * dialog and stays open afterwards, so a snackbar would come up behind its scrim
     * — the message has to live where the action happened.
     *
     * Nothing is reported on success: the row leaving the list says it already.
     */
    val deleteError: String? = null,
)

data class ManagedSubtitleUi(
    val id: Int,
    val label: String,
    val language: String,
    val format: String?,
    /** True only for this user's own upload; nothing else offers a delete. */
    val isOwnUpload: Boolean,
)

/**
 * Subtitle search and upload for the detail screens.
 *
 * Kept out of MediaDetailViewModel and SeriesDetailViewModel because both need
 * exactly this and neither has room for it. The target media is passed per call
 * rather than read from SavedStateHandle, since the series screen drives it from
 * whichever episode row the user tapped.
 */
@HiltViewModel
class SubtitleActionsViewModel @Inject constructor(
    private val mediaRepository: MediaRepository,
) : ViewModel() {

    private val _uiState = MutableStateFlow(SubtitleActionsUiState())
    val uiState: StateFlow<SubtitleActionsUiState> = _uiState.asStateFlow()

    fun openSearch(mediaId: Int) {
        _uiState.value = SubtitleActionsUiState(mediaId = mediaId, showSearch = true)
    }

    fun closeSearch() {
        _uiState.update { it.copy(showSearch = false) }
    }

    fun consumeError() {
        _uiState.update { it.copy(error = null) }
    }

    /** A blank [query] lets the server derive one from the media's metadata. */
    fun search(lang: String, query: String) {
        val mediaId = _uiState.value.mediaId ?: return
        _uiState.update {
            it.copy(isSearching = true, lang = lang, results = emptyList(), error = null)
        }
        viewModelScope.launch {
            mediaRepository.searchSubtitles(mediaId, lang, query)
                .onSuccess { results ->
                    _uiState.update { state ->
                        state.copy(
                            isSearching = false,
                            results = results.map { result ->
                                SubtitleSearchResultUi(
                                    id = result.externalId,
                                    title = result.title,
                                    lang = result.language,
                                    hi = result.hi,
                                    aiTranslated = result.aiTranslated,
                                )
                            },
                        )
                    }
                }
                .onFailure { error ->
                    _uiState.update {
                        it.copy(isSearching = false, error = error.message ?: "Subtitle search failed")
                    }
                }
        }
    }

    /** [onDone] receives null on success, or the reason it failed. */
    fun download(
        provider: String,
        externalId: String,
        language: String,
        onDone: (String?) -> Unit,
    ) {
        val mediaId = _uiState.value.mediaId ?: return
        _uiState.update { it.copy(isDownloading = true, error = null) }
        viewModelScope.launch {
            mediaRepository.downloadSubtitle(mediaId, provider, externalId, language)
                .onSuccess {
                    _uiState.update { it.copy(isDownloading = false, showSearch = false) }
                    onDone(null)
                }
                .onFailure { error ->
                    val reason = error.message ?: "Subtitle download failed."
                    _uiState.update { it.copy(isDownloading = false, error = reason) }
                    onDone(reason)
                }
        }
    }

    /**
     * Uploads a picked file. Unlike search this needs no open sheet, so the
     * caller supplies the media id directly. [onDone] receives null on success,
     * or the reason it failed — reading it from state instead would hand the
     * caller whatever value its composition captured, not this attempt's.
     */
    fun upload(
        mediaId: Int,
        fileName: String,
        bytes: ByteArray,
        language: String,
        title: String?,
        isShared: Boolean,
        onDone: (String?) -> Unit,
    ) {
        _uiState.update { it.copy(isUploading = true, error = null) }
        viewModelScope.launch {
            mediaRepository.uploadSubtitle(mediaId, fileName, bytes, language, title, isShared)
                .onSuccess {
                    _uiState.update { it.copy(isUploading = false) }
                    onDone(null)
                }
                .onFailure { error ->
                    // The backend states exactly why it was rejected; surface that.
                    val reason = error.message ?: "Subtitle upload failed."
                    _uiState.update { it.copy(isUploading = false, error = reason) }
                    onDone(reason)
                }
        }
    }

    /** Opens the manager for [mediaId] and loads that title's subtitles. */
    fun openManager(mediaId: Int) {
        _uiState.value = SubtitleActionsUiState(mediaId = mediaId, showManager = true)
        loadSubtitles(mediaId)
    }

    fun closeManager() {
        _uiState.update { it.copy(showManager = false, subtitles = emptyList()) }
    }

    /**
     * Deletes a subtitle, then reloads so the list reflects what the server
     * actually kept rather than what the UI assumed.
     */
    fun deleteSubtitle(subtitleId: Int, onDone: (String?) -> Unit) {
        val mediaId = _uiState.value.mediaId ?: return
        _uiState.update {
            it.copy(deletingId = subtitleId, error = null, deleteError = null)
        }
        viewModelScope.launch {
            mediaRepository.deleteSubtitle(subtitleId)
                .onSuccess {
                    _uiState.update { it.copy(deletingId = null) }
                    loadSubtitles(mediaId)
                    onDone(null)
                }
                .onFailure { error ->
                    val reason = error.message ?: "Failed to delete subtitle."
                    _uiState.update {
                        it.copy(deletingId = null, error = reason, deleteError = reason)
                    }
                    onDone(reason)
                }
        }
    }

    // The playback response is what carries is_own_upload, so the manager reads its
    // list from there rather than from a separate subtitle endpoint.
    //
    // The server orders subtitles by language, which buries an upload wherever its
    // language falls in the alphabet — a Vietnamese upload lands past a dozen system
    // tracks, off the bottom of the dialog. Own uploads are the only rows this screen
    // can act on, so they are lifted to the top. sortedByDescending is stable, which
    // keeps the server's language order inside each group.
    private fun loadSubtitles(mediaId: Int) {
        _uiState.update { it.copy(isLoadingSubtitles = true) }
        viewModelScope.launch {
            mediaRepository.getPlaybackInfo(mediaId, PlaybackInfoParams())
                .onSuccess { info ->
                    _uiState.update { state ->
                        state.copy(
                            isLoadingSubtitles = false,
                            subtitles = info.subtitleTracks.map { track ->
                                ManagedSubtitleUi(
                                    id = track.id,
                                    label = track.label,
                                    language = track.language,
                                    format = track.format,
                                    isOwnUpload = track.isOwnUpload,
                                )
                            }.sortedByDescending { it.isOwnUpload },
                        )
                    }
                }
                .onFailure { error ->
                    _uiState.update {
                        it.copy(
                            isLoadingSubtitles = false,
                            error = error.message ?: "Could not load subtitles.",
                        )
                    }
                }
        }
    }
}
