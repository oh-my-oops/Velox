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
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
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
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Button
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Text
import com.velox.app.presentation.tv.components.TvArtwork
import com.velox.app.presentation.tv.components.TvEpisodePicker
import com.velox.app.presentation.viewmodel.SeriesDetailViewModel
import com.velox.app.ui.theme.NetflixRed
import androidx.compose.ui.res.stringResource
import com.velox.app.R
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.runtime.saveable.rememberSaveable

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvSeriesDetailScreen(
    seriesId: Int,
    onNavigateToPlayer: (Int) -> Unit,
    viewModel: SeriesDetailViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val resources = LocalResources.current
    var isStartingDownload by remember { mutableStateOf(false) }
    var isDeletingDownload by remember { mutableStateOf(false) }

    // Back from the player lands on the episode just played, with its progress reloaded, instead
    // of on the Play button. Saved with the screen; focusEpisode moves the focus once per return.
    var lastPlayedEpisode by rememberSaveable { mutableStateOf<Int?>(null) }
    var focusEpisode by remember { mutableStateOf<Int?>(null) }
    LaunchedEffect(Unit) {
        val episode = lastPlayedEpisode ?: return@LaunchedEffect
        viewModel.refreshProgress().join()
        focusEpisode = episode
    }

    Box(modifier = Modifier.fillMaxSize()) {
        uiState.series?.let { series ->
            // Background Backdrop
            TvArtwork(
                image = series.backdrop ?: series.poster,
                url = series.backdropPath ?: series.posterPath,
                contentDescription = null,
                modifier = Modifier.fillMaxSize().alpha(0.3f)
            )

            // Sized so the info, the seasons and the episodes fit on one TV screen;
            // the scroll only matters with a large font scale.
            Column(
                modifier = Modifier
                    .fillMaxSize()
                    .verticalScroll(rememberScrollState())
            ) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(start = 48.dp, top = 32.dp, end = 48.dp),
                    verticalAlignment = Alignment.CenterVertically
                ) {
                    // Poster
                    TvArtwork(
                        image = series.poster,
                        url = series.posterPath,
                        contentDescription = stringResource(R.string.tv_poster),
                        modifier = Modifier
                            .width(160.dp)
                            .height(240.dp)
                    )

                    Spacer(modifier = Modifier.width(32.dp))

                    // Info & Actions
                    Column(
                        modifier = Modifier.weight(1f)
                    ) {
                        Text(
                            text = series.title,
                            fontSize = 36.sp,
                            fontWeight = FontWeight.Bold,
                            color = Color.White,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis
                        )

                        Spacer(modifier = Modifier.height(8.dp))

                        Text(
                            text = pluralStringResource(R.plurals.tv_season_count, series.seasons.size, series.seasons.size),
                            fontSize = 18.sp,
                            color = Color.LightGray
                        )

                        Spacer(modifier = Modifier.height(12.dp))

                        Text(
                            text = series.overview ?: stringResource(R.string.tv_no_overview),
                            fontSize = 16.sp,
                            color = Color.White,
                            lineHeight = 24.sp,
                            maxLines = 3,
                            overflow = TextOverflow.Ellipsis
                        )

                        val firstEpisode = uiState.episodes.firstOrNull()
                        val firstEpisodeId = firstEpisode?.mediaId

                        Spacer(modifier = Modifier.height(8.dp))

                        val sourceName = when {
                            firstEpisode?.filePath?.startsWith("fshare://", ignoreCase = true) == true -> "Fshare"
                            firstEpisode != null -> stringResource(R.string.tv_source_local)
                            else -> stringResource(R.string.tv_source_unknown)
                        }
                        // Always laid out (empty while a season loads), so the rows below don't jump.
                        Text(
                            text = if (firstEpisode != null) stringResource(R.string.tv_source, sourceName) else "",
                            fontSize = 16.sp,
                            color = Color.Gray
                        )

                        Spacer(modifier = Modifier.height(16.dp))

                        val hasCloudMedia = uiState.episodes.any { ep ->
                            ep.filePath?.contains("://") == true && !ep.filePath.startsWith("http")
                        }
                        val hasDownloadedFiles = uiState.episodes.any { ep ->
                            ep.filePath?.contains("library/downloads") == true && !ep.filePath.contains("://")
                        }
                        Box(modifier = Modifier.height(56.dp), contentAlignment = Alignment.CenterStart) {
                            if (firstEpisodeId != null) {
                                Row(verticalAlignment = Alignment.CenterVertically) {
                                    Button(
                                        onClick = { onNavigateToPlayer(firstEpisodeId) },
                                        colors = tvButtonColors(primary = true),
                                        modifier = Modifier
                                            .height(56.dp)
                                            .padding(end = 16.dp)
                                    ) {
                                        Text(
                                            text = stringResource(R.string.tv_play_first_episode),
                                            fontSize = 20.sp,
                                            fontWeight = FontWeight.Bold
                                        )
                                    }

                                    if (hasCloudMedia && uiState.isAdmin) {
                                        Button(
                                            onClick = {
                                                if (isStartingDownload) return@Button
                                                isStartingDownload = true
                                                viewModel.downloadSeries { success ->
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

                                    if (hasDownloadedFiles && uiState.isAdmin) {
                                        Button(
                                            onClick = {
                                                if (isDeletingDownload) return@Button
                                                isDeletingDownload = true
                                                viewModel.deleteSeriesDownload { success ->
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
                            } else if (uiState.areEpisodesLoading) {
                                Text(
                                    text = stringResource(R.string.tv_loading_episodes),
                                    color = Color.Gray,
                                    fontSize = 16.sp,
                                )
                            } else {
                                Text(
                                    text = stringResource(R.string.tv_no_episodes),
                                    color = Color.Gray,
                                    fontSize = 16.sp,
                                )
                            }
                        }
                    }
                }

                Spacer(modifier = Modifier.height(20.dp))

                TvEpisodePicker(
                    seasons = series.seasons,
                    selectedSeasonId = uiState.selectedSeason?.id,
                    episodes = uiState.episodes,
                    episodeProgress = uiState.episodeProgress,
                    onSelectSeason = viewModel::selectSeason,
                    onPlayEpisode = { id ->
                        lastPlayedEpisode = id
                        onNavigateToPlayer(id)
                    },
                    modifier = Modifier.padding(bottom = 24.dp),
                    focusEpisodeId = focusEpisode,
                    onEpisodeFocused = { focusEpisode = null }
                )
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
