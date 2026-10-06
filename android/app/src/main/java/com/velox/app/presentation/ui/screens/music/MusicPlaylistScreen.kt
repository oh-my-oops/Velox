package com.velox.app.presentation.ui.screens.music

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.DownloadStatus
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicPlaylistItem
import com.velox.app.domain.model.music.downloadStatus
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.ActionMenuItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.BarPlayButton
import com.velox.app.presentation.ui.screens.music.components.ConfirmDialog
import com.velox.app.presentation.ui.screens.music.components.DetailActions
import com.velox.app.presentation.ui.screens.music.components.DetailHero
import com.velox.app.presentation.ui.screens.music.components.DownloadButton
import com.velox.app.presentation.ui.screens.music.components.HeroFact
import com.velox.app.presentation.ui.screens.music.components.MusicDetailPage
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMoreButton
import com.velox.app.presentation.ui.screens.music.components.PlaylistCover
import com.velox.app.presentation.ui.screens.music.components.SongColumns
import com.velox.app.presentation.ui.screens.music.components.SongTableHeader
import com.velox.app.presentation.ui.screens.music.components.SongTableRow
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.coverColor
import com.velox.app.presentation.ui.screens.music.components.detailStatus
import com.velox.app.presentation.ui.screens.music.components.markFor
import com.velox.app.presentation.ui.screens.music.components.menuItem
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.presentation.viewmodel.music.MusicPlaylistViewModel
import com.velox.app.ui.theme.MusicNewCard
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.TextSecondary
import kotlin.math.roundToInt
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.ReorderableLazyListState
import sh.calvin.reorderable.rememberReorderableLazyListState

// A playlist, laid out like an album; its songs can be dragged into a new
// order or removed.
@Composable
fun MusicPlaylistScreen(
    onBack: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit,
    viewModel: MusicPlaylistViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    val downloaded by viewModel.downloaded.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)
    // Also the first load; later ones pick up tracks added elsewhere.
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { viewModel.refresh() }
    LaunchedEffect(viewModel) { viewModel.deleted.collect { onBack() } }

    val actions = remember(viewModel, onAddToPlaylist, onAlbumClick, onArtistClick) {
        TrackMenuActions(
            playNext = { viewModel.playNext(listOf(it)) },
            addToQueue = { viewModel.addToQueue(listOf(it)) },
            addToPlaylist = { onAddToPlaylist(listOf(it.id)) },
            openAlbum = onAlbumClick,
            openArtist = onArtistClick,
            download = { viewModel.download(listOf(it)) },
            removeDownload = { viewModel.removeDownloads(listOf(it.id)) },
        )
    }
    val detail = (state as? MusicDetailState.Ready)?.data
    val items = detail?.items.orEmpty()
    val tracks = remember(items) { items.map { it.track } }
    val color by animateColorAsState(coverColor(detail?.playlist?.covers?.firstOrNull()?.blurhash), tween(600), label = "cover")
    // This playlist is playing when the queue holds exactly its songs.
    val current = tracks.isNotEmpty() && player.queue.map { it.trackId } == tracks.map { it.id }
    val play = {
        when {
            current -> viewModel.togglePlay()
            player.shuffle -> viewModel.shuffle(tracks)
            else -> viewModel.play(tracks)
        }
    }
    val listState = rememberLazyListState()
    val reorderState = rememberReorderableLazyListState(listState) { from, to ->
        // Only the songs (keyed by item id) take part in a drag.
        val fromId = from.key as? Long ?: return@rememberReorderableLazyListState
        val toId = to.key as? Long ?: return@rememberReorderableLazyListState
        viewModel.move(fromId, toId)
    }

    MusicDetailPage(
        title = detail?.playlist?.name.orEmpty(),
        color = color,
        onBack = onBack,
        listState = listState,
        barAction = { BarPlayButton(playing = current && player.isPlaying, onClick = play) },
    ) {
        detailStatus(state, LucideIcons.QueueMusic, viewModel::refresh)
        if (detail != null) {
            val playlist = detail.playlist
            item(key = "hero") { PlaylistHero(playlist) }
            item(key = "actions") {
                DetailActions(
                    playing = current && player.isPlaying,
                    shuffle = player.shuffle,
                    onPlay = play,
                    onShuffle = viewModel::toggleShuffle,
                    enabled = tracks.isNotEmpty(),
                ) {
                    PlaylistButtons(
                        playlist = playlist,
                        status = remember(tracks, downloaded) { downloadStatus(tracks.map { it.id }, downloaded) },
                        onDownload = { viewModel.download(tracks) },
                        onRemoveDownload = { viewModel.removeDownloads(tracks.map { it.id }) },
                        onRename = viewModel::rename,
                        onDelete = viewModel::delete,
                    )
                }
            }
            playlistTracks(
                items = items,
                player = player,
                actions = actions,
                downloaded = downloaded,
                reorderState = reorderState,
                onPlay = { index -> viewModel.play(tracks, index) },
                onRemove = viewModel::remove,
                onDragStopped = viewModel::saveOrder,
            )
        }
    }
}

