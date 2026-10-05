package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.MusicAlbumDetail
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.MusicCover
import com.velox.app.presentation.ui.screens.music.components.MusicDetailHeader
import com.velox.app.presentation.ui.screens.music.components.MusicDetailScaffold
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMeta
import com.velox.app.presentation.ui.screens.music.components.MusicMoreButton
import com.velox.app.presentation.ui.screens.music.components.MusicPlayButtons
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.TrackRow
import com.velox.app.presentation.ui.screens.music.components.formatSeconds
import com.velox.app.presentation.ui.screens.music.components.menuItem
import com.velox.app.presentation.viewmodel.music.MusicAlbumViewModel
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.ui.theme.NetflixLightGray

@Composable
fun MusicAlbumScreen(
    onBack: () -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit,
    viewModel: MusicAlbumViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)

    val actions = remember(viewModel, onAddToPlaylist, onArtistClick) {
        TrackMenuActions(
            playNext = { viewModel.playNext(listOf(it)) },
            addToQueue = { viewModel.addToQueue(listOf(it)) },
            addToPlaylist = { onAddToPlaylist(listOf(it.id)) },
            openAlbum = {},
            openArtist = onArtistClick,
        )
    }

    MusicDetailScaffold(onBack = onBack) {
        when (val s = state) {
            MusicDetailState.Loading -> MusicLoading()
            MusicDetailState.NotFound -> MusicMessage(LucideIcons.Album, stringResource(R.string.music_not_found))
            MusicDetailState.Failed ->
                MusicMessage(LucideIcons.Album, stringResource(R.string.music_load_failed), onRetry = viewModel::load)
            is MusicDetailState.Ready -> AlbumContent(
                detail = s.data,
                player = player,
                actions = actions,
                onPlay = { index -> viewModel.play(s.data.tracks, index) },
                onShuffle = { viewModel.shuffle(s.data.tracks) },
                onPlayNext = { viewModel.playNext(s.data.tracks) },
                onAddToQueue = { viewModel.addToQueue(s.data.tracks) },
                onAddToPlaylist = { onAddToPlaylist(s.data.tracks.map { it.id }) },
                onArtistClick = onArtistClick,
            )
        }
    }
}

@Composable
private fun AlbumContent(
    detail: MusicAlbumDetail,
    player: MusicPlayerState,
    actions: TrackMenuActions,
    onPlay: (Int) -> Unit,
    onShuffle: () -> Unit,
    onPlayNext: () -> Unit,
    onAddToQueue: () -> Unit,
    onAddToPlaylist: () -> Unit,
    onArtistClick: (Long) -> Unit,
) {
    val album = detail.album
    val tracks = detail.tracks
    val multiDisc = remember(tracks) { tracks.map { it.discNumber }.distinct().size > 1 }
    val currentId = player.current?.trackId

    LazyColumn(modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 16.dp)) {
        item {
            MusicDetailHeader(
                art = { MusicCover(album.cover, Modifier.fillMaxWidth()) },
                eyebrow = stringResource(R.string.music_label_album),
                title = album.title,
                meta = {
                    MusicMeta(
                        lead = album.artistName,
                        onLeadClick = album.artistId?.let { id -> { onArtistClick(id) } },
                        rest = listOfNotNull(
                            album.year.takeIf { it > 0 }?.toString(),
                            pluralStringResource(R.plurals.music_count_songs, album.trackCount, album.trackCount),
                            formatSeconds(album.durationSeconds),
                            album.genre.takeIf { it.isNotEmpty() },
                        ),
                    )
                },
            ) {
                MusicPlayButtons(onPlay = { onPlay(0) }, onShuffle = onShuffle, enabled = tracks.isNotEmpty())
                MusicMoreButton(
                    items = listOf(
                        menuItem(stringResource(R.string.music_action_play_next), LucideIcons.QueuePlayNext, onClick = onPlayNext),
                        menuItem(stringResource(R.string.music_action_add_to_queue), LucideIcons.QueueMusic, onClick = onAddToQueue),
                        menuItem(stringResource(R.string.music_action_add_to_playlist), LucideIcons.PlaylistAdd, onClick = onAddToPlaylist),
                    ),
                )
            }
        }
        itemsIndexed(tracks, key = { index, track -> "${track.id}-$index" }) { index, track ->
            if (multiDisc && (index == 0 || tracks[index - 1].discNumber != track.discNumber)) DiscHeader(track)
            TrackRow(
                track = track,
                isCurrent = track.id == currentId,
                isPlaying = player.isPlaying,
                actions = actions,
                onClick = { onPlay(index) },
                albumStyle = true,
            )
        }
    }
}

@Composable
private fun DiscHeader(track: MusicTrack) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 16.dp, top = 16.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Icon(LucideIcons.Album, contentDescription = null, tint = NetflixLightGray, modifier = Modifier.size(14.dp))
        Text(
            text = stringResource(R.string.music_album_disc, track.discNumber).uppercase(),
            color = NetflixLightGray,
            fontSize = 12.sp,
            fontWeight = FontWeight.SemiBold,
            letterSpacing = 1.sp,
        )
    }
}
