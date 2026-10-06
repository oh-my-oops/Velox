package com.velox.app.presentation.ui.screens.music

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.foundation.lazy.grid.rememberLazyGridState
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.key
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.NotificationBell
import com.velox.app.presentation.ui.screens.music.components.MusicChip
import com.velox.app.presentation.ui.screens.music.components.MusicIconButton
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.coverColor
import com.velox.app.presentation.ui.screens.music.components.isWideLayout
import com.velox.app.presentation.ui.screens.music.components.libraryTint
import com.velox.app.presentation.ui.screens.music.components.musicGutter
import com.velox.app.presentation.viewmodel.music.MusicTab
import com.velox.app.presentation.viewmodel.music.MusicViewModel
import com.velox.app.ui.theme.MusicBackground
import com.velox.app.ui.theme.MusicDimens

// The Music tab: shortcuts and shelves under "All", then albums, artists,
// songs, playlists and the listening history, all under a glow in the colour
// of the playing cover.
@Composable
fun MusicScreen(
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onPlaylistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit, // no tracks: a new, empty playlist
    onNotificationsClick: () -> Unit,
    onSearchClick: () -> Unit,
    onSettingsClick: () -> Unit,
    onDownloadsClick: () -> Unit,
    viewModel: MusicViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    val downloaded by viewModel.downloaded.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { viewModel.onResume() }

    val trackActions = remember(viewModel, onAddToPlaylist, onAlbumClick, onArtistClick) {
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
    val links = remember(onAlbumClick, onArtistClick, onPlaylistClick, onAddToPlaylist) {
        MusicLinks(onAlbumClick, onArtistClick, onPlaylistClick) { onAddToPlaylist(emptyList()) }
    }

    // A tab opens at its top, as in the design.
    val listState = key(state.tab) { rememberLazyListState() }
    val gridState = key(state.tab) { rememberLazyGridState() }
    var albumGrid by rememberSaveable { mutableStateOf(true) }
    val usesGrid = state.tab == MusicTab.Artists || state.tab == MusicTab.Playlists || (state.tab == MusicTab.Albums && albumGrid)
    val scrolledPx = remember(usesGrid, listState, gridState) {
        { if (usesGrid) gridState.topOffset() else listState.topOffset() }
    }
    val scrollThreshold = with(LocalDensity.current) { 4.dp.roundToPx() }
    val scrolled by remember(scrolledPx) { derivedStateOf { scrolledPx() > scrollThreshold } }
    val cover by animateColorAsState(coverColor(player.current?.blurhash), tween(600), label = "cover")

    Box(modifier = Modifier.fillMaxSize().background(MusicBackground)) {
        LibraryTint(cover, scrolledPx)
        Column(modifier = Modifier.fillMaxSize()) {
            LibraryHeader(tab = state.tab, scrolled = scrolled, onSelect = viewModel::selectTab) {
                NotificationBell(onClick = onNotificationsClick)
                MusicIconButton(LucideIcons.DownloadDone, stringResource(R.string.music_downloads_title), onDownloadsClick)
                MusicIconButton(LucideIcons.Search, stringResource(R.string.action_search), onSearchClick)
                MusicIconButton(LucideIcons.Settings, stringResource(R.string.settings_title), onSettingsClick)
            }
            val onPlay: (List<MusicTrack>, Int) -> Unit = viewModel::play
            when (state.tab) {
                MusicTab.All -> HomeTab(state.home, player, downloaded, trackActions, links, viewModel, onPlay, listState)
                MusicTab.Albums -> AlbumsTab(
                    state = state,
                    player = player,
                    library = viewModel,
                    links = links,
                    grid = albumGrid,
                    onGridChange = { albumGrid = it },
                    gridState = gridState,
                    listState = listState,
                )
                MusicTab.Artists -> ArtistsTab(state, viewModel, links, gridState)
                MusicTab.Songs -> SongsTab(state, player, downloaded, trackActions, viewModel, onPlay, listState)
                MusicTab.Playlists -> PlaylistsTab(state, viewModel, links, gridState)
                MusicTab.History -> HistoryTab(state, player, downloaded, trackActions, viewModel, onPlay, listState)
            }
        }
    }
}

// How far a list is from its top, in px; past the first item it is "far".
private fun LazyListState.topOffset(): Int = if (firstVisibleItemIndex == 0) firstVisibleItemScrollOffset else Int.MAX_VALUE

private fun LazyGridState.topOffset(): Int = if (firstVisibleItemIndex == 0) firstVisibleItemScrollOffset else Int.MAX_VALUE

// The glow at the top (.lib-tint), which scrolls away with the list.
@Composable
private fun LibraryTint(cover: Color, scrolledPx: () -> Int) {
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(MusicDimens.LibraryTint)
            .graphicsLayer {
                translationY = -scrolledPx().coerceAtMost(size.height.toInt()).toFloat()
            }
            .background(libraryTint(cover)),
    )
}

// Title, tab chips and actions (.lib-head). The chips wrap under the title on
// a phone; it turns dark once the list scrolls under it.
@Composable
private fun LibraryHeader(
    tab: MusicTab,
    scrolled: Boolean,
    onSelect: (MusicTab) -> Unit,
    actions: @Composable RowScope.() -> Unit,
) {
    val background by animateColorAsState(
        targetValue = if (scrolled) MusicBackground.copy(alpha = 0.9f) else Color.Transparent,
        animationSpec = tween(250),
        label = "header",
    )
    val wide = isWideLayout()
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(background)
            .statusBarsPadding()
            .padding(start = musicGutter(), end = musicGutter() - 8.dp, top = 10.dp, bottom = 12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = stringResource(R.string.music_title),
                color = Color.White,
                fontSize = 26.sp,
                fontWeight = FontWeight.ExtraBold,
                letterSpacing = (-0.52).sp,
                maxLines = 1,
            )
            if (wide) {
                TabChips(tab, onSelect, Modifier.weight(1f).padding(horizontal = 20.dp))
            } else {
                Spacer(modifier = Modifier.weight(1f))
            }
            Row(horizontalArrangement = Arrangement.spacedBy(2.dp), verticalAlignment = Alignment.CenterVertically, content = actions)
        }
        if (!wide) TabChips(tab, onSelect, Modifier.padding(top = 12.dp))
    }
}

@Composable
private fun TabChips(selected: MusicTab, onSelect: (MusicTab) -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        MusicTab.entries.forEach { tab ->
            MusicChip(label = stringResource(tab.label()), selected = tab == selected, onClick = { onSelect(tab) })
        }
    }
}

private fun MusicTab.label(): Int = when (this) {
    MusicTab.All -> R.string.music_tab_all
    MusicTab.Albums -> R.string.music_tab_albums
    MusicTab.Artists -> R.string.music_tab_artists
    MusicTab.Songs -> R.string.music_tab_songs
    MusicTab.Playlists -> R.string.music_tab_playlists
    MusicTab.History -> R.string.music_tab_history
}