@Composable
private fun PlaylistHero(playlist: MusicPlaylist) {
    DetailHero(
        kind = stringResource(R.string.music_label_playlist),
        title = playlist.name,
        art = { PlaylistCover(playlist.covers, it) },
    ) {
        val songs = pluralStringResource(R.plurals.music_count_songs, playlist.trackCount, playlist.trackCount)
        val minutes = stringResource(R.string.music_album_minutes, (playlist.durationSeconds / 60).roundToInt())
        HeroFact(stringResource(R.string.music_album_songs_length, songs, minutes), dot = false)
    }
}

// Download, then rename and delete in a menu, each asking first.
@Composable
private fun PlaylistButtons(
    playlist: MusicPlaylist,
    status: DownloadStatus,
    onDownload: () -> Unit,
    onRemoveDownload: () -> Unit,
    onRename: (String) -> Unit,
    onDelete: () -> Unit,
) {
    var renaming by rememberSaveable { mutableStateOf<String?>(null) }
    var confirmDelete by rememberSaveable { mutableStateOf(false) }
    DownloadButton(status = status, name = playlist.name, onDownload = onDownload, onRemove = onRemoveDownload)
    MusicMoreButton(
        items = listOf(
            menuItem(stringResource(R.string.music_action_rename), LucideIcons.Edit) { renaming = playlist.name },
            menuItem(stringResource(R.string.music_action_delete), LucideIcons.Delete, danger = true) { confirmDelete = true },
        ),
        size = 44.dp,
        iconSize = 24.dp,
    )
    renaming?.let { name ->
        RenameDialog(
            name = name,
            onNameChange = { renaming = it },
            onSave = {
                onRename(name)
                renaming = null
            },
            onDismiss = { renaming = null },
        )
    }
    if (confirmDelete) {
        ConfirmDialog(
            text = stringResource(R.string.music_playlist_delete_confirm, playlist.name),
            confirmLabel = stringResource(R.string.music_action_delete),
            onConfirm = onDelete,
            onDismiss = { confirmDelete = false },
        )
    }
}

// The songs, which a long press drags into a new order; or a line saying
// there are none yet.
private fun LazyListScope.playlistTracks(
    items: List<MusicPlaylistItem>,
    player: MusicPlayerState,
    actions: TrackMenuActions,
    downloaded: Map<Long, MusicDownload>,
    reorderState: ReorderableLazyListState,
    onPlay: (Int) -> Unit,
    onRemove: (Long) -> Unit,
    onDragStopped: () -> Unit,
) {
    if (items.isEmpty()) {
        item(key = "empty") { MusicMessage(LucideIcons.QueueMusic, stringResource(R.string.music_playlist_empty)) }
        return
    }
    item(key = "head") { SongTableHeader(SongColumns.Songs) }
    itemsIndexed(items, key = { _, item -> item.itemId }) { index, item ->
        ReorderableItem(reorderState, key = item.itemId) { isDragging ->
            val elevation by animateDpAsState(if (isDragging) 8.dp else 0.dp, label = "drag")
            Surface(
                color = if (isDragging) MusicNewCard else Color.Transparent,
                shadowElevation = elevation,
                modifier = Modifier.padding(horizontal = rowGutter()),
            ) {
                SongTableRow(
                    track = item.track,
                    number = index + 1,
                    mark = player.markFor(item.track.id),
                    actions = actions,
                    onClick = { onPlay(index) },
                    modifier = Modifier.longPressDraggableHandle(onDragStopped = onDragStopped),
                    download = downloaded[item.track.id],
                    extraMenu = listOf(
                        ActionMenuItem.Separator,
                        menuItem(stringResource(R.string.music_action_remove_from_playlist), LucideIcons.Delete, danger = true) {
                            onRemove(item.itemId)
                        },
                    ),
                )
            }
        }
    }
    item(key = "hint") {
        Text(
            text = stringResource(R.string.music_playlist_reorder_hint),
            color = TextSecondary,
            fontSize = 12.sp,
            modifier = Modifier.padding(horizontal = musicGutter(), vertical = 16.dp),
        )
    }
}

@Composable
private fun RenameDialog(name: String, onNameChange: (String) -> Unit, onSave: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.music_action_rename), color = NetflixWhite) },
        text = {
            OutlinedTextField(
                value = name,
                onValueChange = { onNameChange(it.take(MAX_NAME_LENGTH)) },
                label = { Text(stringResource(R.string.music_playlist_name)) },
                singleLine = true,
                colors = musicTextFieldColors(),
            )
        },
        confirmButton = {
            TextButton(onClick = onSave, enabled = name.isNotBlank()) {
                Text(stringResource(R.string.music_action_save), color = if (name.isNotBlank()) NetflixRed else NetflixLightGray)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text(stringResource(R.string.music_action_cancel), color = NetflixWhite) }
        },
        containerColor = NetflixDark,
    )
}

// The server's limit for a playlist name.
internal const val MAX_NAME_LENGTH = 200

@Composable
internal fun musicTextFieldColors() = OutlinedTextFieldDefaults.colors(
    focusedTextColor = NetflixWhite,
    unfocusedTextColor = NetflixWhite,
    focusedBorderColor = NetflixRed,
    unfocusedBorderColor = NetflixGray,
    focusedLabelColor = NetflixRed,
    unfocusedLabelColor = NetflixLightGray,
    cursorColor = NetflixRed,
)
