package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import com.velox.app.R
import com.velox.app.domain.model.music.DownloadStatus
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.VeloxTheme

// Where a song's download stands, next to its duration.
@Composable
fun DownloadMark(download: MusicDownload) {
    when (download.state) {
        MusicDownloadState.Done -> Icon(
            LucideIcons.DownloadDone,
            contentDescription = stringResource(R.string.music_download_done),
            tint = NetflixLightGray,
            modifier = Modifier.size(16.dp),
        )
        MusicDownloadState.Failed -> Icon(
            LucideIcons.Error,
            contentDescription = stringResource(R.string.music_download_failed),
            tint = NetflixRed,
            modifier = Modifier.size(16.dp),
        )
        MusicDownloadState.Queued, MusicDownloadState.Downloading -> CircularProgressIndicator(
            progress = { download.percent.coerceAtLeast(0f) / 100 },
            modifier = Modifier.size(14.dp),
            color = NetflixLightGray,
            trackColor = NetflixGray,
            strokeWidth = 2.dp,
        )
    }
}

// The download button of an album or playlist: saves its songs on the device,
// shows how far that got, and (once confirmed) removes them.
@Composable
fun DownloadButton(status: DownloadStatus, name: String, onDownload: () -> Unit, onRemove: () -> Unit) {
    var confirm by rememberSaveable { mutableStateOf(false) }
    IconButton(onClick = { if (status is DownloadStatus.None) onDownload() else confirm = true }) {
        when (status) {
            DownloadStatus.None ->
                Icon(LucideIcons.Download, contentDescription = stringResource(R.string.music_action_download), tint = NetflixLightGray)
            is DownloadStatus.Downloading -> {
                val left = status.total - status.done
                val label = pluralStringResource(R.plurals.music_downloads_progress, left, left)
                CircularProgressIndicator(
                    progress = { status.done / status.total.toFloat() },
                    modifier = Modifier.size(22.dp).semantics { contentDescription = label },
                    color = NetflixRed,
                    trackColor = NetflixGray,
                    strokeWidth = 2.5.dp,
                )
            }
            DownloadStatus.Done ->
                Icon(LucideIcons.DownloadDone, contentDescription = stringResource(R.string.music_download_done), tint = NetflixRed)
        }
    }
    if (confirm) {
        ConfirmDialog(
            text = stringResource(R.string.music_download_remove_confirm, name),
            confirmLabel = stringResource(R.string.music_action_remove_download),
            onConfirm = onRemove,
            onDismiss = { confirm = false },
        )
    }
}

// Asks before something that deletes.
@Composable
fun ConfirmDialog(text: String, confirmLabel: String, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        text = { Text(text, color = NetflixWhite) },
        confirmButton = {
            TextButton(
                onClick = {
                    onDismiss()
                    onConfirm()
                },
            ) {
                Text(confirmLabel, color = NetflixRed)
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) { Text(stringResource(R.string.music_action_cancel), color = NetflixWhite) }
        },
        containerColor = NetflixDark,
    )
}

@Preview(showBackground = true, backgroundColor = 0xFF000000)
@Composable
private fun DownloadViewsPreview() {
    val track = MusicTrack(
        id = 1,
        title = "Song",
        artistId = null,
        artistName = "",
        albumId = 1,
        albumTitle = "",
        albumArtistName = "",
        trackNumber = 1,
        discNumber = 1,
        durationSeconds = 200.0,
        container = "flac",
        codec = "flac",
        sampleRate = 44_100,
        bitDepth = 16,
        bitrate = 900_000,
        channels = 2,
        cover = null,
        replayGain = null,
        playCount = 0,
    )
    VeloxTheme {
        Row {
            DownloadButton(DownloadStatus.None, "Album", {}, {})
            DownloadButton(DownloadStatus.Downloading(done = 3, total = 10), "Album", {}, {})
            DownloadButton(DownloadStatus.Done, "Album", {}, {})
            MusicDownloadState.entries.forEach { state -> DownloadMark(MusicDownload(track, state, percent = 40f, bytes = 0)) }
        }
    }
}
