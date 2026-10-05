package com.velox.app.presentation.ui.screens.music

import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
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
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.MusicPlaylistDetail
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.ActionMenuItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.MusicDetailHeader
import com.velox.app.presentation.ui.screens.music.components.MusicDetailScaffold
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMeta
import com.velox.app.presentation.ui.screens.music.components.MusicMoreButton
import com.velox.app.presentation.ui.screens.music.components.MusicPlayButtons
import com.velox.app.presentation.ui.screens.music.components.PlaylistCover
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.TrackRow
import com.velox.app.presentation.ui.screens.music.components.formatSeconds
import com.velox.app.presentation.ui.screens.music.components.menuItem
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.presentation.viewmodel.music.MusicPlaylistViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import sh.calvin.reorderable.ReorderableItem
import sh.calvin.reorderable.rememberReorderableLazyListState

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
        )
    }

    MusicDetailScaffold(onBack = onBack) {
        when (val s = state) {
            MusicDetailState.Loading -> MusicLoading()
            MusicDetailState.NotFound -> MusicMessage(LucideIcons.QueueMusic, stringResource(R.string.music_not_found))
            MusicDetailState.Failed ->
                MusicMessage(LucideIcons.QueueMusic, stringResource(R.string.music_load_failed), onRetry = viewModel::refresh)
            is MusicDetailState.Ready -> PlaylistContent(
                detail = s.data,
                player = player,
                actions = actions,
                onPlay = { index -> viewModel.play(s.data.items.map { it.track }, index) },
                onShuffle = { viewModel.shuffle(s.data.items.map { it.track }) },
                onRename = viewModel::rename,
                onDelete = viewModel::delete,
                onRemove = viewModel::remove,
                onMove = viewModel::move,
                onMoveDone = viewModel::saveOrder,
            )
        }
    }
}

@Composable
private fun PlaylistContent(
    detail: MusicPlaylistDetail,
    player: MusicPlayerState,
    actions: TrackMenuActions,
    onPlay: (Int) -> Unit,
    onShuffle: () -> Unit,
    onRename: (String) -> Unit,
    onDelete: () -> Unit,
    onRemove: (Long) -> Unit,
    onMove: (Long, Long) -> Unit,
    onMoveDone: () -> Unit,
) {
    val playlist = detail.playlist
    val items = detail.items
    val currentId = player.current?.trackId
    var renaming by rememberSaveable { mutableStateOf<String?>(null) }
    var confirmDelete by rememberSaveable { mutableStateOf(false) }

    val listState = rememberLazyListState()
    val reorderState = rememberReorderableLazyListState(listState) { from, to ->
        // Only the songs (keyed by item id) take part in a drag.
        val fromId = from.key as? Long ?: return@rememberReorderableLazyListState
        val toId = to.key as? Long ?: return@rememberReorderableLazyListState
        onMove(fromId, toId)
    }
    val removeLabel = stringResource(R.string.music_action_remove_from_playlist)

    LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 16.dp)) {
        item(key = "header") {
            MusicDetailHeader(
                art = { PlaylistCover(playlist.covers, Modifier.fillMaxWidth()) },
                eyebrow = stringResource(R.string.music_label_playlist),
                title = playlist.name,
                meta = {
                    MusicMeta(
                        lead = null,
                        onLeadClick = null,
                        rest = listOf(
                            pluralStringResource(R.plurals.music_count_songs, playlist.trackCount, playlist.trackCount),
                            formatSeconds(playlist.durationSeconds),
                        ),
                    )
                },
            ) {
                MusicPlayButtons(onPlay = { onPlay(0) }, onShuffle = onShuffle, enabled = items.isNotEmpty())
                MusicMoreButton(
                    items = listOf(
                        menuItem(stringResource(R.string.music_action_rename), LucideIcons.Edit) { renaming = playlist.name },
                        menuItem(stringResource(R.string.music_action_delete), LucideIcons.Delete, danger = true) {
                            confirmDelete = true
                        },
                    ),
                )
            }
        }
        if (items.isEmpty()) {
            item(key = "empty") { MusicMessage(LucideIcons.QueueMusic, stringResource(R.string.music_playlist_empty)) }
        } else {
            item(key = "hint") {
                Text(
                    text = stringResource(R.string.music_playlist_reorder_hint),
                    color = NetflixLightGray,
                    fontSize = 12.sp,
                    modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                )
            }
            itemsIndexed(items, key = { _, item -> item.itemId }) { index, item ->
                ReorderableItem(reorderState, key = item.itemId) { isDragging ->
                    val elevation by animateDpAsState(if (isDragging) 8.dp else 0.dp, label = "drag")
                    Surface(color = if (isDragging) NetflixGray else NetflixBlack, shadowElevation = elevation) {
                        TrackRow(
                            track = item.track,
                            isCurrent = item.track.id == currentId,
                            isPlaying = player.isPlaying,
                            actions = actions,
                            onClick = { onPlay(index) },
                            modifier = Modifier.longPressDraggableHandle(onDragStopped = onMoveDone),
                            extraMenu = listOf(
                                ActionMenuItem.Separator,
                                menuItem(removeLabel, LucideIcons.Delete, danger = true) { onRemove(item.itemId) },
                            ),
                        )
                    }
                }
            }
        }
    }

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
        AlertDialog(
            onDismissRequest = { confirmDelete = false },
            text = { Text(stringResource(R.string.music_playlist_delete_confirm, playlist.name), color = NetflixWhite) },
            confirmButton = {
                TextButton(
                    onClick = {
                        confirmDelete = false
                        onDelete()
                    },
                ) {
                    Text(stringResource(R.string.music_action_delete), color = NetflixRed)
                }
            },
            dismissButton = {
                TextButton(onClick = { confirmDelete = false }) {
                    Text(stringResource(R.string.music_action_cancel), color = NetflixWhite)
                }
            },
            containerColor = NetflixDark,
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
