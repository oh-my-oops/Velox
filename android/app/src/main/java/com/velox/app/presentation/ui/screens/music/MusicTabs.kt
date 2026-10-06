package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyGridScope
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.itemsIndexed
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import com.velox.app.R
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.AlbumListRow
import com.velox.app.presentation.ui.screens.music.components.ArtistCard
import com.velox.app.presentation.ui.screens.music.components.MusicIconButton
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicSearchBox
import com.velox.app.presentation.ui.screens.music.components.MusicToolbar
import com.velox.app.presentation.ui.screens.music.components.NewPlaylistCard
import com.velox.app.presentation.ui.screens.music.components.PlaylistCard
import com.velox.app.presentation.ui.screens.music.components.Segmented
import com.velox.app.presentation.ui.screens.music.components.SortButton
import com.velox.app.presentation.ui.screens.music.components.albumMark
import com.velox.app.presentation.ui.screens.music.components.isWideLayout
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.ui.screens.music.components.qualityOptions
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.ui.screens.music.components.sortOptions
import com.velox.app.presentation.viewmodel.music.MusicLibraryActions
import com.velox.app.presentation.viewmodel.music.MusicList
import com.velox.app.presentation.viewmodel.music.MusicUiState
import com.velox.app.ui.theme.MusicDimens

// The next page loads once this close to the end of a list.
internal const val LOAD_AHEAD = 12

@Composable
fun AlbumsTab(
    state: MusicUiState,
    player: MusicPlayerState,
    library: MusicLibraryActions,
    links: MusicLinks,
    grid: Boolean,
    onGridChange: (Boolean) -> Unit,
    gridState: LazyGridState,
    listState: LazyListState,
) {
    val list = state.albums
    val toolbar = @Composable { gutter: Dp ->
        MusicToolbar(gutter = gutter) {
            val center = Modifier.align(Alignment.CenterVertically)
            MusicSearchBox(state.query, library::setQuery, center)
            Segmented(qualityOptions(), state.albumQuality, library::setAlbumQuality, center)
            Spacer(modifier = Modifier.weight(1f))
            SortButton(sortOptions("title", "artist", "year", "added"), state.albumSort, library::setAlbumSort, center)
            MusicIconButton(
                icon = if (grid) LucideIcons.ListIcon else LucideIcons.GridView,
                contentDescription = stringResource(R.string.music_change_view),
                onClick = { onGridChange(!grid) },
                modifier = center,
            )
        }
    }
    val empty = emptyText(state.search.isNotEmpty() || state.albumQuality != null)
    RefreshBox(list, library) {
        if (grid) {
            LibraryGrid(gridState) {
                item(key = "toolbar", span = { GridItemSpan(maxLineSpan) }) { toolbar(0.dp) }
                pagedItems(list, key = { it.id }, onLoadMore = library::loadMore) { album ->
                    AlbumCard(
                        album = album,
                        onClick = { links.album(album.id) },
                        modifier = Modifier.padding(bottom = 26.dp),
                        mark = player.albumMark(album.id),
                    )
                }
                gridStatus(list, LucideIcons.Album, empty, library::refresh)
            }
        } else {
            LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 32.dp)) {
                item(key = "toolbar") { toolbar(musicGutter()) }
                itemsIndexed(list.items, key = { _, album -> album.id }) { index, album ->
                    if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { library.loadMore() }
                    AlbumListRow(
                        album = album,
                        mark = player.albumMark(album.id),
                        onClick = { links.album(album.id) },
                        modifier = Modifier.padding(horizontal = rowGutter()),
                    )
                }
                listStatus(list, LucideIcons.Album, empty, library::refresh)
            }
        }
    }
}

@Composable
fun ArtistsTab(state: MusicUiState, library: MusicLibraryActions, links: MusicLinks, gridState: LazyGridState) {
    val list = state.artists
    val empty = emptyText(state.search.isNotEmpty())
    RefreshBox(list, library) {
        LibraryGrid(gridState) {
            item(key = "toolbar", span = { GridItemSpan(maxLineSpan) }) {
                MusicToolbar(gutter = 0.dp) {
                    val center = Modifier.align(Alignment.CenterVertically)
                    MusicSearchBox(state.query, library::setQuery, center)
                    Spacer(modifier = Modifier.weight(1f))
                    SortButton(sortOptions("name", "added"), state.artistSort, library::setArtistSort, center)
                }
            }
            pagedItems(list, key = { it.id }, onLoadMore = library::loadMore) { artist ->
                ArtistCard(artist = artist, onClick = { links.artist(artist.id) }, modifier = Modifier.padding(bottom = 26.dp))
            }
            gridStatus(list, LucideIcons.Mic, empty, library::refresh)
        }
    }
}

