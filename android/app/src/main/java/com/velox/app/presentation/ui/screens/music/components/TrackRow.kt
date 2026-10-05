package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.Stable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.presentation.ui.components.ActionMenuItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// What a track's menu does; the screen fills it in.
@Stable
class TrackMenuActions(
    val playNext: (MusicTrack) -> Unit,
    val addToQueue: (MusicTrack) -> Unit,
    val addToPlaylist: (MusicTrack) -> Unit,
    val openAlbum: (Long) -> Unit,
    val openArtist: (Long) -> Unit,
)

// One song in a list. The album style shows track numbers instead of covers,
// and the artist only where it differs from the album's.
@Composable
fun TrackRow(
    track: MusicTrack,
    isCurrent: Boolean,
    isPlaying: Boolean,
    actions: TrackMenuActions,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    albumStyle: Boolean = false,
    extraMenu: List<ActionMenuItem> = emptyList(),
) {
    val highlight = if (isCurrent) NetflixRed else NetflixWhite
    val showArtist = !albumStyle || track.artistName != track.albumArtistName

    Row(
        modifier = modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(start = 16.dp, end = 4.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        if (albumStyle) {
            Box(modifier = Modifier.width(28.dp), contentAlignment = Alignment.Center) {
                if (isCurrent && isPlaying) {
                    Icon(LucideIcons.NowPlaying, contentDescription = null, tint = NetflixRed, modifier = Modifier.size(18.dp))
                } else {
                    Text(
                        text = track.trackNumber.takeIf { it > 0 }?.toString() ?: "–",
                        color = if (isCurrent) NetflixRed else NetflixLightGray,
                        fontSize = 14.sp,
                    )
                }
            }
        } else {
            Box(modifier = Modifier.size(44.dp)) {
                MusicCover(track.cover, Modifier.size(44.dp))
                if (isCurrent && isPlaying) {
                    Box(
                        modifier = Modifier
                            .matchParentSize()
                            .clip(RoundedCornerShape(6.dp))
                            .background(Color.Black.copy(alpha = 0.6f)),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(LucideIcons.NowPlaying, contentDescription = null, tint = NetflixRed, modifier = Modifier.size(20.dp))
                    }
                }
            }
        }

        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = track.title,
                color = highlight,
                fontSize = 15.sp,
                fontWeight = FontWeight.Medium,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            if (showArtist) {
                Text(
                    text = track.artistName,
                    color = NetflixLightGray,
                    fontSize = 13.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
        }

        Text(text = formatSeconds(track.durationSeconds), color = NetflixLightGray, fontSize = 13.sp)

        MusicMoreButton(items = trackMenu(track, actions, albumStyle, extraMenu))
    }
}

@Composable
private fun trackMenu(
    track: MusicTrack,
    actions: TrackMenuActions,
    albumStyle: Boolean,
    extra: List<ActionMenuItem>,
): List<ActionMenuItem> {
    val playNext = stringResource(R.string.music_action_play_next)
    val addToQueue = stringResource(R.string.music_action_add_to_queue)
    val addToPlaylist = stringResource(R.string.music_action_add_to_playlist)
    val goToAlbum = stringResource(R.string.music_action_go_to_album)
    val goToArtist = stringResource(R.string.music_action_go_to_artist)
    return buildList {
        add(menuItem(playNext, LucideIcons.QueuePlayNext) { actions.playNext(track) })
        add(menuItem(addToQueue, LucideIcons.QueueMusic) { actions.addToQueue(track) })
        add(menuItem(addToPlaylist, LucideIcons.PlaylistAdd) { actions.addToPlaylist(track) })
        add(ActionMenuItem.Separator)
        // On the album's own screen, "go to album" would lead back to it.
        if (!albumStyle) add(menuItem(goToAlbum, LucideIcons.Album) { actions.openAlbum(track.albumId) })
        track.artistId?.let { id -> add(menuItem(goToArtist, LucideIcons.Mic) { actions.openArtist(id) }) }
        addAll(extra)
    }
}
