package com.velox.app.presentation.viewmodel.music

import androidx.lifecycle.viewModelScope
import com.velox.app.domain.model.music.DownloadedAlbum
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.domain.model.music.byAlbum
import com.velox.app.playback.music.MusicController
import com.velox.app.playback.music.MusicDownloads
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import javax.inject.Inject

@HiltViewModel
class MusicDownloadsViewModel @Inject constructor(
    controller: MusicController,
    downloads: MusicDownloads,
) : MusicPlaybackViewModel(controller, downloads) {
    // The songs ready to play, by album.
    val albums: StateFlow<List<DownloadedAlbum>> = downloads.downloads
        .map { list -> list.filter { it.state == MusicDownloadState.Done }.byAlbum() }
        .stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), emptyList())

    fun retryFailed() = download(downloads.downloads.value.filter { it.state == MusicDownloadState.Failed }.map { it.track })

    // Cancels the downloads that haven't finished.
    fun stopUnfinished() = removeDownloads(
        downloads.downloads.value
            .filter { it.state == MusicDownloadState.Queued || it.state == MusicDownloadState.Downloading }
            .map { it.track.id },
    )
}