// The user's playlists, after a card that starts a new one. The server sends
// them most recently changed first; "Name" sorts them here.
@Composable
fun PlaylistsTab(state: MusicUiState, library: MusicLibraryActions, links: MusicLinks, gridState: LazyGridState) {
    val list = state.playlists
    val sorted = remember(list, state.playlistSort) {
        if (state.playlistSort == "name") list.copy(items = list.items.sortedBy { it.name.lowercase() }) else list
    }
    RefreshBox(list, library) {
        LibraryGrid(gridState) {
            item(key = "toolbar", span = { GridItemSpan(maxLineSpan) }) {
                MusicToolbar(gutter = 0.dp) {
                    Spacer(modifier = Modifier.weight(1f))
                    SortButton(sortOptions("updated", "name"), state.playlistSort, library::setPlaylistSort)
                }
            }
            if (list.loaded) {
                item(key = "new") { NewPlaylistCard(onClick = links.newPlaylist, modifier = Modifier.padding(bottom = 26.dp)) }
            }
            pagedItems(sorted, key = { it.id }, onLoadMore = {}) { playlist ->
                PlaylistCard(playlist = playlist, onClick = { links.playlist(playlist.id) }, modifier = Modifier.padding(bottom = 26.dp))
            }
            if (!list.loaded || list.failed) gridStatus(list, LucideIcons.QueueMusic, "", library::refresh)
        }
    }
}

// Album, artist and playlist cards: two columns on a phone, as many 176dp
// columns as fit on a tablet.
@Composable
private fun LibraryGrid(state: LazyGridState, content: LazyGridScope.() -> Unit) {
    val gutter = musicGutter()
    LazyVerticalGrid(
        columns = if (isWideLayout()) GridCells.Adaptive(MusicDimens.Card) else GridCells.Fixed(2),
        state = state,
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = gutter, end = gutter, bottom = 32.dp),
        horizontalArrangement = Arrangement.spacedBy(18.dp),
        content = content,
    )
}

private fun <T> LazyGridScope.pagedItems(
    list: MusicList<T>,
    key: (T) -> Any,
    onLoadMore: () -> Unit,
    itemContent: @Composable (T) -> Unit,
) {
    itemsIndexed(list.items, key = { _, item -> key(item) }) { index, item ->
        if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { onLoadMore() }
        itemContent(item)
    }
    if (list.loadingMore) item(span = { GridItemSpan(maxLineSpan) }) { MusicLoading(Modifier.height(64.dp)) }
}

private fun <T> LazyGridScope.gridStatus(list: MusicList<T>, icon: ImageVector, emptyText: String, onRetry: () -> Unit) {
    if (list.items.isNotEmpty()) return
    item(key = "status", span = { GridItemSpan(maxLineSpan) }) { ListStatus(list, icon, emptyText, onRetry) }
}

internal fun <T> LazyListScope.listStatus(
    list: MusicList<T>,
    icon: ImageVector,
    emptyText: String,
    onRetry: () -> Unit,
) {
    if (list.items.isNotEmpty()) {
        if (list.loadingMore) item(key = "more") { MusicLoading(Modifier.height(64.dp)) }
        return
    }
    item(key = "status") { ListStatus(list, icon, emptyText, onRetry) }
}

// Shown in place of an empty list: loading, failed (with retry) or empty.
@Composable
private fun <T> ListStatus(list: MusicList<T>, icon: ImageVector, emptyText: String, onRetry: () -> Unit) {
    when {
        list.failed -> MusicMessage(icon, stringResource(R.string.music_load_failed), onRetry = onRetry)
        !list.loaded -> MusicLoading()
        else -> MusicMessage(icon, emptyText)
    }
}

// Pull-to-refresh around a list.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun <T> RefreshBox(list: MusicList<T>, library: MusicLibraryActions, content: @Composable () -> Unit) {
    PullToRefreshBox(
        isRefreshing = list.loading && list.items.isNotEmpty(),
        onRefresh = library::refresh,
        modifier = Modifier.fillMaxSize(),
    ) {
        content()
    }
}

@Composable
internal fun emptyText(searching: Boolean): String =
    stringResource(if (searching) R.string.music_empty_search else R.string.music_empty_library)
