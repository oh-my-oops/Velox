package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import com.velox.app.ui.theme.MusicBackground
import com.velox.app.ui.theme.MusicCoverFallback
import com.velox.app.ui.theme.MusicMiniBase
import com.velox.app.ui.theme.MusicPlayerBase

// The music screens take their colour from the playing or shown cover: the
// average colour a blurhash keeps in its characters 2 to 5, mixed with the
// background like the design's CSS color-mix(in srgb, …).

private const val BASE83 = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz#$%*+,-.:;=?@[]^_{|}~"

// How strongly a cover tints what is behind it (the design's --tint).
private const val TINT = 0.55f

// The average colour of a blurhash as 0xRRGGBB, or null when it has none.
fun blurhashColor(blurhash: String?): Int? {
    if (blurhash == null || blurhash.length < 6) return null
    var value = 0
    for (char in blurhash.substring(2, 6)) {
        val digit = BASE83.indexOf(char)
        if (digit < 0) return null
        value = value * 83 + digit
    }
    return value.takeIf { it <= 0xFFFFFF }
}

fun coverColor(blurhash: String?): Color = blurhashColor(blurhash)?.let { Color(0xFF000000.toInt() or it) } ?: MusicCoverFallback

// color-mix(in srgb, a fraction, b): each sRGB channel on its own. Compose's
// lerp mixes in Oklab, which comes out lighter.
fun mix(a: Color, b: Color, fraction: Float): Color = Color(
    red = a.red * fraction + b.red * (1 - fraction),
    green = a.green * fraction + b.green * (1 - fraction),
    blue = a.blue * fraction + b.blue * (1 - fraction),
)

// The glow at the top of the Music tab (.lib-tint).
fun libraryTint(cover: Color): Brush =
    Brush.verticalGradient(listOf(mix(mix(cover, MusicBackground, TINT), MusicBackground, TINT), MusicBackground))

// Behind the hero of an album, artist or playlist page (.album-bg).
fun detailTint(cover: Color): Brush {
    val top = mix(cover, MusicBackground, TINT)
    return Brush.verticalGradient(0f to top, 0.62f to mix(top, MusicBackground, 0.4f), 1f to MusicBackground)
}

// A detail page's top bar once the hero scrolled away (.album-bar.scrolled).
fun detailBarColor(cover: Color): Color = mix(cover, MusicPlayerBase, 0.32f)

// Now Playing's background (.np-bg).
fun playerBackground(cover: Color): Brush {
    val top = mix(cover, Color.Black, TINT)
    return Brush.verticalGradient(0f to top, 0.62f to mix(top, MusicPlayerBase, 0.45f), 1f to MusicPlayerBase)
}

fun miniPlayerColor(cover: Color): Color = mix(cover, MusicMiniBase, 0.46f)

// The lyrics card on Now Playing (.panel.is-lyrics).
fun lyricsCardColor(cover: Color): Color = mix(cover, Color.Black, 0.82f)
