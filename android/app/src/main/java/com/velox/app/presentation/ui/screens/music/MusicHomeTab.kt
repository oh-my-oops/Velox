package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AlbumCard
import com.velox.app.presentation.ui.screens.music.components.ArtistCard
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicSection
import com.velox.app.presentation.ui.screens.music.components.MusicShelf
import com.velox.app.presentation.ui.screens.music.components.NewPlaylistCard
import com.velox.app.presentation.ui.screens.music.components.PlayMark
import com.velox.app.presentation.ui.screens.music.components.PlaylistCard
import com.velox.app.presentation.ui.screens.music.components.SectionHeader
import com.velox.app.presentation.ui.screens.music.components.ShortcutTile
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.TrackRow
import com.velox.app.presentation.ui.screens.music.components.albumMark
import com.velox.app.presentation.ui.screens.music.components.isWideLayout
import com.velox.app.presentation.ui.screens.music.components.markFor
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.viewmodel.music.MusicHome
import com.velox.app.presentation.viewmodel.music.MusicLibraryActions
import com.velox.app.presentation.viewmodel.music.MusicShortcut
import com.velox.app.presentation.viewmodel.music.MusicTab
import com.velox.app.ui.theme.MusicDimens

// The "All" tab: quick-access tiles, then shelves of new albums, the most
// played songs, artists and playlists. "See all" opens the matching tab.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeTab(
    home: MusicHome,
    player: MusicPlayerState,
    downloads: Map<Long, MusicDownload>,
    menu: TrackMenuActions,
    links: MusicLinks,
    library: MusicLibraryActions,
    onPlay: (List<MusicTrack>, Int) -> Unit,
    listState: LazyListState,
) {
    val wide = isWideLayout()
    val empty = home.shortcuts.isEmpty() && home.newest.isEmpty() && home.artists.isEmpty() && home.playlists.isEmpty()
    PullToRefreshBox(
        isRefreshing = home.loading && home.loaded,
        onRefresh = library::refresh,
        modifier = Modifier.fillMaxSize(),
    ) {
        LazyColumn(state = listState, modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(top = 8.dp, bottom = 32.dp)) {
            when {
                !home.loaded && home.failed -> item(key = "failed") {
                    MusicMessage(LucideIcons.MusicTrack, stringResource(R.string.music_load_failed), onRetry = library::refresh)
                }
                !home.loaded -> item(key = "loading") { MusicLoading() }
                empty -> item(key = "empty") { MusicMessage(LucideIcons.Album, stringResource(R.string.music_empty_library)) }
                else -> {
                    if (home.shortcuts.isNotEmpty()) {
                        item(key = "shortcuts") { Shortcuts(home.shortcuts, if (wide) 4 else 2, player, links) }
                    }
                    shelves(home, player, links, library)
                    mostPlayed(home.mostPlayed, wide, player, downloads, menu, library) { onPlay(home.mostPlayed, it) }
                    people(home, links, library)
                }
            }
        }
    }
}

@Composable
private fun Shortcuts(shortcuts: List<MusicShortcut>, columns: Int, player: MusicPlayerState, links: MusicLinks) {
    Column(
        modifier = Modifier.fillMaxWidth().padding(horizontal = musicGutter()),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        shortcuts.chunked(columns).forEach { row ->
            Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                row.forEach { shortcut ->
                    ShortcutTile(
                        shortcut = shortcut,
                        mark = if (shortcut is MusicShortcut.Album) player.albumMark(shortcut.id) else PlayMark.None,
                        onClick = {
                            when (shortcut) {
                                is MusicShortcut.Album -> links.album(shortcut.id)
                                is MusicShortcut.Playlist -> links.playlist(shortcut.playlist.id)
                            }
                        },
                        modifier = Modifier.weight(1f),
                    )
                }
                repeat(columns - row.size) { Spacer(modifier = Modifier.weight(1f)) }
            }
        }
    }
}

// Recently added albums.
private fun LazyListScope.shelves(home: MusicHome, player: MusicPlayerState, links: MusicLinks, library: MusicLibraryActions) {
    if (home.newest.isEmpty()) return
    item(key = "newest") {
        MusicSection(stringResource(R.string.music_home_recently_added), onSeeAll = { library.seeAll(MusicTab.Albums) }) {
            MusicShelf {
                items(home.newest, key = { it.id }) { album ->
                    AlbumCard(
                        album = album,
                        onClick = { links.album(album.id) },
                        modifier = Modifier.width(MusicDimens.Card),
                        mark = player.albumMark(album.id),
                    )
                }
            }
        }
    }
}

// The six songs played most, in two columns on a tablet.
private fun LazyListScope.mostPlayed(
    tracks: List<MusicTrack>,
    wide: Boolean,
    player: MusicPlayerState,
    downloads: Map<Long, MusicDownload>,
    menu: TrackMenuActions,
    library: MusicLibraryActions,
    onPlay: (Int) -> Unit,
) {
    if (tracks.isEmpty()) return
    item(key = "most-played") {
        SectionHeader(
            title = stringResource(R.string.music_sort_most_played),
            modifier = Modifier.padding(top = 28.dp),
            onSeeAll = { library.seeAll(MusicTab.History) },
        )
    }
    val rows = tracks.withIndex().toList().chunked(if (wide) 2 else 1)
    items(rows, key = { row -> "most-${row.first().index}" }) { row ->
        Row(modifier = Modifier.padding(horizontal = rowGutter()), horizontalArrangement = Arrangement.spacedBy(24.dp)) {
            row.forEach { (index, track) ->
                TrackRow(
                    track = track,
                    mark = player.markFor(track.id),
                    actions = menu,
                    onClick = { onPlay(index) },
                    modifier = Modifier.weight(1f),
                    rank = index + 1,
                    detail = pluralStringResource(R.plurals.music_history_plays, track.playCount, track.playCount),
                    download = downloads[track.id],
                )
            }
            if (wide && row.size == 1) Spacer(modifier = Modifier.weight(1f))
        }
    }
}

// The user's artists and playlists; the playlists start with "New playlist".
private fun LazyListScope.people(home: MusicHome, links: MusicLinks, library: MusicLibraryActions) {
    if (home.artists.isNotEmpty()) {
        item(key = "artists") {
            MusicSection(stringResource(R.string.music_home_your_artists), onSeeAll = { library.seeAll(MusicTab.Artists) }) {
                MusicShelf {
                    items(home.artists, key = { it.id }) { artist ->
                        ArtistCard(artist = artist, onClick = { links.artist(artist.id) }, modifier = Modifier.width(MusicDimens.Card))
                    }
                }
            }
        }
    }
    item(key = "playlists") {
        MusicSection(stringResource(R.string.music_home_your_playlists), onSeeAll = { library.seeAll(MusicTab.Playlists) }) {
            MusicShelf {
                item(key = "new") { NewPlaylistCard(onClick = links.newPlaylist, modifier = Modifier.width(MusicDimens.Card)) }
                items(home.playlists, key = { it.id }) { playlist ->
                    PlaylistCard(
                        playlist = playlist,
                        onClick = { links.playlist(playlist.id) },
                        modifier = Modifier.width(MusicDimens.Card),
                    )
                }
            }
        }
    }
}
