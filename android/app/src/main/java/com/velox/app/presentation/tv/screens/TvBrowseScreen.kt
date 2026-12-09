package com.velox.app.presentation.tv.screens

import androidx.annotation.StringRes
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.itemsIndexed
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.FilterChip
import androidx.tv.material3.FilterChipDefaults
import androidx.tv.material3.Text
import com.velox.app.R
import com.velox.app.domain.model.ImageResource
import com.velox.app.presentation.tv.components.TvMediaCard
import com.velox.app.presentation.viewmodel.MoviesViewModel
import com.velox.app.presentation.viewmodel.SeriesViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.TextPrimary
import com.velox.app.ui.theme.TextSecondary

/** Every movie, as a poster grid with the phone's sort orders. */
@Composable
fun TvMoviesScreen(
    onNavigateToMedia: (mediaId: Int) -> Unit,
    viewModel: MoviesViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    TvPosterGrid(
        title = R.string.nav_movies,
        emptyText = R.string.movies_none_found,
        items = uiState.movies.map { TvPoster(it.id, it.title, it.posterPath, it.poster) },
        isLoading = uiState.isLoading,
        sortBy = uiState.sortBy,
        onSortBy = viewModel::setSortBy,
        onNearEnd = viewModel::loadMore,
        onClick = onNavigateToMedia,
    )
}

/** Every series, as a poster grid with the phone's sort orders. */
@Composable
fun TvSeriesScreen(
    onNavigateToSeries: (seriesId: Int) -> Unit,
    viewModel: SeriesViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    TvPosterGrid(
        title = R.string.nav_series,
        emptyText = R.string.series_none_found,
        items = uiState.series.map { TvPoster(it.id, it.title, it.posterPath, it.poster) },
        isLoading = uiState.isLoading,
        sortBy = uiState.sortBy,
        onSortBy = viewModel::setSortBy,
        onNearEnd = viewModel::loadMore,
        onClick = onNavigateToSeries,
    )
}

private data class TvPoster(val id: Int, val title: String, val posterPath: String?, val image: ImageResource?)

private val sortOrders = listOf(
    "newest" to R.string.sort_newest,
    "oldest" to R.string.sort_oldest,
    "rating" to R.string.sort_rating,
    "az" to R.string.sort_az,
)

private const val COLUMNS = 5

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun TvPosterGrid(
    @StringRes title: Int,
    @StringRes emptyText: Int,
    items: List<TvPoster>,
    isLoading: Boolean,
    sortBy: String,
    onSortBy: (String) -> Unit,
    onNearEnd: () -> Unit,
    onClick: (Int) -> Unit,
) {
    // Back from a title lands on its poster, not on the drawer (the first thing in the focus
    // order), as on Home.
    var lastFocused by rememberSaveable { mutableStateOf<Int?>(null) }
    var focusPoster by remember { mutableStateOf<Int?>(null) }
    LaunchedEffect(Unit) { focusPoster = lastFocused }

    Column(modifier = Modifier.fillMaxSize().padding(start = 32.dp, top = 32.dp, end = 32.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(
                text = stringResource(title),
                fontSize = 32.sp,
                fontWeight = FontWeight.Bold,
                color = TextPrimary,
                modifier = Modifier.padding(end = 20.dp),
            )
            sortOrders.forEach { (value, label) ->
                FilterChip(
                    selected = sortBy == value,
                    onClick = { if (sortBy != value) onSortBy(value) },
                    colors = FilterChipDefaults.colors(
                        contentColor = TextSecondary,
                        focusedContainerColor = NetflixWhite,
                        focusedContentColor = NetflixBlack,
                        selectedContainerColor = NetflixGray,
                        selectedContentColor = TextPrimary,
                        focusedSelectedContainerColor = NetflixWhite,
                        focusedSelectedContentColor = NetflixBlack,
                    ),
                ) { Text(stringResource(label)) }
            }
        }

        when {
            items.isEmpty() && isLoading -> Message(R.string.tv_loading)
            items.isEmpty() -> Message(emptyText)
            else -> LazyVerticalGrid(
                columns = GridCells.Fixed(COLUMNS),
                contentPadding = PaddingValues(top = 16.dp, bottom = 32.dp),
                modifier = Modifier.fillMaxSize(),
            ) {
                itemsIndexed(items, key = { _, item -> item.id }) { index, item ->
                    // Load the next page while the last rows are still a few presses away.
                    if (index >= items.size - COLUMNS * 2) {
                        LaunchedEffect(items.size) { onNearEnd() }
                    }
                    val focusRequester = remember { FocusRequester() }
                    if (item.id == focusPoster) {
                        LaunchedEffect(Unit) { focusRequester.requestFocus() }
                    }
                    TvMediaCard(
                        title = item.title,
                        posterPath = item.posterPath,
                        image = item.image,
                        onClick = { onClick(item.id) },
                        modifier = Modifier
                            .focusRequester(focusRequester)
                            .onFocusChanged {
                                if (it.isFocused) {
                                    lastFocused = item.id
                                    focusPoster = null
                                }
                            },
                    )
                }
            }
        }
    }
}

@Composable
private fun Message(@StringRes text: Int) {
    Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
        Text(text = stringResource(text), color = TextSecondary, fontSize = 18.sp)
    }
}
