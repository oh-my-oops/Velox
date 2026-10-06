package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.music.MusicShortcut
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.MusicFill
import com.velox.app.ui.theme.MusicNewCard
import com.velox.app.ui.theme.TextSecondary

private val CardShape = RoundedCornerShape(MusicDimens.CoverRadius)

// Bars on the album that is playing (or paused).
fun MusicPlayerState.albumMark(albumId: Long): PlayMark = when {
    current?.albumId != albumId -> PlayMark.None
    isPlaying -> PlayMark.Playing
    else -> PlayMark.Paused
}

// "Hi-Res  Artist · 2023" under an album's title.
@Composable
fun AlbumCard(
    album: MusicAlbum,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    mark: PlayMark = PlayMark.None,
    showArtist: Boolean = true,
) {
    CardColumn(onClick, modifier) {
        MusicCover(album.cover, Modifier.fillMaxWidth().shadow(12.dp, CardShape))
        CardTitle(album.title, mark = mark)
        Row(
            modifier = Modifier.padding(top = 3.dp),
            horizontalArrangement = Arrangement.spacedBy(4.dp),
            verticalAlignment = Alignment.Top,
        ) {
            QualityBadge(album.quality, Modifier.padding(top = 1.dp))
            CardSubtitle(albumLine(album, showArtist))
        }
    }
}

@Composable
fun ArtistCard(artist: MusicArtist, onClick: () -> Unit, modifier: Modifier = Modifier) {
    CardColumn(onClick, modifier, centered = true) {
        MusicCover(artist.image, Modifier.fillMaxWidth().shadow(12.dp, CircleShape), round = true)
        CardTitle(artist.name, centered = true)
        // A compilation's singers have songs but no albums of their own.
        val count = if (artist.albumCount > 0) {
            pluralStringResource(R.plurals.music_count_albums, artist.albumCount, artist.albumCount)
        } else {
            pluralStringResource(R.plurals.music_count_songs, artist.trackCount, artist.trackCount)
        }
        CardSubtitle(count, Modifier.padding(top = 3.dp), centered = true)
    }
}

@Composable
fun PlaylistCard(playlist: MusicPlaylist, onClick: () -> Unit, modifier: Modifier = Modifier) {
    CardColumn(onClick, modifier) {
        PlaylistCover(playlist.covers, Modifier.fillMaxWidth().shadow(12.dp, CardShape))
        CardTitle(playlist.name)
        CardSubtitle(
            pluralStringResource(R.plurals.music_count_songs, playlist.trackCount, playlist.trackCount),
            Modifier.padding(top = 3.dp),
        )
    }
}

// Opens the dialog that names a new, empty playlist.
@Composable
fun NewPlaylistCard(onClick: () -> Unit, modifier: Modifier = Modifier) {
    CardColumn(onClick, modifier) {
        Box(
            modifier = Modifier.fillMaxWidth().aspectRatio(1f).clip(CardShape).background(MusicNewCard),
            contentAlignment = Alignment.Center,
        ) {
            Icon(LucideIcons.Add, contentDescription = null, tint = TextSecondary, modifier = Modifier.size(40.dp))
        }
        CardTitle(stringResource(R.string.music_action_new_playlist))
        CardSubtitle(stringResource(R.string.music_playlist_create), Modifier.padding(top = 3.dp))
    }
}

// A quick-access tile of the All tab (.qa): cover, title, bars when playing.
@Composable
fun ShortcutTile(shortcut: MusicShortcut, mark: PlayMark, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .height(64.dp)
            .clip(CardShape)
            .background(MusicFill)
            .clickable(onClick = onClick)
            .padding(end = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        val art = Modifier.size(64.dp)
        when (shortcut) {
            is MusicShortcut.Album -> MusicCover(shortcut.cover, art, radius = 0.dp)
            is MusicShortcut.Playlist -> PlaylistCover(shortcut.playlist.covers, art, radius = 0.dp)
        }
        Text(
            text = when (shortcut) {
                is MusicShortcut.Album -> shortcut.title
                is MusicShortcut.Playlist -> shortcut.playlist.name
            },
            color = Color.White,
            fontSize = 14.sp,
            lineHeight = 17.5.sp,
            fontWeight = FontWeight.Bold,
            maxLines = 2,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        if (mark != PlayMark.None) EqBars(playing = mark == PlayMark.Playing)
    }
}

// An album in the list view of the Albums tab.
@Composable
fun AlbumListRow(album: MusicAlbum, mark: PlayMark, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .heightIn(min = 60.dp)
            .clip(CardShape)
            .clickable(onClick = onClick)
            .padding(start = 8.dp, end = 8.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        MusicCover(album.cover, Modifier.size(48.dp), radius = 4.dp)
        Column(modifier = Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (mark != PlayMark.None) EqBars(playing = mark == PlayMark.Playing)
                Text(
                    text = album.title,
                    color = Color.White,
                    fontSize = 15.sp,
                    fontWeight = FontWeight.Medium,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            Text(
                text = (listOf(stringResource(R.string.music_label_album)) + albumLine(album, showArtist = true)).joinToString(" · "),
                color = TextSecondary,
                fontSize = 13.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
                modifier = Modifier.padding(top = 2.dp),
            )
        }
        QualityBadge(album.quality)
    }
}

private fun albumLine(album: MusicAlbum, showArtist: Boolean): String =
    listOfNotNull(album.artistName.takeIf { showArtist && it.isNotEmpty() }, album.year.takeIf { it > 0 }?.toString())
        .joinToString(" · ")

@Composable
private fun CardColumn(
    onClick: () -> Unit,
    modifier: Modifier,
    centered: Boolean = false,
    content: @Composable () -> Unit,
) {
    // Not clipped, so the cover's shadow shows around it.
    Column(
        modifier = modifier.clickable(onClick = onClick),
        horizontalAlignment = if (centered) Alignment.CenterHorizontally else Alignment.Start,
    ) {
        content()
    }
}

@Composable
private fun CardTitle(text: String, centered: Boolean = false, mark: PlayMark = PlayMark.None) {
    Row(
        modifier = Modifier.padding(top = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        if (mark != PlayMark.None) EqBars(playing = mark == PlayMark.Playing)
        Text(
            text = text,
            color = Color.White,
            fontSize = 14.sp,
            fontWeight = FontWeight.SemiBold,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            textAlign = if (centered) TextAlign.Center else TextAlign.Start,
        )
    }
}

@Composable
private fun CardSubtitle(text: String, modifier: Modifier = Modifier, centered: Boolean = false) {
    Text(
        text = text,
        color = TextSecondary,
        fontSize = 13.sp,
        lineHeight = 17.5.sp,
        maxLines = 2,
        overflow = TextOverflow.Ellipsis,
        textAlign = if (centered) TextAlign.Center else TextAlign.Start,
        modifier = modifier,
    )
}
