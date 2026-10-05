package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyGridScope
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtistDetail
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.MusicCover
import com.velox.app.presentation.ui.screens.music.components.MusicDetailHeader
import com.velox.app.presentation.ui.screens.music.components.MusicDetailScaffold
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMeta
import com.velox.app.presentation.ui.screens.music.components.MusicPlayButtons
import com.velox.app.presentation.viewmodel.music.MusicArtistViewModel
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.ui.theme.NetflixWhite

@Composable
fun MusicArtistScreen(
    onBack: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    viewModel: MusicArtistViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)

    MusicDetailScaffold(onBack = onBack) {
        when (val s = state) {
            MusicDetailState.Loading -> MusicLoading()
            MusicDetailState.NotFound -> MusicMessage(LucideIcons.Mic, stringResource(R.string.music_not_found))
            MusicDetailState.Failed ->
                MusicMessage(LucideIcons.Mic, stringResource(R.string.music_load_failed), onRetry = viewModel::load)
            is MusicDetailState.Ready -> ArtistContent(
                detail = s.data,
                onPlay = { viewModel.playArtist(shuffle = false) },
                onShuffle = { viewModel.playArtist(shuffle = true) },
                onAlbumClick = onAlbumClick,
            )
        }
    }
}

@Composable
private fun ArtistContent(
    detail: MusicArtistDetail,
    onPlay: () -> Unit,
    onShuffle: () -> Unit,
    onAlbumClick: (Long) -> Unit,
) {
    val artist = detail.artist
    LazyVerticalGrid(
        columns = GridCells.Adaptive(minSize = 150.dp),
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 16.dp, end = 16.dp, bottom = 16.dp),
        horizontalArrangement = Arrangement.spacedBy(16.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        fullWidth {
            MusicDetailHeader(
                art = { MusicCover(artist.image, Modifier.fillMaxWidth(), round = true) },
                eyebrow = stringResource(R.string.music_label_artist),
                title = artist.name,
                meta = {
                    MusicMeta(
                        lead = null,
                        onLeadClick = null,
                        rest = listOfNotNull(
                            artist.albumCount.takeIf { it > 0 }
                                ?.let { pluralStringResource(R.plurals.music_count_albums, it, it) },
                            artist.trackCount.takeIf { it > 0 }
                                ?.let { pluralStringResource(R.plurals.music_count_songs, it, it) },
                        ),
                    )
                },
            ) {
                MusicPlayButtons(onPlay = onPlay, onShuffle = onShuffle)
            }
        }
        if (artist.overview.isNotEmpty()) fullWidth { Biography(artist.overview) }
        albumSection(R.string.music_artist_albums, detail.albums, showArtist = false, onAlbumClick)
        albumSection(R.string.music_artist_appears_on, detail.appearsOn, showArtist = true, onAlbumClick)
    }
}

private fun LazyGridScope.fullWidth(content: @Composable () -> Unit) {
    item(span = { GridItemSpan(maxLineSpan) }) { content() }
}

private fun LazyGridScope.albumSection(
    title: Int,
    albums: List<MusicAlbum>,
    showArtist: Boolean,
    onAlbumClick: (Long) -> Unit,
) {
    if (albums.isEmpty()) return
    fullWidth {
        Text(
            text = stringResource(title),
            color = NetflixWhite,
            fontSize = 20.sp,
            fontWeight = FontWeight.Bold,
            modifier = Modifier.padding(top = 8.dp),
        )
    }
    items(albums, key = { "$title-${it.id}" }) { album ->
        AlbumCard(album = album, onClick = { onAlbumClick(album.id) }, showArtist = showArtist)
    }
}

@Composable
private fun Biography(text: String) {
    var expanded by rememberSaveable { mutableStateOf(false) }
    Column {
        Text(
            text = text,
            color = NetflixWhite.copy(alpha = 0.7f),
            fontSize = 14.sp,
            lineHeight = 21.sp,
            maxLines = if (expanded) Int.MAX_VALUE else 4,
            overflow = TextOverflow.Ellipsis,
        )
        TextButton(onClick = { expanded = !expanded }, contentPadding = PaddingValues(0.dp)) {
            Text(
                stringResource(if (expanded) R.string.music_artist_show_less else R.string.music_artist_read_more),
                color = NetflixWhite,
                fontWeight = FontWeight.SemiBold,
            )
        }
    }
}
