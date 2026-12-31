package com.velox.app.presentation.tv.screens

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Text
import com.velox.app.domain.model.ContinueWatchingItem
import com.velox.app.presentation.tv.components.TvMediaCard
import com.velox.app.presentation.viewmodel.HomeViewModel
import kotlin.math.ceil
import androidx.compose.ui.res.stringResource
import com.velox.app.R

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvHomeScreen(
    onNavigateToMedia: (mediaId: Int) -> Unit,
    onNavigateToSeries: (seriesId: Int) -> Unit,
    onNavigateToChannel: (channelId: Int) -> Unit = {},
    viewModel: HomeViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()

    // Coming back to Home lands on the card focused last instead of on the drawer, the first
    // thing in the focus order. The card is saved with the screen; focusCard isn't, so the focus
    // moves once per return and is dropped as soon as a card has it.
    var lastFocusedCard by rememberSaveable { mutableStateOf<String?>(null) }
    var focusCard by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(Unit) {
        val card = lastFocusedCard ?: return@LaunchedEffect
        // Reload first, as the web does: Continue Watching gets the progress just saved, and its
        // order may change with it.
        viewModel.refresh().join()
        focusCard = card
    }
    val onCardFocused: (String) -> Unit = {
        lastFocusedCard = it
        focusCard = null
    }

    LazyColumn(
        modifier = Modifier.fillMaxSize(),
        contentPadding = PaddingValues(bottom = 32.dp)
    ) {
        // Keyed, so a row that shows up after the reload doesn't take another row's scroll.
        item(key = "header") {
            Column(modifier = Modifier.padding(start = 32.dp, top = 32.dp, bottom = 16.dp)) {
                Text(
                    text = "VELOX",
                    fontSize = 32.sp,
                    fontWeight = FontWeight.Bold,
                    color = Color.Red
                )
            }
        }

        if (uiState.continueWatching.isNotEmpty()) {
            item(key = "continue") {
                TvCarouselSection(
                    title = stringResource(R.string.home_continue_watching),
                    items = uiState.continueWatching,
                    itemKey = { it.mediaId },
                    focusCard = focusCard,
                    onCardFocused = onCardFocused,
                    onItemClick = { onNavigateToMedia(it.mediaId) }
                )
            }
        }

        if (uiState.recentChannels.isNotEmpty()) {
            item(key = "channels") {
                TvCarouselSection(
                    title = stringResource(R.string.tv_home_recent_channels),
                    items = uiState.recentChannels,
                    itemKey = { it.id },
                    focusCard = focusCard,
                    onCardFocused = onCardFocused,
                    onItemClick = { onNavigateToChannel(it.id) },
                    isLandscape = true
                )
            }
        }

        if (uiState.recentlyAddedMovies.isNotEmpty()) {
            item(key = "movies") {
                TvCarouselSection(
                    title = stringResource(R.string.tv_home_recent_movies),
                    items = uiState.recentlyAddedMovies,
                    itemKey = { it.id },
                    focusCard = focusCard,
                    onCardFocused = onCardFocused,
                    onItemClick = { onNavigateToMedia(it.id) }
                )
            }
        }

        if (uiState.recentlyAddedSeries.isNotEmpty()) {
            item(key = "series") {
                TvCarouselSection(
                    title = stringResource(R.string.tv_home_recent_series),
                    items = uiState.recentlyAddedSeries,
                    itemKey = { it.id },
                    focusCard = focusCard,
                    onCardFocused = onCardFocused,
                    onItemClick = { onNavigateToSeries(it.id) },
                    isLandscape = false
                )
            }
        }
    }
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun <T> TvCarouselSection(
    title: String,
    items: List<T>,
    itemKey: (T) -> Any,
    focusCard: String?,
    onCardFocused: (String) -> Unit,
    onItemClick: (T) -> Unit,
    isLandscape: Boolean = true
) {
    val rowState = rememberLazyListState()
    // The reload can move the card out of the part of the row on screen (the one just watched goes
    // first), and a card that isn't composed can't take the focus: bring it in first.
    LaunchedEffect(focusCard, items) {
        val index = items.indexOfFirst { "$title/${itemKey(it)}" == focusCard }
        if (index >= 0 && rowState.layoutInfo.visibleItemsInfo.none { it.index == index }) {
            rowState.scrollToItem(index)
        }
    }
    Column(modifier = Modifier.padding(bottom = 24.dp)) {
        Text(
            text = title,
            fontSize = 20.sp,
            fontWeight = FontWeight.SemiBold,
            color = Color.White,
            modifier = Modifier.padding(start = 32.dp, bottom = 8.dp)
        )
        LazyRow(
            state = rowState,
            contentPadding = PaddingValues(horizontal = 24.dp),
            horizontalArrangement = Arrangement.spacedBy(8.dp)
        ) {
            items(items) { item ->
                val key = "$title/${itemKey(item)}"
                val focusRequester = remember { FocusRequester() }
                if (key == focusCard) {
                    LaunchedEffect(Unit) { focusRequester.requestFocus() }
                }
                val cardModifier = Modifier
                    .focusRequester(focusRequester)
                    .onFocusChanged { if (it.isFocused) onCardFocused(key) }
                when (item) {
                    is com.velox.app.domain.model.ContinueWatchingItem -> {
                        TvContinueWatchingCard(
                            item = item,
                            onClick = { onItemClick(item as T) },
                            modifier = cardModifier
                        )
                    }
                    is com.velox.app.domain.model.MediaItem -> {
                        TvMediaCard(
                            title = item.title,
                            posterPath = item.backdropPath ?: item.posterPath,
                            image = item.backdrop ?: item.poster,
                            onClick = { onItemClick(item as T) },
                            modifier = cardModifier,
                            isLandscape = isLandscape
                        )
                    }
                    is com.velox.app.domain.model.SeriesItem -> {
                        TvMediaCard(
                            title = item.title,
                            posterPath = item.posterPath,
                            image = item.poster,
                            onClick = { onItemClick(item as T) },
                            modifier = cardModifier,
                            isLandscape = false
                        )
                    }
                    is com.velox.app.domain.model.livetv.LiveChannel -> {
                        TvMediaCard(
                            title = item.name,
                            posterPath = item.logo,
                            onClick = { onItemClick(item as T) },
                            modifier = cardModifier,
                            isLandscape = true
                        )
                    }
                }
            }
        }
    }
}

/** The web's and the phone's Continue Watching card: "S1E2 · Series" for an episode, the time left, a red bar. */
@Composable
private fun TvContinueWatchingCard(
    item: ContinueWatchingItem,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val duration = item.duration?.takeIf { it > 0f }
    val remainingMinutes = duration?.let { ceil((it - item.position) / 60).toInt() } ?: 0
    TvMediaCard(
        title = if (item.mediaType == "episode" && item.seriesTitle != null) {
            "S${item.seasonNumber}E${item.episodeNumber} · ${item.seriesTitle}"
        } else {
            item.title
        },
        posterPath = item.backdropPath ?: item.posterPath,
        image = item.backdrop ?: item.poster,
        onClick = onClick,
        modifier = modifier,
        isLandscape = true,
        subtitle = if (remainingMinutes > 0) stringResource(R.string.tv_remaining_minutes, remainingMinutes) else null,
        progress = duration?.let { item.position / it } ?: 0f
    )
}
