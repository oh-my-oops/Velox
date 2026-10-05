package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.itemsIndexed
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.ArtistCard
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.PlaylistCard
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.TrackRow
import com.velox.app.presentation.ui.screens.music.components.sortLabel
import com.velox.app.presentation.viewmodel.music.MusicList
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// The next page loads once this close to the end of a list.
private const val LOAD_AHEAD = 12

private val ALBUM_SORTS = listOf("title", "artist", "year", "added")
private val SONG_SORTS = listOf("title", "artist", "album", "added")

@Composable
fun AlbumsTab(
    list: MusicList<MusicAlbum>,
    searching: Boolean,
    sort: String,
    onSortChange: (String) -> Unit,
    onAlbumClick: (Long) -> Unit,
    onLoadMore: () -> Unit,
    onRefresh: () -> Unit,
) {
    ListToolbar(sort = sort, sorts = ALBUM_SORTS, onSortChange = onSortChange)
    MusicListContent(list, LucideIcons.Album, emptyText(searching), onRefresh) {
        MusicGrid(list, key = { it.id }, onLoadMore = onLoadMore) { album ->
            AlbumCard(album = album, onClick = { onAlbumClick(album.id) })
        }
    }
}

@Composable
fun ArtistsTab(
    list: MusicList<MusicArtist>,
    searching: Boolean,
    onArtistClick: (Long) -> Unit,
    onLoadMore: () -> Unit,
    onRefresh: () -> Unit,
) {
    MusicListContent(list, LucideIcons.Mic, emptyText(searching), onRefresh) {
        MusicGrid(list, key = { it.id }, onLoadMore = onLoadMore) { artist ->
            ArtistCard(artist = artist, onClick = { onArtistClick(artist.id) })
        }
    }
}

@Composable
fun SongsTab(
    list: MusicList<MusicTrack>,
    searching: Boolean,
    sort: String,
    player: MusicPlayerState,
    actions: TrackMenuActions,
    onSortChange: (String) -> Unit,
    onPlay: (Int) -> Unit,
    onShuffleAll: () -> Unit,
    onLoadMore: () -> Unit,
    onRefresh: () -> Unit,
) {
    ListToolbar(sort = sort, sorts = SONG_SORTS, onSortChange = onSortChange) {
        Button(
            onClick = onShuffleAll,
            enabled = list.items.isNotEmpty(),
            colors = ButtonDefaults.buttonColors(containerColor = NetflixRed, contentColor = NetflixWhite),
        ) {
            Icon(LucideIcons.Shuffle, contentDescription = null, modifier = Modifier.size(18.dp))
            Spacer(modifier = Modifier.width(6.dp))
            Text(stringResource(R.string.music_action_shuffle_all), fontWeight = FontWeight.SemiBold)
        }
    }
    MusicListContent(list, LucideIcons.MusicTrack, emptyText(searching), onRefresh) {
        val currentId = player.current?.trackId
        LazyColumn(modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 8.dp)) {
            itemsIndexed(list.items, key = { index, track -> "${track.id}-$index" }) { index, track ->
                if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { onLoadMore() }
                TrackRow(
                    track = track,
                    isCurrent = track.id == currentId,
                    isPlaying = player.isPlaying,
                    actions = actions,
                    onClick = { onPlay(index) },
                )
            }
            if (list.loadingMore) item { MusicLoading(Modifier.height(64.dp)) }
        }
    }
}

@Composable
fun PlaylistsTab(list: MusicList<MusicPlaylist>, onPlaylistClick: (Long) -> Unit, onRefresh: () -> Unit) {
    MusicListContent(list, LucideIcons.QueueMusic, stringResource(R.string.music_empty_playlists), onRefresh) {
        MusicGrid(list, key = { it.id }, onLoadMore = {}) { playlist ->
            PlaylistCard(playlist = playlist, onClick = { onPlaylistClick(playlist.id) })
        }
    }
}

@Composable
private fun emptyText(searching: Boolean): String =
    stringResource(if (searching) R.string.music_empty_search else R.string.music_empty_library)

// Loading, error and empty states around a list, with pull-to-refresh.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun <T> MusicListContent(
    list: MusicList<T>,
    emptyIcon: ImageVector,
    emptyText: String,
    onRefresh: () -> Unit,
    content: @Composable () -> Unit,
) {
    PullToRefreshBox(
        isRefreshing = list.loading && list.items.isNotEmpty(),
        onRefresh = onRefresh,
        modifier = Modifier.fillMaxSize(),
    ) {
        when {
            list.items.isNotEmpty() -> content()
            !list.loaded && !list.failed -> MusicLoading()
            // Scrollable, so pulling down works here too.
            else -> Column(modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState())) {
                if (list.failed) {
                    MusicMessage(emptyIcon, stringResource(R.string.music_load_failed), onRetry = onRefresh)
                } else {
                    MusicMessage(emptyIcon, emptyText)
                }
            }
        }
    }
}

@Composable
private fun <T> MusicGrid(
    list: MusicList<T>,
    key: (T) -> Any,
    onLoadMore: () -> Unit,
    itemContent: @Composable (T) -> Unit,
) {
    LazyVerticalGrid(
        columns = GridCells.Adaptive(minSize = 150.dp),
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(16.dp),
        horizontalArrangement = Arrangement.spacedBy(16.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        itemsIndexed(list.items, key = { _, item -> key(item) }) { index, item ->
            if (index >= list.items.size - LOAD_AHEAD) LaunchedEffect(list.items.size) { onLoadMore() }
            itemContent(item)
        }
        if (list.loadingMore) {
            item(span = { GridItemSpan(maxLineSpan) }) { MusicLoading(Modifier.height(64.dp)) }
        }
    }
}

@Composable
private fun ListToolbar(
    sort: String,
    sorts: List<String>,
    onSortChange: (String) -> Unit,
    leading: @Composable () -> Unit = {},
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        leading()
        Spacer(modifier = Modifier.weight(1f))
        SortMenu(sort = sort, sorts = sorts, onSortChange = onSortChange)
    }
}

@Composable
private fun SortMenu(sort: String, sorts: List<String>, onSortChange: (String) -> Unit) {
    var expanded by remember { mutableStateOf(false) }
    Box {
        TextButton(onClick = { expanded = true }) {
            Text(stringResource(sortLabel(sort)), color = NetflixWhite)
            Icon(LucideIcons.ArrowDropDown, contentDescription = stringResource(R.string.music_sort), tint = NetflixLightGray)
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            sorts.forEach { option ->
                DropdownMenuItem(
                    text = { Text(stringResource(sortLabel(option))) },
                    onClick = {
                        expanded = false
                        onSortChange(option)
                    },
                    trailingIcon = if (option == sort) {
                        { Icon(LucideIcons.Check, contentDescription = null) }
                    } else {
                        null
                    },
                )
            }
        }
    }
}
