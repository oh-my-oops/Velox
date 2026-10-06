package com.velox.app.presentation.ui.screens.music.components

import android.text.format.DateUtils
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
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
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.ActionMenuItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.MusicAccent
import com.velox.app.ui.theme.TextSecondary

// What a track's menu does; the screen fills it in.
@Stable
class TrackMenuActions(
    val playNext: (MusicTrack) -> Unit,
    val addToQueue: (MusicTrack) -> Unit,
    val addToPlaylist: (MusicTrack) -> Unit,
    val openAlbum: (Long) -> Unit,
    val openArtist: (Long) -> Unit,
    val download: (MusicTrack) -> Unit,
    val removeDownload: (MusicTrack) -> Unit,
)

// How a row shows the playing song: red with bars that bounce while it plays.
enum class PlayMark { None, Paused, Playing }

fun MusicPlayerState.markFor(trackId: Long): PlayMark = when {
    current?.trackId != trackId -> PlayMark.None
    isPlaying -> PlayMark.Playing
    else -> PlayMark.Paused
}

// One song with its cover (.row): the All tab, the history. A rank goes in
// front; detail replaces the duration, e.g. with a play count.
@Composable
fun TrackRow(
    track: MusicTrack,
    mark: PlayMark,
    actions: TrackMenuActions,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    rank: Int? = null,
    detail: String? = null,
    download: MusicDownload? = null,
) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .heightIn(min = 60.dp)
            .clip(RoundedCornerShape(6.dp))
            .clickable(onClick = onClick)
            .padding(start = 8.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        rank?.let {
            Text(it.toString(), color = TextSecondary, fontSize = 15.sp, textAlign = TextAlign.Center, modifier = Modifier.width(20.dp))
        }
        MusicCover(track.cover, Modifier.size(48.dp), radius = 4.dp)
        TrackTitles(track.title, track.artistName, mark, Modifier.weight(1f), bars = true)
        download?.let { DownloadMark(it) }
        Text(detail ?: formatSeconds(track.durationSeconds), color = TextSecondary, fontSize = 13.sp, maxLines = 1)
        MusicMoreButton(items = trackMenu(track, actions, onAlbumPage = false, extra = emptyList(), download = download))
    }
}

// The columns of a song table (.thead/.trow).
enum class SongColumns {
    Album, // an album's own page: track numbers, no covers
    Songs, // covers
    Wide, // covers, plus the album and the date added on a tablet
}

