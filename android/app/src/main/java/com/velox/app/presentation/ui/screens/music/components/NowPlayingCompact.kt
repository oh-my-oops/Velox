package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.min
import com.velox.app.playback.music.MusicQueueItem

// The parts of the compact player (phone, tablet held upright), as Apple
// Music does it: the cover with nothing under it, or a panel in its place
// with the cover shrunk into the header.

// The cover, as large as the room left over allows.
@Composable
fun NowPlayingFittedCover(artworkUrl: String?, modifier: Modifier = Modifier) {
    BoxWithConstraints(modifier = modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
        // NowPlayingCover has 8dp above it.
        Column(modifier = Modifier.width(min(maxWidth, maxHeight - 8.dp).coerceAtLeast(0.dp))) {
            NowPlayingCover(artworkUrl)
        }
    }
}

// A small cover beside the title, while a panel has the cover's place.
@Composable
fun NowPlayingHeader(current: MusicQueueItem, onArtistClick: (Long) -> Unit, onAddToPlaylist: () -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        MusicArtwork(current.artworkUrl, Modifier.size(56.dp), radius = 4.dp)
        NowPlayingTitle(current, onArtistClick, onAddToPlaylist, Modifier.weight(1f))
    }
}

// Lyrics, Up next and Sound as icons under the buttons; the open one sits on
// a white circle. Tapping it again brings the cover back.
@Composable
fun <T> PanelIconTabs(
    options: List<Triple<T, ImageVector, String>>,
    selected: T?,
    onSelect: (T) -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier.widthIn(max = 420.dp).fillMaxWidth().padding(top = 12.dp),
        horizontalArrangement = Arrangement.SpaceEvenly,
    ) {
        options.forEach { (value, icon, label) ->
            val on = value == selected
            Box(
                modifier = Modifier
                    .size(48.dp)
                    .clip(CircleShape)
                    .background(if (on) Color.White else Color.Transparent)
                    .selectable(selected = on, role = Role.Tab, onClick = { onSelect(value) })
                    .semantics { contentDescription = label },
                contentAlignment = Alignment.Center,
            ) {
                Icon(icon, contentDescription = null, tint = if (on) Color.Black else Color.White.copy(alpha = 0.8f), modifier = Modifier.size(24.dp))
            }
        }
    }
}
