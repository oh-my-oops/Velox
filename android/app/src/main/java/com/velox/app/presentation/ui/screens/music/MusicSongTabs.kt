package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.ConfirmDialog
import com.velox.app.presentation.ui.screens.music.components.MusicSearchBox
import com.velox.app.presentation.ui.screens.music.components.MusicToolbar
import com.velox.app.presentation.ui.screens.music.components.PillButton
import com.velox.app.presentation.ui.screens.music.components.PlayFab
import com.velox.app.presentation.ui.screens.music.components.Segmented
import com.velox.app.presentation.ui.screens.music.components.SongColumns
import com.velox.app.presentation.ui.screens.music.components.SongTableHeader
import com.velox.app.presentation.ui.screens.music.components.SongTableRow
import com.velox.app.presentation.ui.screens.music.components.SortButton
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.TrackRow
import com.velox.app.presentation.ui.screens.music.components.isWideLayout
import com.velox.app.presentation.ui.screens.music.components.markFor
import com.velox.app.presentation.ui.screens.music.components.qualityOptions
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.ui.screens.music.components.sortLabel
import com.velox.app.presentation.ui.screens.music.components.sortOptions
import com.velox.app.presentation.viewmodel.music.MusicLibraryActions
import com.velox.app.presentation.viewmodel.music.MusicUiState

// Every song as a table; on a tablet it also shows the album and when the
// song was added. Playing one queues everything loaded so far.
@Composable
fun SongsTab(
    state: MusicUiState,
    player: MusicPlayerState,
    downloads: Map<Long, MusicDownload>,
    menu: TrackMenuActions,
    library: MusicLibraryActions,
    onPlay: (List<MusicTrack>, Int) -> Unit,
    listState: LazyListState,
) {
    val list = state.songs
    val columns = if (isWideLayout()) SongColumns.Wide else SongColumns.Songs
    val empty = emptyText(state.search.isNotEmpty() || state.songQuality != null)
    RefreshBox(list, library) {
        LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 32.dp)) {
            item(key = "toolbar") {
                MusicToolbar {
                    val center = Modifier.align(Alignment.CenterVertically)
                    MusicSearchBox(state.query, library::setQuery, center)
                    Segmented(qualityOptions(), state.songQuality, library::setSongQuality, center)
                    Spacer(modifier = Modifier.weight(1f))
                    SortButton(sortOptions("title", "artist", "album", "added"), state.songSort, library::setSongSort, center)
                    PillButton(
                        text = stringResource(R.string.music_action_shuffle_all),
                        icon = LucideIcons.Shuffle,
                        onClick = library::shuffleAll,
                        modifier = center,
                        enabled = list.items.isNotEmpty(),
                    )
                    PlayFab(
                        playing = false,
                        onClick = { onPlay(list.items, 0) },
                        modifier = center,
                        size = 48.dp,
                        iconSize = 20.dp,
                        enabled = list.items.isNotEmpty(),
                    )
                }
            }
            if (list.items.isNotEmpty()) item(key = "head") { SongTableHeader(columns) }
            itemsIndexed(list.items, key = { index, track -> "${track.id}-$index" }) { index, track ->
                if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { library.loadMore() }
                SongTableRow(
                    track = track,
                    number = index + 1,
                    mark = player.markFor(track.id),
                    actions = menu,
                    onClick = { onPlay(list.items, index) },
                    modifier = Modifier.padding(horizontal = rowGutter()),
                    columns = columns,
                    download = downloads[track.id],
                )
            }
            listStatus(list, LucideIcons.MusicTrack, empty, library::refresh)
        }
    }
}

// The songs the user listened to, most recent or most played first.
@Composable
fun HistoryTab(
    state: MusicUiState,
    player: MusicPlayerState,
    downloads: Map<Long, MusicDownload>,
    menu: TrackMenuActions,
    library: MusicLibraryActions,
    onPlay: (List<MusicTrack>, Int) -> Unit,
    listState: LazyListState,
) {
    val list = state.history
    val mostPlayed = state.historySort == "most_played"
    var confirmClear by rememberSaveable { mutableStateOf(false) }
    val empty = stringResource(R.string.music_history_empty)
    RefreshBox(list, library) {
        LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 32.dp)) {
            item(key = "toolbar") {
                MusicToolbar {
                    val center = Modifier.align(Alignment.CenterVertically)
                    Segmented(
                        options = listOf("recent", "most_played").map { it to stringResource(sortLabel(it)) },
                        selected = state.historySort,
                        onSelect = library::setHistorySort,
                        modifier = center,
                    )
                    Spacer(modifier = Modifier.weight(1f))
                    PillButton(
                        text = stringResource(R.string.music_history_clear),
                        icon = LucideIcons.Delete,
                        onClick = { confirmClear = true },
                        modifier = center,
                        enabled = list.items.isNotEmpty(),
                    )
                }
            }
            itemsIndexed(list.items, key = { index, track -> "${track.id}-$index" }) { index, track ->
                if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { library.loadMore() }
                TrackRow(
                    track = track,
                    mark = player.markFor(track.id),
                    actions = menu,
                    onClick = { onPlay(list.items, index) },
                    modifier = Modifier.padding(horizontal = rowGutter()),
                    detail = if (mostPlayed) {
                        pluralStringResource(R.plurals.music_history_plays, track.playCount, track.playCount)
                    } else {
                        null
                    },
                    download = downloads[track.id],
                )
            }
            listStatus(list, LucideIcons.History, empty, library::refresh)
        }
    }
    if (confirmClear) {
        ConfirmDialog(
            text = stringResource(R.string.music_history_clear_confirm),
            confirmLabel = stringResource(R.string.music_action_delete),
            onConfirm = library::clearHistory,
            onDismiss = { confirmClear = false },
        )
    }
}
