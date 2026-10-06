package com.velox.app.presentation.ui.screens.music

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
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
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.BarPlayButton
import com.velox.app.presentation.ui.screens.music.components.DetailActions
import com.velox.app.presentation.ui.screens.music.components.DetailHero
import com.velox.app.presentation.ui.screens.music.components.HeroFact
import com.velox.app.presentation.ui.screens.music.components.MusicCover
import com.velox.app.presentation.ui.screens.music.components.MusicDetailPage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicSection
import com.velox.app.presentation.ui.screens.music.components.MusicShelf
import com.velox.app.presentation.ui.screens.music.components.albumMark
import com.velox.app.presentation.ui.screens.music.components.coverColor
import com.velox.app.presentation.ui.screens.music.components.detailStatus
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.viewmodel.music.MusicArtistViewModel
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.TextSecondary

// An artist: photo, counts, play and shuffle, the biography, then their
// albums and the albums they appear on.
@Composable
fun MusicArtistScreen(
    onBack: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    viewModel: MusicArtistViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)

    val detail = (state as? MusicDetailState.Ready)?.data
    val artist = detail?.artist
    val color by animateColorAsState(coverColor(artist?.image?.blurhash), tween(600), label = "cover")
    // Pauses the artist that plays, plays the artist otherwise.
    val current = artist != null && player.current?.artistId == artist.id
    val play = { if (current) viewModel.togglePlay() else viewModel.playArtist(shuffle = player.shuffle) }

    MusicDetailPage(
        title = artist?.name.orEmpty(),
        color = color,
        onBack = onBack,
        listState = rememberLazyListState(),
        barAction = { BarPlayButton(playing = current && player.isPlaying, onClick = play) },
    ) {
        detailStatus(state, LucideIcons.Mic, viewModel::load)
        if (detail != null && artist != null) {
            item(key = "hero") {
                DetailHero(
                    kind = stringResource(R.string.music_label_artist),
                    title = artist.name,
                    art = { MusicCover(artist.image, it, round = true) },
                    round = true,
                ) {
                    val facts = listOfNotNull(
                        artist.albumCount.takeIf { it > 0 }?.let { pluralStringResource(R.plurals.music_count_albums, it, it) },
                        artist.trackCount.takeIf { it > 0 }?.let { pluralStringResource(R.plurals.music_count_songs, it, it) },
                    )
                    facts.forEachIndexed { i, fact -> HeroFact(fact, dot = i > 0) }
                }
            }
            item(key = "actions") {
                DetailActions(
                    playing = current && player.isPlaying,
                    shuffle = player.shuffle,
                    onPlay = play,
                    onShuffle = viewModel::toggleShuffle,
                )
            }
            if (artist.overview.isNotEmpty()) item(key = "bio") { Biography(artist.overview) }
            albumShelf(R.string.music_artist_albums, detail.albums, showArtist = false, player, onAlbumClick)
            albumShelf(R.string.music_artist_appears_on, detail.appearsOn, showArtist = true, player, onAlbumClick)
        }
    }
}

private fun LazyListScope.albumShelf(
    title: Int,
    albums: List<MusicAlbum>,
    showArtist: Boolean,
    player: MusicPlayerState,
    onAlbumClick: (Long) -> Unit,
) {
    if (albums.isEmpty()) return
    item(key = "shelf-$title") {
        MusicSection(stringResource(title)) {
            MusicShelf {
                items(albums, key = { it.id }) { album ->
                    AlbumCard(
                        album = album,
                        onClick = { onAlbumClick(album.id) },
                        modifier = Modifier.width(MusicDimens.Card),
                        mark = player.albumMark(album.id),
                        showArtist = showArtist,
                    )
                }
            }
        }
    }
}

@Composable
private fun Biography(text: String) {
    var expanded by rememberSaveable { mutableStateOf(false) }
    Column(modifier = Modifier.padding(horizontal = musicGutter())) {
        Text(
            text = text,
            color = TextSecondary,
            fontSize = 14.sp,
            lineHeight = 21.sp,
            maxLines = if (expanded) Int.MAX_VALUE else 4,
            overflow = TextOverflow.Ellipsis,
        )
        TextButton(onClick = { expanded = !expanded }, contentPadding = PaddingValues(0.dp)) {
            Text(
                stringResource(if (expanded) R.string.music_artist_show_less else R.string.music_artist_read_more),
                color = Color.White,
                fontWeight = FontWeight.SemiBold,
            )
        }
    }
}
