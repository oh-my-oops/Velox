package com.velox.app.presentation.ui.screens.music

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.DownloadStatus
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.domain.model.music.downloadStatus
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.BarPlayButton
import com.velox.app.presentation.ui.screens.music.components.DetailActionButton
import com.velox.app.presentation.ui.screens.music.components.DetailActions
import com.velox.app.presentation.ui.screens.music.components.DetailHero
import com.velox.app.presentation.ui.screens.music.components.DownloadButton
import com.velox.app.presentation.ui.screens.music.components.HeroArtist
import com.velox.app.presentation.ui.screens.music.components.HeroFact
import com.velox.app.presentation.ui.screens.music.components.MusicCover
import com.velox.app.presentation.ui.screens.music.components.MusicDetailPage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMoreButton
import com.velox.app.presentation.ui.screens.music.components.MusicSection
import com.velox.app.presentation.ui.screens.music.components.MusicShelf
import com.velox.app.presentation.ui.screens.music.components.SongColumns
import com.velox.app.presentation.ui.screens.music.components.SongTableHeader
import com.velox.app.presentation.ui.screens.music.components.SongTableRow
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.albumMark
import com.velox.app.presentation.ui.screens.music.components.audioFormat
import com.velox.app.presentation.ui.screens.music.components.codecName
import com.velox.app.presentation.ui.screens.music.components.coverColor
import com.velox.app.presentation.ui.screens.music.components.detailStatus
import com.velox.app.presentation.ui.screens.music.components.markFor
import com.velox.app.presentation.ui.screens.music.components.menuItem
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.viewmodel.music.MusicAlbumViewModel
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.TextSecondary
import kotlin.math.roundToInt

@Composable
fun MusicAlbumScreen(
    onBack: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit,
    viewModel: MusicAlbumViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val artist by viewModel.artist.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    val downloaded by viewModel.downloaded.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)

    val actions = remember(viewModel, onAddToPlaylist, onArtistClick) {
        TrackMenuActions(
            playNext = { viewModel.playNext(listOf(it)) },
            addToQueue = { viewModel.addToQueue(listOf(it)) },
            addToPlaylist = { onAddToPlaylist(listOf(it.id)) },
            openAlbum = {},
            openArtist = onArtistClick,
            download = { viewModel.download(listOf(it)) },
            removeDownload = { viewModel.removeDownloads(listOf(it.id)) },
        )
    }
    val detail = (state as? MusicDetailState.Ready)?.data
    val album = detail?.album
    val tracks = detail?.tracks.orEmpty()
    val color by animateColorAsState(coverColor(album?.cover?.blurhash), tween(600), label = "cover")
    // The design's play button: pauses the album that plays, plays any other.
    val current = album != null && player.current?.albumId == album.id
    val playAlbum = {
        when {
            current -> viewModel.togglePlay()
            player.shuffle -> viewModel.shuffle(tracks)
            else -> viewModel.play(tracks)
        }
    }

    MusicDetailPage(
        title = album?.title.orEmpty(),
        color = color,
        onBack = onBack,
        listState = rememberLazyListState(),
        barAction = { BarPlayButton(playing = current && player.isPlaying, onClick = playAlbum) },
    ) {
        detailStatus(state, LucideIcons.Album, viewModel::load)
        if (album != null) {
            item(key = "hero") {
                AlbumHero(album, tracks, artist?.artist?.image) { album.artistId?.let(onArtistClick) }
            }
            item(key = "actions") {
                DetailActions(
                    playing = current && player.isPlaying,
                    shuffle = player.shuffle,
                    onPlay = playAlbum,
                    onShuffle = viewModel::toggleShuffle,
                    enabled = tracks.isNotEmpty(),
                ) {
                    AlbumButtons(
                        album = album,
                        status = remember(tracks, downloaded) { downloadStatus(tracks.map { it.id }, downloaded) },
                        onAddToPlaylist = { onAddToPlaylist(tracks.map { it.id }) },
                        onAddToQueue = { viewModel.addToQueue(tracks) },
                        onPlayNext = { viewModel.playNext(tracks) },
                        onDownload = { viewModel.download(tracks) },
                        onRemoveDownload = { viewModel.removeDownloads(tracks.map { it.id }) },
                        onArtistClick = onArtistClick,
                    )
                }
            }
            item(key = "head") { SongTableHeader(SongColumns.Album) }
            albumTracks(tracks, player, actions, downloaded) { index -> viewModel.play(tracks, index) }
            item(key = "foot") { AlbumFooter(album, tracks) }
            moreFromArtist(album, artist?.albums.orEmpty(), player, onAlbumClick)
        }
    }
}

// Add to playlist, add to queue, download, and a menu (.album-actions).
@Composable
private fun AlbumButtons(
    album: MusicAlbum,
    status: DownloadStatus,
    onAddToPlaylist: () -> Unit,
    onAddToQueue: () -> Unit,
    onPlayNext: () -> Unit,
    onDownload: () -> Unit,
    onRemoveDownload: () -> Unit,
    onArtistClick: (Long) -> Unit,
) {
    DetailActionButton(LucideIcons.PlaylistAdd, stringResource(R.string.music_action_add_to_playlist), onAddToPlaylist)
    DetailActionButton(LucideIcons.QueueMusic, stringResource(R.string.music_action_add_to_queue), onAddToQueue)
    DownloadButton(status = status, name = album.title, onDownload = onDownload, onRemove = onRemoveDownload)
    MusicMoreButton(
        items = listOfNotNull(
            menuItem(stringResource(R.string.music_action_play_next), LucideIcons.QueuePlayNext, onClick = onPlayNext),
            album.artistId?.let { id ->
                menuItem(stringResource(R.string.music_action_go_to_artist), LucideIcons.Mic) { onArtistClick(id) }
            },
        ),
        size = 44.dp,
        iconSize = 24.dp,
    )
}

