package com.velox.app.presentation.tv.components

import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.LiveTv
import androidx.compose.material.icons.filled.Movie
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material.icons.filled.VideoLibrary
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Icon
import androidx.tv.material3.NavigationDrawer
import androidx.tv.material3.NavigationDrawerItem
import androidx.tv.material3.Text
import com.velox.app.R
import androidx.compose.foundation.layout.Box
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import kotlinx.coroutines.delay

/** The drawer's destinations, in their order; route is the nav route. */
enum class TvSection(val route: String, @StringRes val label: Int, val icon: ImageVector) {
    HOME("home", R.string.tv_nav_home, Icons.Default.Home),
    MOVIES("movies", R.string.nav_movies, Icons.Default.Movie),
    SERIES("series", R.string.nav_series, Icons.Default.VideoLibrary),
    SEARCH("search", R.string.action_search, Icons.Default.Search),
    LIVE_TV("livetv", R.string.tv_nav_live_tv, Icons.Default.LiveTv),
    SETTINGS("settings", R.string.settings_title, Icons.Default.Settings),
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvNavigationDrawer(
    selected: TvSection,
    onNavigate: (TvSection) -> Unit,
    content: @Composable () -> Unit
) {
    // A page opens with nothing focused, and the first thing in the focus order is the drawer's
    // Home: OK there went back Home. Pages that restore their own focus (Home, the grids) do it
    // within the delay; on the others the focus goes to the page's own drawer item.
    val selectedFocus = remember { FocusRequester() }
    var contentHasFocus by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) {
        delay(500)
        if (!contentHasFocus) selectedFocus.requestFocus()
    }

    NavigationDrawer(
        drawerContent = {
            Column(
                modifier = Modifier
                    .background(Color(0xD9000000))
                    .fillMaxHeight()
                    .padding(12.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                TvSection.entries.forEach { section ->
                    val label = stringResource(section.label)
                    NavigationDrawerItem(
                        selected = section == selected,
                        onClick = { if (section != selected) onNavigate(section) },
                        modifier = if (section == selected) Modifier.focusRequester(selectedFocus) else Modifier,
                        leadingContent = { Icon(imageVector = section.icon, contentDescription = label) }
                    ) {
                        Text(text = label)
                    }
                }
            }
        }
    ) {
        Box(modifier = Modifier.onFocusChanged { contentHasFocus = it.hasFocus }) {
            content()
        }
    }
}
