package com.velox.app.presentation.tv

import androidx.compose.foundation.layout.Row
import androidx.compose.runtime.Composable
import androidx.navigation.NavType
import androidx.navigation.NamedNavArgument
import androidx.navigation.NavHostController
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import androidx.tv.material3.ExperimentalTvMaterial3Api
import com.velox.app.presentation.tv.components.TvNavigationDrawer
import com.velox.app.presentation.tv.components.TvSection
import com.velox.app.presentation.tv.screens.TvHomeScreen
import com.velox.app.presentation.tv.screens.TvLoginScreen
import com.velox.app.presentation.tv.screens.TvMediaDetailScreen
import com.velox.app.presentation.tv.screens.TvMoviesScreen
import com.velox.app.presentation.tv.screens.TvSearchScreen
import com.velox.app.presentation.tv.screens.TvSeriesScreen
import com.velox.app.presentation.tv.screens.TvSettingsScreen

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvAppNavigation(startDestination: String = "login") {
    val navController = rememberNavController()

    NavHost(navController = navController, startDestination = startDestination) {
        composable("login") {
            TvLoginScreen(
                onLoginSuccess = {
                    navController.navigate("home") {
                        popUpTo("login") { inclusive = true }
                    }
                }
            )
        }



        composable(TvSection.HOME.route) {
            DrawerScreen(TvSection.HOME, navController) {
                TvHomeScreen(
                    onNavigateToMedia = { mediaId ->
                        navController.navigate("details/$mediaId")
                    },
                    onNavigateToSeries = { seriesId ->
                        navController.navigate("series/$seriesId")
                    },
                    onNavigateToChannel = { channelId ->
                        navController.navigate("livetv_player/$channelId")
                    },
                )
            }
        }

        composable(TvSection.MOVIES.route) {
            DrawerScreen(TvSection.MOVIES, navController) {
                TvMoviesScreen(onNavigateToMedia = { mediaId -> navController.navigate("details/$mediaId") })
            }
        }

        composable(TvSection.SERIES.route) {
            DrawerScreen(TvSection.SERIES, navController) {
                TvSeriesScreen(onNavigateToSeries = { seriesId -> navController.navigate("series/$seriesId") })
            }
        }

        composable(TvSection.SEARCH.route) {
            DrawerScreen(TvSection.SEARCH, navController) {
                TvSearchScreen(
                    onNavigateToMedia = { mediaId ->
                        navController.navigate("details/$mediaId")
                    },
                    onNavigateToSeries = { seriesId ->
                        navController.navigate("series/$seriesId")
                    }
                )
            }
        }

        composable(TvSection.LIVE_TV.route) {
            DrawerScreen(TvSection.LIVE_TV, navController) {
                com.velox.app.presentation.tv.screens.TvLiveTvScreen(
                    onChannelClick = { channelId ->
                        navController.navigate("livetv_player/$channelId")
                    }
                )
            }
        }

        composable(TvSection.SETTINGS.route) {
            DrawerScreen(TvSection.SETTINGS, navController) {
                TvSettingsScreen(
                    onSignedOut = {
                        navController.navigate("login") {
                            popUpTo(navController.graph.id) { inclusive = true }
                        }
                    }
                )
            }
        }

        composable(
            route = "details/{mediaId}",
            arguments = listOf(navArgument("mediaId") { type = NavType.IntType })
        ) { backStackEntry ->
            val mediaId = backStackEntry.arguments?.getInt("mediaId") ?: return@composable
            TvMediaDetailScreen(
                mediaId = mediaId,
                onNavigateToPlayer = { id ->
                    navController.navigate("player/$id")
                }
            )
        }

        composable(
            route = "series/{seriesId}",
            arguments = listOf(navArgument("seriesId") { type = NavType.IntType })
        ) { backStackEntry ->
            val seriesId = backStackEntry.arguments?.getInt("seriesId") ?: return@composable
            com.velox.app.presentation.tv.screens.TvSeriesDetailScreen(
                seriesId = seriesId,
                onNavigateToPlayer = { id ->
                    navController.navigate("player/$id")
                }
            )
        }

        composable(
            route = "player/{mediaId}",
            arguments = listOf(navArgument("mediaId") { type = NavType.IntType })
        ) { backStackEntry ->
            val mediaId = backStackEntry.arguments?.getInt("mediaId") ?: return@composable
            com.velox.app.presentation.tv.screens.TvPlayerScreen(
                mediaId = mediaId,
                onNavigateBack = {
                    navController.popBackStack()
                }
            )
        }

        composable(
            route = "livetv_player/{channelId}",
            arguments = listOf(navArgument("channelId") { type = NavType.IntType })
        ) { backStackEntry ->
            val channelId = backStackEntry.arguments?.getInt("channelId") ?: return@composable
            // Reuse the mobile one or create a specific TV one. Both should use exoPlayer natively.
            // We use the mobile one to share the ExoPlayer code since TV has similar fullscreen need.
            com.velox.app.presentation.ui.screens.livetv.LiveTvPlayerScreen(
                channelId = channelId,
                onBackClick = { navController.popBackStack() }
            )
        }
    }
}

// Drawer destinations sit one level above Home, as tabs do: Back from any of them goes Home,
// and each keeps its scroll and focus while another is shown.
@Composable
private fun DrawerScreen(section: TvSection, navController: NavHostController, content: @Composable () -> Unit) {
    TvNavigationDrawer(
        selected = section,
        onNavigate = { target ->
            navController.navigate(target.route) {
                popUpTo(TvSection.HOME.route) { saveState = true }
                launchSingleTop = true
                restoreState = true
            }
        },
        content = content,
    )
}
