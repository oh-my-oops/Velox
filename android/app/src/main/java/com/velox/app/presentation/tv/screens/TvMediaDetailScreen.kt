package com.velox.app.presentation.tv.screens

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Button
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Text
import com.velox.app.presentation.tv.components.TvArtwork
import com.velox.app.presentation.viewmodel.MediaDetailUiState
import com.velox.app.presentation.viewmodel.MediaDetailViewModel
import com.velox.app.ui.theme.NetflixRed
import androidx.compose.ui.res.stringResource
import com.velox.app.R

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvMediaDetailScreen(
    mediaId: Int,
    onNavigateToPlayer: (Int) -> Unit,
    viewModel: MediaDetailViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val resources = LocalResources.current
    val isCloudMedia = uiState.primaryFile?.filePath?.contains("://") == true &&
            uiState.primaryFile?.filePath?.startsWith("http") != true

    val isDownloaded = uiState.primaryFile?.filePath?.contains("library/downloads") == true &&
            uiState.primaryFile?.filePath?.contains("://") != true

    var isStartingDownload by remember { mutableStateOf(false) }
    var isDeletingDownload by remember { mutableStateOf(false) }

    Box(modifier = Modifier.fillMaxSize()) {
        uiState.media?.let { media ->
            // Background Backdrop
            TvArtwork(
                image = media.backdrop ?: media.poster,
                url = media.backdropPath,
                contentDescription = null,
                modifier = Modifier.fillMaxSize().alpha(0.3f)
            )

            Row(
                modifier = Modifier
                    .fillMaxSize()
                    .padding(48.dp),
                verticalAlignment = Alignment.CenterVertically
            ) {
                // Poster
                TvArtwork(
                    image = media.poster,
                    url = media.posterPath,
                    contentDescription = stringResource(R.string.tv_poster),
                    modifier = Modifier
                        .width(300.dp)
                        .height(450.dp)
                )

                Spacer(modifier = Modifier.width(48.dp))

                // Info & Actions
                Column(
                    modifier = Modifier.weight(1f)
                ) {
                    Text(
                        text = media.title,
                        fontSize = 48.sp,
                        fontWeight = FontWeight.Bold,
                        color = Color.White
                    )

                    Spacer(modifier = Modifier.height(16.dp))

                    // The runtime comes from the file's probe, as on the web: the media record has none.
                    val runtime = uiState.primaryFile?.duration?.takeIf { it > 0f }?.let(::formatRuntime)
                    Text(
                        text = listOfNotNull(
                            media.releaseDate?.take(4),
                            runtime,
                            "⭐ ${String.format("%.1f", media.rating ?: 0f)}",
                        ).joinToString(" | "),
                        fontSize = 18.sp,
                        color = Color.LightGray
                    )

                    Spacer(modifier = Modifier.height(24.dp))

                    Text(
                        text = media.overview ?: stringResource(R.string.tv_no_overview),
                        fontSize = 16.sp,
                        color = Color.White,
                        lineHeight = 24.sp
                    )

                    Spacer(modifier = Modifier.height(16.dp))

                    val sourceName = when {
                        uiState.primaryFile?.filePath?.startsWith("fshare://", ignoreCase = true) == true -> "Fshare"
                        else -> stringResource(R.string.tv_source_local)
                    }
                    Text(
                        text = stringResource(R.string.tv_source, sourceName),
                        fontSize = 16.sp,
                        color = Color.Gray
                    )

                    Spacer(modifier = Modifier.height(48.dp))

                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Button(
                            onClick = { onNavigateToPlayer(media.id) },
                            colors = tvButtonColors(primary = true),
                            modifier = Modifier
                                .height(56.dp)
                                .padding(end = 16.dp)
                        ) {
                            Text(
                                text = stringResource(R.string.tv_play),
                                fontSize = 20.sp,
                                fontWeight = FontWeight.Bold
                            )
                        }

                        if (isCloudMedia && uiState.isAdmin) {
                            Button(
                                onClick = {
                                    if (isStartingDownload) return@Button
                                    isStartingDownload = true
                                    viewModel.downloadMedia { success ->
                                        isStartingDownload = false
                                        android.widget.Toast.makeText(
                                            context,
                                            resources.getString(if (success) R.string.tv_download_started else R.string.tv_download_failed),
                                            android.widget.Toast.LENGTH_SHORT
                                        ).show()
                                    }
                                },
                                colors = tvButtonColors(primary = false),
                                modifier = Modifier.height(56.dp).padding(end = 16.dp)
                            ) {
                                Text(
                                    text = stringResource(if (isStartingDownload) R.string.tv_download_starting else R.string.tv_download_to_nas),
                                    fontSize = 20.sp,
                                    fontWeight = FontWeight.Bold
                                )
                            }
                        }

                        if (isDownloaded && uiState.isAdmin) {
                            Button(
                                onClick = {
                                    if (isDeletingDownload) return@Button
                                    isDeletingDownload = true
                                    viewModel.deleteDownload { success ->
                                        isDeletingDownload = false
                                        android.widget.Toast.makeText(
                                            context,
                                            resources.getString(if (success) R.string.tv_delete_done else R.string.tv_delete_failed),
                                            android.widget.Toast.LENGTH_SHORT
                                        ).show()
                                    }
                                },
                                colors = tvButtonColors(primary = false, contentColor = NetflixRed),
                                modifier = Modifier.height(56.dp)
                            ) {
                                Text(
                                    text = stringResource(if (isDeletingDownload) R.string.tv_deleting else R.string.tv_delete_download),
                                    fontSize = 20.sp,
                                    fontWeight = FontWeight.Bold
                                )
                            }
                        }
                    }
                }
            }
        }

        if (uiState.isLoading) {
            Text(
                text = stringResource(R.string.tv_loading),
                color = Color.White,
                modifier = Modifier.align(Alignment.Center)
            )
        }
    }
}

/** "1h 30m" or "45m", like the web's detail page. */
private fun formatRuntime(seconds: Float): String {
    val total = seconds.toLong()
    val hours = total / 3600
    val minutes = total % 3600 / 60
    return if (hours > 0) "${hours}h ${minutes}m" else "${minutes}m"
}
