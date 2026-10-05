package com.velox.app.presentation.ui.components

// The library types the server knows, as the web's Settings → Libraries lists them.
internal val LIBRARY_TYPES = listOf(
    "movies" to "Movies",
    "tvshows" to "TV Shows",
    "anime" to "Anime",
    "mixed" to "Mixed",
    "music" to "Music",
)

internal fun libraryTypeLabel(type: String): String = LIBRARY_TYPES.firstOrNull { it.first == type }?.second ?: "Mixed"