// The songs, with a heading before each disc of a multi-disc album.
private fun LazyListScope.albumTracks(
    tracks: List<MusicTrack>,
    player: MusicPlayerState,
    actions: TrackMenuActions,
    downloaded: Map<Long, MusicDownload>,
    onPlay: (Int) -> Unit,
) {
    val multiDisc = tracks.map { it.discNumber }.distinct().size > 1
    itemsIndexed(tracks, key = { index, track -> "${track.id}-$index" }) { index, track ->
        if (multiDisc && (index == 0 || tracks[index - 1].discNumber != track.discNumber)) DiscHeader(track)
        SongTableRow(
            track = track,
            number = track.trackNumber.takeIf { it > 0 } ?: (index + 1),
            mark = player.markFor(track.id),
            actions = actions,
            onClick = { onPlay(index) },
            modifier = Modifier.padding(horizontal = rowGutter()),
            columns = SongColumns.Album,
            download = downloaded[track.id],
        )
    }
}

// The artist's other albums (.more-from).
private fun LazyListScope.moreFromArtist(
    album: MusicAlbum,
    albums: List<MusicAlbum>,
    player: MusicPlayerState,
    onAlbumClick: (Long) -> Unit,
) {
    val more = albums.filter { it.id != album.id }
    if (more.isEmpty()) return
    item(key = "more") {
        MusicSection(stringResource(R.string.music_album_more_from, album.artistName)) {
            MusicShelf {
                items(more, key = { it.id }) { other ->
                    AlbumCard(
                        album = other,
                        onClick = { onAlbumClick(other.id) },
                        modifier = Modifier.width(MusicDimens.Card),
                        mark = player.albumMark(other.id),
                    )
                }
            }
        }
    }
}

@Composable
private fun AlbumHero(album: MusicAlbum, tracks: List<MusicTrack>, artistImage: ImageResource?, onArtistClick: () -> Unit) {
    val songs = pluralStringResource(R.plurals.music_count_songs, tracks.size, tracks.size)
    val minutes = stringResource(R.string.music_album_minutes, (album.durationSeconds / 60).roundToInt())
    DetailHero(
        kind = stringResource(R.string.music_label_album),
        title = album.title,
        art = { MusicCover(album.cover, it) },
        quality = album.quality,
        format = remember(tracks) { albumFormat(tracks) },
    ) {
        val hasArtist = album.artistName.isNotEmpty()
        if (hasArtist) HeroArtist(album.artistName, artistImage, onClick = if (album.artistId != null) onArtistClick else null)
        val facts = listOfNotNull(
            album.year.takeIf { it > 0 }?.toString(),
            stringResource(R.string.music_album_songs_length, songs, minutes),
            album.genre.ifEmpty { null },
        )
        facts.forEachIndexed { i, fact -> HeroFact(fact, dot = hasArtist || i > 0) }
    }
}

// The format every track shares ("FLAC · 24-bit / 96 kHz"), or the codecs
// of a mixed album ("FLAC · MP3").
private fun albumFormat(tracks: List<MusicTrack>): String? {
    if (tracks.isEmpty()) return null
    val formats = tracks.map { audioFormat(it.codec, it.bitDepth, it.sampleRate, it.bitrate) }.distinct()
    return formats.singleOrNull() ?: tracks.map { codecName(it.codec, it.sampleRate) }.distinct().joinToString(" · ")
}

// Release year, length and the ℗ line (.album-foot).
@Composable
private fun AlbumFooter(album: MusicAlbum, tracks: List<MusicTrack>) {
    val total = album.durationSeconds.roundToInt()
    val length = if (total >= 3600) {
        stringResource(R.string.music_album_length_hours, total / 3600, total % 3600 / 60)
    } else {
        stringResource(R.string.music_album_length, total / 60, total % 60)
    }
    Column(modifier = Modifier.fillMaxWidth().padding(start = musicGutter(), end = musicGutter(), top = 24.dp)) {
        if (album.year > 0) {
            Text(
                text = stringResource(R.string.music_album_released, album.year),
                color = Color.White,
                fontSize = 14.sp,
                fontWeight = FontWeight.SemiBold,
            )
        }
        val songs = pluralStringResource(R.plurals.music_count_songs, tracks.size, tracks.size)
        Text("$songs · $length", color = TextSecondary, fontSize = 13.sp, lineHeight = 21.sp)
        val credit = listOfNotNull(album.year.takeIf { it > 0 }?.toString(), album.artistName.ifEmpty { null }).joinToString(" ")
        if (credit.isNotEmpty()) Text("℗ $credit", color = TextSecondary, fontSize = 13.sp, lineHeight = 21.sp)
    }
}

@Composable
private fun DiscHeader(track: MusicTrack) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = musicGutter(), top = 16.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Icon(LucideIcons.Album, contentDescription = null, tint = TextSecondary, modifier = Modifier.size(14.dp))
        Text(
            text = stringResource(R.string.music_album_disc, track.discNumber).uppercase(),
            color = TextSecondary,
            fontSize = 12.sp,
            fontWeight = FontWeight.SemiBold,
            letterSpacing = 1.sp,
        )
    }
}
