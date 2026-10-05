package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixWhite

@Composable
fun AlbumCard(album: MusicAlbum, onClick: () -> Unit, modifier: Modifier = Modifier, showArtist: Boolean = true) {
    CardColumn(onClick, modifier) {
        MusicCover(album.cover, Modifier.fillMaxWidth())
        CardTitle(album.title)
        CardSubtitle(
            listOfNotNull(
                album.artistName.takeIf { showArtist && it.isNotEmpty() },
                album.year.takeIf { it > 0 }?.toString(),
            ).joinToString(" · "),
        )
    }
}

@Composable
fun ArtistCard(artist: MusicArtist, onClick: () -> Unit, modifier: Modifier = Modifier) {
    CardColumn(onClick, modifier, centered = true) {
        MusicCover(artist.image, Modifier.fillMaxWidth(), round = true)
        CardTitle(artist.name, centered = true)
        // A compilation's singers have songs but no albums of their own.
        val count = if (artist.albumCount > 0) {
            pluralStringResource(R.plurals.music_count_albums, artist.albumCount, artist.albumCount)
        } else {
            pluralStringResource(R.plurals.music_count_songs, artist.trackCount, artist.trackCount)
        }
        CardSubtitle(count, centered = true)
    }
}

@Composable
fun PlaylistCard(playlist: MusicPlaylist, onClick: () -> Unit, modifier: Modifier = Modifier) {
    CardColumn(onClick, modifier) {
        PlaylistCover(playlist.covers, Modifier.fillMaxWidth())
        CardTitle(playlist.name)
        CardSubtitle(pluralStringResource(R.plurals.music_count_songs, playlist.trackCount, playlist.trackCount))
    }
}

@Composable
private fun CardColumn(
    onClick: () -> Unit,
    modifier: Modifier,
    centered: Boolean = false,
    content: @Composable () -> Unit,
) {
    Column(
        modifier = modifier.clip(RoundedCornerShape(6.dp)).clickable(onClick = onClick),
        horizontalAlignment = if (centered) Alignment.CenterHorizontally else Alignment.Start,
    ) {
        content()
    }
}

@Composable
private fun CardTitle(text: String, centered: Boolean = false) {
    Spacer(modifier = Modifier.height(8.dp))
    Text(
        text = text,
        color = NetflixWhite,
        fontSize = 14.sp,
        fontWeight = FontWeight.Medium,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        textAlign = if (centered) TextAlign.Center else TextAlign.Start,
    )
}

@Composable
private fun CardSubtitle(text: String, centered: Boolean = false) {
    Text(
        text = text,
        color = NetflixLightGray,
        fontSize = 12.sp,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        textAlign = if (centered) TextAlign.Center else TextAlign.Start,
    )
}
