package com.velox.app.presentation.ui.screens.music

import android.text.format.Formatter
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.DownloadedAlbum
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.ConfirmDialog
import com.velox.app.presentation.ui.screens.music.components.MusicCover
import com.velox.app.presentation.ui.screens.music.components.MusicMessage
import com.velox.app.presentation.ui.screens.music.components.MusicMessages
import com.velox.app.presentation.ui.screens.music.components.MusicMoreButton
import com.velox.app.presentation.ui.screens.music.components.MusicPlayButtons
import com.velox.app.presentation.ui.screens.music.components.SongColumns
import com.velox.app.presentation.ui.screens.music.components.SongTableRow
import com.velox.app.presentation.ui.screens.music.components.TrackMenuActions
import com.velox.app.presentation.ui.screens.music.components.markFor
import com.velox.app.presentation.ui.screens.music.components.menuItem
import com.velox.app.presentation.ui.screens.music.components.rowGutter
import com.velox.app.presentation.viewmodel.music.MusicDownloadsViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.VeloxTheme

// The songs saved on this device, by album. When the app starts without a
// connection to the server it opens here (offline), with a way to try again.
@Composable
fun MusicDownloadsScreen(
    offline: Boolean,
    onBack: () -> Unit,
    onReconnect: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: (List<Long>) -> Unit,
    viewModel: MusicDownloadsViewModel = hiltViewModel(),
) {
    val albums by viewModel.albums.collectAsStateWithLifecycle()
    val downloaded by viewModel.downloaded.collectAsStateWithLifecycle()
    val player by viewModel.player.collectAsStateWithLifecycle()
    MusicMessages(viewModel.messages)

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
    // Every song ready to play, in the order shown.
    val queue = remember(albums) { albums.flatMap { album -> album.downloads.map { it.track } } }

    DownloadsScaffold(offline = offline, onBack = onBack) {
        LazyColumn(modifier = Modifier.fillMaxSize(), contentPadding = PaddingValues(bottom = 16.dp)) {
            if (offline) item(key = "offline") { OfflineBanner(onReconnect) }
            item(key = "status") {
                DownloadStatusLines(
                    downloads = downloaded.values,
                    onStop = viewModel::stopUnfinished,
                    onRetry = viewModel::retryFailed,
                )
            }
            if (queue.isEmpty()) {
                item(key = "empty") { MusicMessage(LucideIcons.Download, stringResource(R.string.music_downloads_empty)) }
            } else {
                item(key = "summary") {
                    DownloadsSummary(
                        albums = albums,
                        onPlay = { viewModel.play(queue) },
                        onShuffle = { viewModel.shuffle(queue) },
                    )
                }
            }
            albums.forEach { album ->
                item(key = "album-${album.albumId}") {
                    AlbumHeading(
                        album = album,
                        onOpen = { onAlbumClick(album.albumId) },
                        onRemove = { viewModel.removeDownloads(album.downloads.map { it.track.id }) },
                    )
                }
                items(album.downloads, key = { it.track.id }) { download ->
                    SongTableRow(
                        track = download.track,
                        number = download.track.trackNumber,
                        mark = player.markFor(download.track.id),
                        actions = actions,
                        onClick = { viewModel.play(queue, queue.indexOfFirst { it.id == download.track.id }) },
                        modifier = Modifier.padding(horizontal = rowGutter()),
                        columns = SongColumns.Album,
                        download = download,
                    )
                }
            }
        }
    }
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun DownloadsScaffold(offline: Boolean, onBack: () -> Unit, content: @Composable () -> Unit) {
    Scaffold(
        topBar = {
            TopAppBar(
                title = { Text(stringResource(R.string.music_downloads_title), color = NetflixWhite, fontWeight = FontWeight.Bold) },
                navigationIcon = {
                    // Offline, there is nothing to go back to.
                    if (!offline) {
                        IconButton(onClick = onBack) {
                            Icon(LucideIcons.ArrowBack, contentDescription = stringResource(R.string.music_back), tint = NetflixWhite)
                        }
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
private fun OfflineBanner(onReconnect: () -> Unit) {
    StatusLine(icon = LucideIcons.WifiOff, text = stringResource(R.string.music_downloads_offline)) {
        TextButton(onClick = onReconnect) {
            Text(stringResource(R.string.music_retry), color = NetflixWhite, fontWeight = FontWeight.SemiBold)
        }
    }
}

// Songs still downloading (which can be stopped) and failed ones (which can
// be tried again).
@Composable
private fun DownloadStatusLines(downloads: Collection<MusicDownload>, onStop: () -> Unit, onRetry: () -> Unit) {
    val unfinished = downloads.count { it.state == MusicDownloadState.Queued || it.state == MusicDownloadState.Downloading }
    val failed = downloads.count { it.state == MusicDownloadState.Failed }
    var confirmStop by rememberSaveable { mutableStateOf(false) }
    if (unfinished > 0) {
        StatusLine(icon = null, text = pluralStringResource(R.plurals.music_downloads_progress, unfinished, unfinished)) {
            TextButton(onClick = { confirmStop = true }) {
                Text(stringResource(R.string.music_downloads_stop), color = NetflixWhite, fontWeight = FontWeight.SemiBold)
            }
        }
    }
    if (failed > 0) {
        StatusLine(icon = LucideIcons.Error, text = pluralStringResource(R.plurals.music_downloads_failed, failed, failed)) {
            TextButton(onClick = onRetry) {
                Text(stringResource(R.string.music_retry), color = NetflixWhite, fontWeight = FontWeight.SemiBold)
            }
        }
    }
    if (confirmStop) {
        ConfirmDialog(
            text = stringResource(R.string.music_download_stop_confirm),
            confirmLabel = stringResource(R.string.music_downloads_stop),
            onConfirm = onStop,
            onDismiss = { confirmStop = false },
        )
    }
}

// A line of status in a box: an icon (a spinner without one), the text and an
// action.
@Composable
private fun StatusLine(icon: ImageVector?, text: String, action: @Composable () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .padding(horizontal = 16.dp, vertical = 4.dp)
            .clip(RoundedCornerShape(8.dp))
            .background(NetflixDark)
            .padding(start = 16.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        if (icon == null) {
            CircularProgressIndicator(color = NetflixLightGray, strokeWidth = 2.dp, modifier = Modifier.size(18.dp))
        } else {
            Icon(icon, contentDescription = null, tint = NetflixLightGray, modifier = Modifier.size(18.dp))
        }
        Text(text, color = NetflixWhite, fontSize = 14.sp, modifier = Modifier.weight(1f).padding(vertical = 12.dp))
        action()
    }
}

// "12 songs · 450 MB", and buttons to play them all.
@Composable
private fun DownloadsSummary(albums: List<DownloadedAlbum>, onPlay: () -> Unit, onShuffle: () -> Unit) {
    val context = LocalContext.current
    val songs = albums.sumOf { it.downloads.size }
    val size = Formatter.formatShortFileSize(context, albums.sumOf { album -> album.downloads.sumOf { it.bytes } })
    Column(
        modifier = Modifier.fillMaxWidth().padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            text = stringResource(
                R.string.music_downloads_summary,
                pluralStringResource(R.plurals.music_count_songs, songs, songs),
                size,
            ),
            color = NetflixLightGray,
            fontSize = 14.sp,
        )
        Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            MusicPlayButtons(onPlay = onPlay, onShuffle = onShuffle)
        }
    }
}

@Composable
private fun AlbumHeading(album: DownloadedAlbum, onOpen: () -> Unit, onRemove: () -> Unit) {
    var confirmRemove by rememberSaveable { mutableStateOf(false) }
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = 16.dp, end = 4.dp, top = 16.dp, bottom = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        MusicCover(album.cover, Modifier.size(48.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = album.title,
                color = NetflixWhite,
                fontSize = 16.sp,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(text = album.artist, color = NetflixLightGray, fontSize = 13.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        MusicMoreButton(
            items = listOf(
                menuItem(stringResource(R.string.music_action_go_to_album), LucideIcons.Album, onClick = onOpen),
                menuItem(stringResource(R.string.music_action_remove_download), LucideIcons.Delete, danger = true) {
                    confirmRemove = true
                },
            ),
        )
    }
    if (confirmRemove) {
        ConfirmDialog(
            text = stringResource(R.string.music_download_remove_confirm, album.title),
            confirmLabel = stringResource(R.string.music_action_remove_download),
            onConfirm = onRemove,
            onDismiss = { confirmRemove = false },
        )
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF000000)
@Composable
private fun DownloadStatusPreview() {
    VeloxTheme {
        Column {
            OfflineBanner(onReconnect = {})
            StatusLine(icon = null, text = "Downloading 3 songs") { Text("Stop", color = NetflixRed) }
            StatusLine(icon = LucideIcons.Error, text = "1 song couldn't download") { Text("Retry", color = NetflixRed) }
        }
    }
}
