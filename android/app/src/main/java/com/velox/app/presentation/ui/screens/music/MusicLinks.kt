package com.velox.app.presentation.ui.screens.music

import androidx.compose.runtime.Stable

// Where the library's cards lead.
@Stable
class MusicLinks(
    val album: (Long) -> Unit,
    val artist: (Long) -> Unit,
    val playlist: (Long) -> Unit,
    val newPlaylist: () -> Unit,
)
