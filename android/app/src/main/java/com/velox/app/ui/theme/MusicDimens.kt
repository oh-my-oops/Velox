package com.velox.app.ui.theme

import androidx.compose.ui.unit.dp

// Sizes of the music screens (designs/music-screen/styles.css, 1 CSS px = 1 dp).
object MusicDimens {
    // Screens at least this wide (dp) get the tablet layout.
    const val WIDE_MIN_WIDTH = 900

    val Gutter = 24.dp
    val GutterWide = 32.dp
    val Card = 176.dp // album, artist and playlist cards
    val CoverRadius = 6.dp
    val RowRadius = 6.dp
    val MiniPlayer = 56.dp
    val MiniPlayerWide = 64.dp
    val LibraryTint = 360.dp // the cover-coloured glow at the top of the Music tab
    val DetailTint = 560.dp // the same behind an album, artist or playlist hero
}
