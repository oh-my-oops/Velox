package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.layout.layout
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.playback.music.MusicQueueItem
import com.velox.app.presentation.ui.components.LucideIcons

// What sits under the cover on a tablet: title, format, seek bar and buttons.
private val UNDER_COVER = 256.dp

// The panels' height on a phone, where they scroll with the player.
private val PANEL_HEIGHT = 560.dp

// The least height (under the bar) for the compact player; the cover shrinks
// to fit, so below this it would get too small.
private val COMPACT_MIN_HEIGHT = 520.dp

// How wide the compact player gets on a tablet held upright.
private val COMPACT_MAX_WIDTH = 600.dp

private val White72 = Color.White.copy(alpha = 0.72f)

// Phone and tablet held upright: compact, one screen with no scrolling.
// Phone on its side (too short for that): the player, then the panels under
// it, all scrolling. Wide: the player on the left, its cover as large as the
// height allows, and the panels filling the right (.np-body).
@Composable
fun NowPlayingLayout(
    bar: @Composable () -> Unit,
    main: @Composable ColumnScope.() -> Unit,
    side: @Composable ColumnScope.() -> Unit,
    compact: @Composable ColumnScope.() -> Unit,
) {
    Column(modifier = Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding()) {
        bar()
        if (isWideLayout()) {
            BoxWithConstraints(
                modifier = Modifier.weight(1f).fillMaxWidth().padding(start = 40.dp, end = 40.dp, top = 4.dp, bottom = 28.dp),
            ) {
                val height = maxHeight
                val width = (height - UNDER_COVER).coerceIn(260.dp, 440.dp)
                Row(modifier = Modifier.fillMaxSize(), horizontalArrangement = Arrangement.spacedBy(48.dp)) {
                    // Centred in its column; it scrolls if large text makes it taller.
                    Column(
                        modifier = Modifier.weight(1f).verticalScroll(rememberScrollState()).heightIn(min = height),
                        verticalArrangement = Arrangement.Center,
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Column(modifier = Modifier.widthIn(max = width).fillMaxWidth(), content = main)
                    }
                    Column(modifier = Modifier.weight(1.12f).fillMaxHeight(), content = side)
                }
            }
        } else {
            BoxWithConstraints(modifier = Modifier.weight(1f).fillMaxWidth()) {
                if (maxHeight >= COMPACT_MIN_HEIGHT) {
                    Column(
                        modifier = Modifier.fillMaxSize().padding(start = musicGutter(), end = musicGutter(), top = 8.dp, bottom = 12.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Column(modifier = Modifier.widthIn(max = COMPACT_MAX_WIDTH).fillMaxWidth().weight(1f), content = compact)
                    }
                } else {
                    Column(
                        modifier = Modifier
                            .fillMaxSize()
                            .verticalScroll(rememberScrollState())
                            .padding(start = musicGutter(), end = musicGutter(), top = 8.dp, bottom = 32.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Column(modifier = Modifier.widthIn(max = 520.dp).fillMaxWidth(), content = main)
                        Column(modifier = Modifier.widthIn(max = 520.dp).fillMaxWidth().padding(top = 28.dp), content = side)
                    }
                }
            }
        }
    }
}

// Close, the album playing, and a menu (.np-bar).
@Composable
fun NowPlayingBar(
    current: MusicQueueItem,
    onClose: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: () -> Unit,
) {
    val goToAlbum = stringResource(R.string.music_action_go_to_album)
    val goToArtist = stringResource(R.string.music_action_go_to_artist)
    val addToPlaylist = stringResource(R.string.music_action_add_to_playlist)
    val artistId = current.artistId
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = musicGutter() - 8.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        MusicIconButton(LucideIcons.ChevronDown, stringResource(R.string.music_player_close), onClose, iconSize = 28.dp)
        Column(
            modifier = Modifier
                .weight(1f)
                .clip(RoundedCornerShape(6.dp))
                .clickable(onClickLabel = goToAlbum) { onAlbumClick(current.albumId) },
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Text(
                text = stringResource(R.string.music_player_from_album).uppercase(),
                color = White72,
                fontSize = 11.sp,
                lineHeight = 14.sp,
                fontWeight = FontWeight.SemiBold,
                letterSpacing = 1.5.sp,
                maxLines = 1,
            )
            Text(
                text = current.album,
                color = Color.White,
                fontSize = 14.sp,
                lineHeight = 18.sp,
                fontWeight = FontWeight.Bold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        MusicMoreButton(
            items = listOfNotNull(
                menuItem(goToAlbum, LucideIcons.Album) { onAlbumClick(current.albumId) },
                artistId?.let { id -> menuItem(goToArtist, LucideIcons.Person) { onArtistClick(id) } },
                menuItem(addToPlaylist, LucideIcons.PlaylistAdd, onClick = onAddToPlaylist),
            ),
            iconSize = 24.dp,
            tint = Color.White,
        )
    }
}

// The cover, big, with a deep shadow (.np-cover).
@Composable
fun NowPlayingCover(artworkUrl: String?) {
    val shape = RoundedCornerShape(8.dp)
    MusicArtwork(artworkUrl, Modifier.padding(top = 8.dp).fillMaxWidth().shadow(32.dp, shape), radius = 8.dp)
}

// Title and artist, and a ring with a plus adding the song to a playlist
// (.np-title-row).
@Composable
fun NowPlayingTitle(
    current: MusicQueueItem,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier.fillMaxWidth(),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = current.title,
                color = Color.White,
                fontSize = 24.sp,
                lineHeight = 29.sp,
                fontWeight = FontWeight.ExtraBold,
                letterSpacing = (-0.48).sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            val artistId = current.artistId
            Text(
                text = current.artist,
                color = White72,
                fontSize = 16.sp,
                lineHeight = 20.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier
                    .padding(top = 2.dp)
                    .then(if (artistId != null) Modifier.clickable(role = Role.Button) { onArtistClick(artistId) } else Modifier),
            )
        }
        // A 40dp target around the 32dp ring.
        Box(
            modifier = Modifier.size(40.dp).clip(CircleShape).clickable(role = Role.Button, onClick = onAddToPlaylist),
            contentAlignment = Alignment.Center,
        ) {
            Box(
                modifier = Modifier.size(32.dp).border(2.dp, Color.White.copy(alpha = 0.7f), CircleShape),
                contentAlignment = Alignment.Center,
            ) {
                Icon(
                    LucideIcons.Add,
                    contentDescription = stringResource(R.string.music_action_add_to_playlist),
                    tint = Color.White,
                    modifier = Modifier.size(18.dp),
                )
            }
        }
    }
}

// The format and the sleep timer, reaching into the margins so their text
// lines up with the title (.np-meta-row).
@Composable
fun NowPlayingMetaRow(content: @Composable RowScope.() -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(top = 10.dp, bottom = 6.dp).bleed(10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
        content = content,
    )
}

// Lyrics, Up next and Sound as chips (.panel-tabs).
@Composable
fun <T> PanelTabs(options: List<Pair<T, String>>, selected: T, onSelect: (T) -> Unit) {
    Row(modifier = Modifier.padding(bottom = 12.dp), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        options.forEach { (value, label) -> MusicChip(label, value == selected, { onSelect(value) }) }
    }
}

// The card holding a panel: the cover's colour behind lyrics, a dark glass
// otherwise (.panel). It fills the right side of a tablet, or (fill) the
// room left in the compact player.
@Composable
fun ColumnScope.PlayerPanel(
    color: Color?,
    modifier: Modifier = Modifier,
    fill: Boolean = isWideLayout(),
    content: @Composable () -> Unit,
) {
    val shape = RoundedCornerShape(12.dp)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .then(if (fill) Modifier.weight(1f) else Modifier.height(PANEL_HEIGHT))
            .then(if (color != null) Modifier.shadow(24.dp, shape) else Modifier)
            .clip(shape)
            .background(color ?: Color.Black.copy(alpha = 0.28f)),
    ) {
        content()
    }
}

// Grows a layout by x on both sides, as a negative margin does.
private fun Modifier.bleed(x: Dp): Modifier = layout { measurable, constraints ->
    val extra = (x * 2).roundToPx()
    val placeable = measurable.measure(
        constraints.copy(minWidth = constraints.minWidth + extra, maxWidth = constraints.maxWidth + extra),
    )
    layout(constraints.maxWidth, placeable.height) { placeable.place(-x.roundToPx(), 0) }
}