// One row of a song table: the album page, the Songs tab and playlists.
@Composable
fun SongTableRow(
    track: MusicTrack,
    number: Int,
    mark: PlayMark,
    actions: TrackMenuActions,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    columns: SongColumns = SongColumns.Songs,
    download: MusicDownload? = null,
    extraMenu: List<ActionMenuItem> = emptyList(),
) {
    // On the album's page the artist shows only where it isn't the album's.
    val artist = track.artistName.takeIf { columns != SongColumns.Album || it != track.albumArtistName }
    TableRow(modifier = modifier.heightIn(min = 56.dp).clip(RoundedCornerShape(6.dp)).clickable(onClick = onClick)) {
        Box(modifier = Modifier.width(32.dp), contentAlignment = Alignment.Center) {
            if (mark == PlayMark.None) {
                Text(number.takeIf { it > 0 }?.toString() ?: "–", color = TextSecondary, fontSize = 15.sp, maxLines = 1)
            } else {
                EqBars(playing = mark == PlayMark.Playing)
            }
        }
        Row(
            modifier = Modifier.weight(4f),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            if (columns != SongColumns.Album) MusicCover(track.cover, Modifier.size(40.dp), radius = 4.dp)
            TrackTitles(track.title, artist, mark, Modifier.weight(1f))
        }
        if (columns == SongColumns.Wide) {
            TableCell(track.albumTitle, Modifier.weight(3f))
            TableCell(addedAgo(track.createdAtMs), Modifier.weight(2f))
        }
        Row(
            modifier = Modifier.width(64.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(6.dp, Alignment.End),
        ) {
            download?.let { DownloadMark(it) }
            Text(formatSeconds(track.durationSeconds), color = TextSecondary, fontSize = 13.sp, maxLines = 1)
        }
        MusicMoreButton(items = trackMenu(track, actions, columns == SongColumns.Album, extraMenu, download))
    }
}

// The head of a song table: #, Title, (Album, Date added), a clock. It lines
// up with rows padded by rowGutter(), as in the design.
@Composable
fun SongTableHeader(columns: SongColumns, modifier: Modifier = Modifier) {
    val gutter = musicGutter()
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(start = gutter, end = gutter, bottom = 8.dp)
            .drawBehind {
                val y = size.height - 0.5.dp.toPx()
                drawLine(Color.White.copy(alpha = 0.1f), Offset(0f, y), Offset(size.width, y), strokeWidth = 1.dp.toPx())
            }
            .padding(start = 8.dp, end = 8.dp, bottom = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        HeaderCell("#", Modifier.width(32.dp))
        HeaderCell(stringResource(R.string.music_col_title), Modifier.weight(4f))
        if (columns == SongColumns.Wide) {
            HeaderCell(stringResource(R.string.music_sort_album), Modifier.weight(3f))
            HeaderCell(stringResource(R.string.music_col_added), Modifier.weight(2f))
        }
        Box(modifier = Modifier.width(64.dp), contentAlignment = Alignment.CenterEnd) {
            Icon(
                LucideIcons.Schedule,
                contentDescription = stringResource(R.string.music_col_duration),
                tint = TextSecondary,
                modifier = Modifier.size(16.dp),
            )
        }
        Box(modifier = Modifier.width(40.dp))
    }
}

// The grid every table row shares: 16dp apart, 8dp in from the left.
@Composable
private fun TableRow(modifier: Modifier = Modifier, content: @Composable RowScope.() -> Unit) {
    Row(
        modifier = modifier.fillMaxWidth().padding(start = 8.dp, top = 4.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
        content = content,
    )
}

@Composable
private fun HeaderCell(text: String, modifier: Modifier, align: TextAlign = TextAlign.Start) {
    Text(
        text = text.uppercase(),
        color = TextSecondary,
        fontSize = 12.sp,
        fontWeight = FontWeight.SemiBold,
        letterSpacing = 1.sp,
        textAlign = align,
        maxLines = 1,
        modifier = modifier,
    )
}

@Composable
private fun TableCell(text: String, modifier: Modifier) {
    Text(text, color = TextSecondary, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = modifier)
}

// The side padding of song lists: rows reach 8dp into the gutter.
@Composable
fun rowGutter(): Dp = musicGutter() - 8.dp

// A song's title, red while it is the current one (bars goes the bouncing
// bars in front of it), over its artist.
@Composable
fun TrackTitles(title: String, artist: String?, mark: PlayMark, modifier: Modifier = Modifier, bars: Boolean = false) {
    Column(modifier = modifier) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (bars && mark != PlayMark.None) EqBars(playing = mark == PlayMark.Playing)
            Text(
                text = title,
                color = if (mark == PlayMark.None) Color.White else MusicAccent,
                fontSize = 15.sp,
                fontWeight = FontWeight.Medium,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (artist != null) {
            Text(
                text = artist,
                color = TextSecondary,
                fontSize = 13.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.padding(top = 2.dp),
            )
        }
    }
}

// "3 days ago"; empty when the server didn't say.
private fun addedAgo(createdAtMs: Long): String =
    if (createdAtMs <= 0) "" else DateUtils.getRelativeTimeSpanString(createdAtMs).toString()

@Composable
private fun trackMenu(
    track: MusicTrack,
    actions: TrackMenuActions,
    onAlbumPage: Boolean,
    extra: List<ActionMenuItem>,
    download: MusicDownload?,
): List<ActionMenuItem> {
    val playNext = stringResource(R.string.music_action_play_next)
    val addToQueue = stringResource(R.string.music_action_add_to_queue)
    val addToPlaylist = stringResource(R.string.music_action_add_to_playlist)
    val downloadLabel = stringResource(R.string.music_action_download)
    val removeDownload = stringResource(R.string.music_action_remove_download)
    val goToAlbum = stringResource(R.string.music_action_go_to_album)
    val goToArtist = stringResource(R.string.music_action_go_to_artist)
    return buildList {
        add(menuItem(playNext, LucideIcons.QueuePlayNext) { actions.playNext(track) })
        add(menuItem(addToQueue, LucideIcons.QueueMusic) { actions.addToQueue(track) })
        add(menuItem(addToPlaylist, LucideIcons.PlaylistAdd) { actions.addToPlaylist(track) })
        if (download == null || download.state == MusicDownloadState.Failed) {
            add(menuItem(downloadLabel, LucideIcons.Download) { actions.download(track) })
        } else {
            add(menuItem(removeDownload, LucideIcons.Delete) { actions.removeDownload(track) })
        }
        add(ActionMenuItem.Separator)
        // On the album's own screen, "go to album" would lead back to it.
        if (!onAlbumPage) add(menuItem(goToAlbum, LucideIcons.Album) { actions.openAlbum(track.albumId) })
        track.artistId?.let { id -> add(menuItem(goToArtist, LucideIcons.Mic) { actions.openArtist(id) }) }
        addAll(extra)
    }
}
