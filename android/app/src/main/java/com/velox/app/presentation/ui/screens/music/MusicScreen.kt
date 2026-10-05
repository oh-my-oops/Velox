package com.velox.app.presentation.ui.screens.music

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.NotificationBell
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.viewmodel.music.MusicTab
import com.velox.app.presentation.viewmodel.music.MusicViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// The Music tab: albums, artists, songs and playlists, with search.
@Composable
fun MusicScreen(
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onPlaylistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit,
    onNotificationsClick: () -> Unit,
    onSearchClick: () -> Unit,
    onSettingsClick: () -> Unit,
    viewModel: MusicViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) { viewModel.onResume() }

    val trackActions = remember(viewModel, onAddToPlaylist, onAlbumClick, onArtistClick) {
        TrackMenuActions(
            playNext = { viewModel.playNext(listOf(it)) },
            addToQueue = { viewModel.addToQueue(listOf(it)) },
            addToPlaylist = { onAddToPlaylist(listOf(it.id)) },
            openAlbum = onAlbumClick,
            openArtist = onArtistClick,
        )
    }

    MusicScaffold(
        onNotificationsClick = onNotificationsClick,
        onSearchClick = onSearchClick,
        onSettingsClick = onSettingsClick,
    ) {
        if (state.tab != MusicTab.Playlists) {
            MusicSearchField(query = state.query, onQueryChange = viewModel::setQuery)
        }
        MusicTabChips(selected = state.tab, onSelect = viewModel::selectTab)
        when (state.tab) {
            MusicTab.Albums -> AlbumsTab(
                list = state.albums,
                searching = state.search.isNotEmpty(),
                sort = state.albumSort,
                onSortChange = viewModel::setAlbumSort,
                onAlbumClick = onAlbumClick,
                onLoadMore = viewModel::loadMore,
                onRefresh = viewModel::refresh,
            )
            MusicTab.Artists -> ArtistsTab(
                list = state.artists,
                searching = state.search.isNotEmpty(),
                onArtistClick = onArtistClick,
                onLoadMore = viewModel::loadMore,
                onRefresh = viewModel::refresh,
            )
            MusicTab.Songs -> SongsTab(
                list = state.songs,
                searching = state.search.isNotEmpty(),
                sort = state.songSort,
                player = player,
                actions = trackActions,
                onSortChange = viewModel::setSongSort,
                // Playing from the list queues everything loaded so far.
                onPlay = { index -> viewModel.play(state.songs.items, index) },
                onShuffleAll = viewModel::shuffleAll,
                onLoadMore = viewModel::loadMore,
                onRefresh = viewModel::refresh,
            )
            MusicTab.Playlists -> PlaylistsTab(
                list = state.playlists,
                onPlaylistClick = onPlaylistClick,
                onRefresh = viewModel::refresh,
            )
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun MusicScaffold(
    onNotificationsClick: () -> Unit,
    onSearchClick: () -> Unit,
    onSettingsClick: () -> Unit,
    content: @Composable () -> Unit,
) {
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.music_title), color = NetflixWhite, fontWeight = FontWeight.Bold) },
                actions = {
                    NotificationBell(onClick = onNotificationsClick)
                    IconButton(onClick = onSearchClick) {
                        Icon(LucideIcons.Search, contentDescription = "Search", tint = NetflixWhite)
                    }
                    IconButton(onClick = onSettingsClick) {
                        Icon(LucideIcons.Settings, contentDescription = "Settings", tint = NetflixWhite)
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(containerColor = NetflixBlack),
            )
        },
        containerColor = NetflixBlack,
    ) { padding ->
        Column(modifier = Modifier.fillMaxSize().padding(padding)) { content() }
    }
}

@Composable
private fun MusicSearchField(query: String, onQueryChange: (String) -> Unit) {
    val keyboard = LocalSoftwareKeyboardController.current
    OutlinedTextField(
        value = query,
        onValueChange = onQueryChange,
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp),
        placeholder = { Text(stringResource(R.string.music_search), color = NetflixLightGray) },
        leadingIcon = { Icon(LucideIcons.Search, contentDescription = null, tint = NetflixLightGray) },
        trailingIcon = {
            if (query.isNotEmpty()) {
                IconButton(onClick = { onQueryChange("") }) {
                    Icon(LucideIcons.Close, contentDescription = stringResource(R.string.music_clear_search), tint = NetflixLightGray)
                }
            }
        },
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        keyboardActions = KeyboardActions(onSearch = { keyboard?.hide() }),
        colors = OutlinedTextFieldDefaults.colors(
            focusedTextColor = NetflixWhite,
            unfocusedTextColor = NetflixWhite,
            focusedBorderColor = NetflixRed,
            unfocusedBorderColor = NetflixGray,
            cursorColor = NetflixRed,
        ),
        singleLine = true,
        shape = RoundedCornerShape(8.dp),
    )
}

@Composable
private fun MusicTabChips(selected: MusicTab, onSelect: (MusicTab) -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .horizontalScroll(rememberScrollState())
            .padding(horizontal = 16.dp, vertical = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        MusicTab.entries.forEach { tab ->
            FilterChip(
                selected = tab == selected,
                onClick = { onSelect(tab) },
                label = {
                    Text(
                        stringResource(
                            when (tab) {
                                MusicTab.Albums -> R.string.music_tab_albums
                                MusicTab.Artists -> R.string.music_tab_artists
                                MusicTab.Songs -> R.string.music_tab_songs
                                MusicTab.Playlists -> R.string.music_tab_playlists
                            },
                        ),
                    )
                },
                colors = FilterChipDefaults.filterChipColors(
                    selectedContainerColor = NetflixRed,
                    selectedLabelColor = NetflixWhite,
                    containerColor = NetflixDark,
                    labelColor = NetflixLightGray,
                ),
            )
        }
    }
}
