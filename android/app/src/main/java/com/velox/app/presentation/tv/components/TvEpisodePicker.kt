package com.velox.app.presentation.tv.components

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Devices
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.Border
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.FilterChip
import androidx.tv.material3.FilterChipDefaults
import androidx.tv.material3.Text
import com.velox.app.R
import com.velox.app.domain.model.Episode
import com.velox.app.domain.model.Season
import com.velox.app.domain.model.WatchProgress
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.SurfaceDark
import com.velox.app.ui.theme.TextPrimary
import com.velox.app.ui.theme.TextSecondary

/** Season chips above a row of episode cards, for the TV series page. */
@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvEpisodePicker(
    seasons: List<Season>,
    selectedSeasonId: Int?,
    episodes: List<Episode>,
    episodeProgress: Map<Int, WatchProgress>,
    onSelectSeason: (Season) -> Unit,
    onPlayEpisode: (mediaId: Int) -> Unit,
    modifier: Modifier = Modifier,
    focusEpisodeId: Int? = null,
    onEpisodeFocused: (mediaId: Int) -> Unit = {},
) {
    Column(modifier = modifier) {
        LazyRow(
            contentPadding = PaddingValues(horizontal = 48.dp),
            horizontalArrangement = Arrangement.spacedBy(12.dp)
        ) {
            items(seasons, key = { it.id }) { season ->
                FilterChip(
                    selected = season.id == selectedSeasonId,
                    onClick = { onSelectSeason(season) },
                    colors = FilterChipDefaults.colors(
                        contentColor = TextSecondary,
                        focusedContainerColor = NetflixWhite,
                        focusedContentColor = NetflixBlack,
                        selectedContainerColor = NetflixGray,
                        selectedContentColor = TextPrimary,
                        focusedSelectedContainerColor = NetflixWhite,
                        focusedSelectedContentColor = NetflixBlack
                    )
                ) {
                    Text(
                        text = season.title?.takeIf { it.isNotBlank() }
                            ?: stringResource(R.string.tv_season_number, season.seasonNumber)
                    )
                }
            }
        }

        Spacer(modifier = Modifier.height(12.dp))

        LazyRow(
            contentPadding = PaddingValues(horizontal = 48.dp),
            horizontalArrangement = Arrangement.spacedBy(16.dp)
        ) {
            items(episodes, key = { it.id }) { episode ->
                val focusRequester = remember { FocusRequester() }
                if (episode.mediaId == focusEpisodeId) {
                    LaunchedEffect(Unit) { focusRequester.requestFocus() }
                }
                TvEpisodeCard(
                    episode = episode,
                    progress = episodeProgress[episode.mediaId],
                    onClick = { onPlayEpisode(episode.mediaId) },
                    modifier = Modifier
                        .focusRequester(focusRequester)
                        .onFocusChanged { if (it.isFocused) onEpisodeFocused(episode.mediaId) }
                )
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun TvEpisodeCard(
    episode: Episode,
    progress: WatchProgress?,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(modifier = Modifier.width(200.dp)) {
        Card(
            onClick = onClick,
            modifier = modifier,
            scale = CardDefaults.scale(focusedScale = 1.05f),
            border = CardDefaults.border(
                focusedBorder = Border(
                    border = BorderStroke(3.dp, NetflixWhite),
                    shape = RoundedCornerShape(8.dp)
                )
            )
        ) {
            Box(
                modifier = Modifier
                    .fillMaxWidth()
                    .aspectRatio(16f / 9f)
                    .background(SurfaceDark)
            ) {
                TvArtwork(
                    image = episode.still,
                    url = episode.stillPath,
                    contentDescription = episode.title,
                    modifier = Modifier.fillMaxSize()
                )
                val watched = watchedFraction(progress, episode.duration)
                if (watched > 0f) {
                    Box(
                        modifier = Modifier
                            .align(Alignment.BottomStart)
                            .fillMaxWidth(watched)
                            .height(4.dp)
                            .background(NetflixRed)
                    )
                }
            }
        }
        Text(
            text = "${episode.episodeNumber}. ${episode.title}",
            color = TextPrimary,
            fontSize = 14.sp,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.padding(top = 6.dp)
        )
    }
}

private fun watchedFraction(progress: WatchProgress?, episodeDuration: Float?): Float {
    if (progress == null) return 0f
    if (progress.completed) return 1f
    val total = progress.duration ?: episodeDuration ?: return 0f
    return if (total > 0f) (progress.position / total).coerceIn(0f, 1f) else 0f
}

@Preview(device = Devices.TV_1080p, showBackground = true, backgroundColor = 0xFF141414)
@Composable
private fun TvEpisodePickerPreview() {
    val season = Season(id = 1, seriesId = 1, seasonNumber = 1, title = null, overview = null, posterPath = null, episodeCount = 2)
    val episode = Episode(
        id = 1, mediaId = 10, seriesId = 1, seasonId = 1, seasonNumber = 1, episodeNumber = 1,
        title = "Pilot", overview = null, stillPath = null, airDate = null, duration = 3480f
    )
    TvEpisodePicker(
        seasons = listOf(season, season.copy(id = 2, seasonNumber = 2)),
        selectedSeasonId = 1,
        episodes = listOf(episode, episode.copy(id = 2, mediaId = 11, episodeNumber = 2, title = "Cat's in the Bag...")),
        episodeProgress = mapOf(
            10 to WatchProgress(mediaId = 10, position = 1740f, completed = false, isFavorite = false, duration = 3480f)
        ),
        onSelectSeason = {},
        onPlayEpisode = {}
    )
}
