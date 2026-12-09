package com.velox.app.presentation.navigation

import android.content.Context
import androidx.compose.ui.platform.LocalContext
import androidx.compose.animation.AnimatedContentTransitionScope
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.Scaffold
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.saveable.rememberSaveableStateHolder
import androidx.compose.ui.Modifier
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.navigation.NavHostController
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.dialog
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import com.velox.app.data.api.AuthManager
import com.velox.app.presentation.ui.components.MoviesTvSwitch
import com.velox.app.presentation.ui.components.VeloxBottomTabBar
import com.velox.app.presentation.ui.screens.auth.LoginScreen
import com.velox.app.presentation.ui.screens.home.HomeScreen
import com.velox.app.presentation.ui.screens.movies.MoviesScreen
import com.velox.app.presentation.ui.screens.series.SeriesScreen
import com.velox.app.presentation.ui.screens.browse.BrowseScreen
import com.velox.app.presentation.ui.screens.favorites.FavoritesScreen
import com.velox.app.presentation.ui.screens.search.SearchScreen
import com.velox.app.presentation.ui.screens.detail.MediaDetailScreen
import com.velox.app.presentation.ui.screens.detail.SeriesDetailScreen
import com.velox.app.presentation.ui.screens.player.PlayerScreen
import com.velox.app.presentation.ui.screens.settings.SettingsScreen
import com.velox.app.presentation.ui.screens.settings.ProfileScreen
import com.velox.app.presentation.ui.screens.settings.NotificationsScreen
import com.velox.app.presentation.ui.screens.splash.SplashScreen
import com.velox.app.presentation.ui.screens.music.MusicAddToPlaylistDialog
import com.velox.app.presentation.ui.screens.music.MusicAlbumScreen
import com.velox.app.presentation.ui.screens.music.MusicArtistScreen
import com.velox.app.presentation.ui.screens.music.MusicDownloadsScreen
import com.velox.app.presentation.ui.screens.music.MusicPlaylistScreen
import com.velox.app.presentation.ui.screens.music.MusicScreen
import com.velox.app.presentation.ui.screens.music.NowPlayingScreen
import com.velox.app.presentation.ui.screens.music.components.MusicMiniPlayer
import com.velox.app.presentation.viewmodel.music.MusicPlayerViewModel

private val mainTabs = listOf(
    Screen.Home.route,
    Screen.MoviesTv.route,
    Screen.Music.route,
    Screen.LiveTv.route,
    Screen.Browse.route,
    Screen.Favorites.route,
)

// Full-screen routes, where the music mini player stays hidden.
private val noMiniPlayerRoutes = setOf(
    Screen.Splash.route,
    Screen.Login.route,
    Screen.Player.route,
    Screen.LiveTvPlayer.route,
    Screen.MusicPlayer.route,
)

@Suppress("UNUSED_PARAMETER")
@Composable
fun VeloxNavHost(
    navController: NavHostController = rememberNavController(),
    authManager: AuthManager,
    startDestination: String = Screen.Splash.route,
    // Set when the music notification opened the app.
    openMusicPlayer: Boolean = false,
    onMusicPlayerOpened: () -> Unit = {},
) {
    val navBackStackEntry by navController.currentBackStackEntryAsState()
    val route = navBackStackEntry?.destination?.route
    // A dialog shows over the screen below it, which keeps its bars.
    val currentRoute = if (route == Screen.MusicAddToPlaylist.route) navController.previousBackStackEntry?.destination?.route else route

    val music: MusicPlayerViewModel = hiltViewModel()
    val musicState by music.state.collectAsStateWithLifecycle()
    val hasMusicLibrary by music.hasMusicLibrary.collectAsStateWithLifecycle()
    LifecycleEventEffect(Lifecycle.Event.ON_START) { music.onAppStart() }

    // Which of Movies and Series the Movies & TV tab shows. Kept across app restarts.
    val context = LocalContext.current
    val uiPrefs = remember { context.getSharedPreferences(UI_PREFS, Context.MODE_PRIVATE) }
    var moviesTvSection by rememberSaveable {
        mutableStateOf(
            MoviesTvSection.entries.find { it.name == uiPrefs.getString(KEY_MOVIES_TV_SECTION, null) }
                ?: MoviesTvSection.Movies,
        )
    }
    LaunchedEffect(moviesTvSection) {
        uiPrefs.edit().putString(KEY_MOVIES_TV_SECTION, moviesTvSection.name).apply()
    }

    LaunchedEffect(openMusicPlayer, currentRoute) {
        if (!openMusicPlayer || currentRoute == null || currentRoute == Screen.Splash.route) return@LaunchedEffect
        onMusicPlayerOpened()
        if (currentRoute != Screen.Login.route && currentRoute != Screen.MusicPlayer.route) {
            navController.navigate(Screen.MusicPlayer.route)
        }
    }

    Scaffold(
        contentWindowInsets = WindowInsets(0),
        bottomBar = {
            val showTabs = currentRoute in mainTabs
            Column {
                if (musicState.current != null && currentRoute != null && currentRoute !in noMiniPlayerRoutes) {
                    val progress = music.progress.collectAsStateWithLifecycle()
                    MusicMiniPlayer(
                        state = musicState,
                        // Read while drawing, so the bar alone redraws.
                        progress = { progress.value.let { if (it.durationMs > 0) it.positionMs.toFloat() / it.durationMs else 0f } },
                        onOpen = { navController.navigate(Screen.MusicPlayer.route) },
                        onTogglePlay = music::togglePlay,
                        onPrevious = music::previous,
                        onNext = music::next,
                        // Without the tab bar under it, it sits above the system bar.
                        modifier = if (showTabs) Modifier else Modifier.navigationBarsPadding(),
                    )
                }
                if (showTabs) {
                    VeloxBottomTabBar(
                        currentRoute = currentRoute,
                        showMusic = hasMusicLibrary,
                        onTabClick = { screen ->
                            if (currentRoute != screen.route) {
                                navController.navigate(screen.route) {
                                    popUpTo(Screen.Home.route) {
                                        saveState = true
                                    }
                                    launchSingleTop = true
                                    restoreState = true
                                }
                            }
                        },
                    )
                }
            }
        },
    ) { padding ->
        NavHost(
            navController = navController,
            startDestination = startDestination,
            modifier = Modifier.padding(padding),
        ) {
            // Splash
            composable(Screen.Splash.route) {
                SplashScreen(
                    onNavigateToHome = {
                        // The app may have started offline, before the Music tab could be checked.
                        if (!hasMusicLibrary) music.checkLibraries()
                        navController.navigate(Screen.Home.route) {
                            popUpTo(Screen.Splash.route) { inclusive = true }
                            launchSingleTop = true
                        }
                    },
                    onNavigateToLogin = {
                        navController.navigate(Screen.Login.route) {
                            popUpTo(Screen.Splash.route) { inclusive = true }
                            launchSingleTop = true
                        }
                    },
                    onNavigateToDownloads = {
                        navController.navigate(Screen.MusicDownloads.createRoute(offline = true)) {
                            popUpTo(Screen.Splash.route) { inclusive = true }
                            launchSingleTop = true
                        }
                    }
                )
            }

            // Auth
            composable(Screen.Login.route) {
                LoginScreen(
                    onLoginSuccess = {
                        navController.navigate(Screen.Home.route) {
                            popUpTo(Screen.Login.route) { inclusive = true }
                        }
                    },
                )
            }

            // Main tabs
            composable(Screen.Home.route) {
                HomeScreen(
                    onMediaClick = { mediaId ->
                        navController.navigate(Screen.MediaDetail.createRoute(mediaId))
                    },
                    onPlayClick = { mediaId ->
                        navController.navigate(Screen.Player.createRoute(mediaId))
                    },
                    onSeriesClick = { seriesId ->
                        navController.navigate(Screen.SeriesDetail.createRoute(seriesId))
                    },
                    onChannelClick = { channelId ->
                        navController.navigate(Screen.LiveTvPlayer.createRoute(channelId))
                    },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                    onSearchClick = {
                        navController.navigate(Screen.Search.route)
                    },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                    onNavigateToMovies = {
                        moviesTvSection = MoviesTvSection.Movies
                        navController.navigate(Screen.MoviesTv.route) {
                            popUpTo(Screen.Home.route) { saveState = true }
                            launchSingleTop = true
                            restoreState = true
                        }
                    },
                    onNavigateToSeries = {
                        moviesTvSection = MoviesTvSection.Series
                        navController.navigate(Screen.MoviesTv.route) {
                            popUpTo(Screen.Home.route) { saveState = true }
                            launchSingleTop = true
                            restoreState = true
                        }
                    },
                    onNavigateToLiveTv = {
                        navController.navigate(Screen.LiveTv.route) {
                            popUpTo(Screen.Home.route) { saveState = true }
                            launchSingleTop = true
                            restoreState = true
                        }
                    },
                    onNavigateToMusic = {
                        navController.navigate(Screen.Music.route) {
                            popUpTo(Screen.Home.route) { saveState = true }
                            launchSingleTop = true
                            restoreState = true
                        }
                    },
                )
            }

            composable(Screen.MoviesTv.route) {
                val sectionSwitch: @Composable () -> Unit = {
                    MoviesTvSwitch(selected = moviesTvSection, onSelect = { moviesTvSection = it })
                }
                // Each keeps its scroll position while the other one shows.
                val sectionStates = rememberSaveableStateHolder()
                sectionStates.SaveableStateProvider(moviesTvSection.name) {
                    when (moviesTvSection) {
                        MoviesTvSection.Movies -> MoviesScreen(
                            onMediaClick = { mediaId ->
                                navController.navigate(Screen.MediaDetail.createRoute(mediaId))
                            },
                            onNotificationsClick = {
                                navController.navigate(Screen.Notifications.route)
                            },
                            onSearchClick = {
                                navController.navigate(Screen.Search.route)
                            },
                            onSettingsClick = {
                                navController.navigate(Screen.Settings.route)
                            },
                            title = sectionSwitch,
                        )
                        MoviesTvSection.Series -> SeriesScreen(
                            onSeriesClick = { seriesId ->
                                navController.navigate(Screen.SeriesDetail.createRoute(seriesId))
                            },
                            onNotificationsClick = {
                                navController.navigate(Screen.Notifications.route)
                            },
                            onSearchClick = {
                                navController.navigate(Screen.Search.route)
                            },
                            onSettingsClick = {
                                navController.navigate(Screen.Settings.route)
                            },
                            title = sectionSwitch,
                        )
                    }
                }
            }

            composable(Screen.Browse.route) {
                BrowseScreen(
                    onMediaClick = { mediaId ->
                        navController.navigate(Screen.MediaDetail.createRoute(mediaId))
                    },
                    onSeriesClick = { seriesId ->
                        navController.navigate(Screen.SeriesDetail.createRoute(seriesId))
                    },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                    onSearchClick = {
                        navController.navigate(Screen.Search.route)
                    },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                )
            }

            composable(Screen.LiveTv.route) {
                com.velox.app.presentation.ui.screens.livetv.LiveTvScreen(
                    onChannelClick = { channelId ->
                        navController.navigate(Screen.LiveTvPlayer.createRoute(channelId))
                    },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                    onSearchClick = {
                        navController.navigate(Screen.Search.route)
                    },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                )
            }

            composable(Screen.Music.route) {
                MusicScreen(
                    onAlbumClick = { navController.navigate(Screen.MusicAlbum.createRoute(it)) },
                    onArtistClick = { navController.navigate(Screen.MusicArtist.createRoute(it)) },
                    onPlaylistClick = { navController.navigate(Screen.MusicPlaylist.createRoute(it)) },
                    onAddToPlaylist = { navController.navigate(Screen.MusicAddToPlaylist.createRoute(it)) },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                    onSearchClick = {
                        navController.navigate(Screen.Search.route)
                    },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                    onDownloadsClick = { navController.navigate(Screen.MusicDownloads.createRoute()) },
                )
            }

            composable(Screen.Favorites.route) {
                FavoritesScreen(
                    onMediaClick = { mediaId ->
                        navController.navigate(Screen.MediaDetail.createRoute(mediaId))
                    },
                    onSeriesClick = { seriesId ->
                        navController.navigate(Screen.SeriesDetail.createRoute(seriesId))
                    },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                    onSearchClick = {
                        navController.navigate(Screen.Search.route)
                    },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                )
            }

            composable(Screen.Search.route) {
                SearchScreen(
                    onMediaClick = { mediaId ->
                        navController.navigate(Screen.MediaDetail.createRoute(mediaId))
                    },
                    onSeriesClick = { seriesId ->
                        navController.navigate(Screen.SeriesDetail.createRoute(seriesId))
                    },
                    onBackClick = {
                        navController.popBackStack()
                    },
                )
            }

            // Detail screens
            composable(
                route = Screen.MediaDetail.route,
                arguments = listOf(navArgument("mediaId") { type = NavType.IntType }),
            ) { backStackEntry ->
                val mediaId = backStackEntry.arguments?.getInt("mediaId") ?: return@composable
                MediaDetailScreen(
                    mediaId = mediaId,
                    onBackClick = { navController.popBackStack() },
                    onPlayClick = {
                        navController.navigate(Screen.Player.createRoute(mediaId))
                    },
                )
            }

            composable(
                route = Screen.SeriesDetail.route,
                arguments = listOf(navArgument("seriesId") { type = NavType.IntType }),
            ) { backStackEntry ->
                val seriesId = backStackEntry.arguments?.getInt("seriesId") ?: return@composable
                SeriesDetailScreen(
                    seriesId = seriesId,
                    onBackClick = { navController.popBackStack() },
                    onEpisodeClick = { episodeId ->
                        navController.navigate(Screen.Player.createRoute(episodeId))
                    },
                )
            }

            // Player
            composable(
                route = Screen.Player.route,
                arguments = listOf(navArgument("mediaId") { type = NavType.IntType }),
            ) {
                PlayerScreen(
                    onBackClick = { navController.popBackStack() },
                    onNavigateToMedia = { nextMediaId ->
                        // Navigate to next episode — pop current player, push new one
                        navController.popBackStack()
                        navController.navigate(Screen.Player.createRoute(nextMediaId))
                    },
                )
            }

            composable(
                route = Screen.LiveTvPlayer.route,
                arguments = listOf(navArgument("channelId") { type = NavType.IntType }),
            ) { backStackEntry ->
                val channelId = backStackEntry.arguments?.getInt("channelId") ?: return@composable
                // We shouldn't hardcode "http://192.168.1.5:8080". We'll fix it later.
                com.velox.app.presentation.ui.screens.livetv.LiveTvPlayerScreen(
                    channelId = channelId,
                    onBackClick = { navController.popBackStack() }
                )
            }

            // Music
            composable(
                route = Screen.MusicAlbum.route,
                arguments = listOf(navArgument("albumId") { type = NavType.LongType }),
            ) {
                MusicAlbumScreen(
                    onBack = { navController.popBackStack() },
                    onAlbumClick = { navController.navigate(Screen.MusicAlbum.createRoute(it)) },
                    onArtistClick = { navController.navigate(Screen.MusicArtist.createRoute(it)) },
                    onAddToPlaylist = { navController.navigate(Screen.MusicAddToPlaylist.createRoute(it)) },
                )
            }

            composable(
                route = Screen.MusicArtist.route,
                arguments = listOf(navArgument("artistId") { type = NavType.LongType }),
            ) {
                MusicArtistScreen(
                    onBack = { navController.popBackStack() },
                    onAlbumClick = { navController.navigate(Screen.MusicAlbum.createRoute(it)) },
                )
            }

            composable(
                route = Screen.MusicPlaylist.route,
                arguments = listOf(navArgument("playlistId") { type = NavType.LongType }),
            ) {
                MusicPlaylistScreen(
                    onBack = { navController.popBackStack() },
                    onAlbumClick = { navController.navigate(Screen.MusicAlbum.createRoute(it)) },
                    onArtistClick = { navController.navigate(Screen.MusicArtist.createRoute(it)) },
                    onAddToPlaylist = { navController.navigate(Screen.MusicAddToPlaylist.createRoute(it)) },
                )
            }

            composable(
                route = Screen.MusicDownloads.route,
                arguments = listOf(
                    navArgument("offline") {
                        type = NavType.BoolType
                        defaultValue = false
                    },
                ),
            ) { backStackEntry ->
                MusicDownloadsScreen(
                    offline = backStackEntry.arguments?.getBoolean("offline") ?: false,
                    onBack = { navController.popBackStack() },
                    // The splash screen checks the server again.
                    onReconnect = {
                        navController.navigate(Screen.Splash.route) {
                            popUpTo(Screen.MusicDownloads.route) { inclusive = true }
                        }
                    },
                    onAlbumClick = { navController.navigate(Screen.MusicAlbum.createRoute(it)) },
                    onArtistClick = { navController.navigate(Screen.MusicArtist.createRoute(it)) },
                    onAddToPlaylist = { navController.navigate(Screen.MusicAddToPlaylist.createRoute(it)) },
                )
            }

            composable(
                route = Screen.MusicPlayer.route,
                enterTransition = { slideIntoContainer(AnimatedContentTransitionScope.SlideDirection.Up) },
                popExitTransition = { slideOutOfContainer(AnimatedContentTransitionScope.SlideDirection.Down) },
            ) {
                NowPlayingScreen(
                    onClose = { navController.popBackStack() },
                    onAddToPlaylist = { navController.navigate(Screen.MusicAddToPlaylist.createRoute(listOf(it))) },
                    // The player gives way to the page it links to.
                    onAlbumClick = {
                        navController.popBackStack()
                        navController.navigate(Screen.MusicAlbum.createRoute(it))
                    },
                    onArtistClick = {
                        navController.popBackStack()
                        navController.navigate(Screen.MusicArtist.createRoute(it))
                    },
                )
            }

            dialog(
                route = Screen.MusicAddToPlaylist.route,
                arguments = listOf(
                    navArgument("trackIds") {
                        type = NavType.StringType
                        defaultValue = ""
                    },
                ),
            ) {
                MusicAddToPlaylistDialog(onDismiss = { navController.popBackStack() })
            }

            // Settings
            composable(Screen.Settings.route) {
                SettingsScreen(
                    onBackClick = { navController.popBackStack() },
                    onProfileClick = {
                        navController.navigate(Screen.Profile.route)
                    },
                    onNotificationsClick = {
                        navController.navigate(Screen.Notifications.route)
                    },
                )
            }

            composable(Screen.Profile.route) {
                ProfileScreen(
                    onBackClick = { navController.popBackStack() },
                    onSettingsClick = {
                        navController.navigate(Screen.Settings.route)
                    },
                    onSignedOut = {
                        // Clear the whole stack: nothing behind login should be
                        // reachable with the back button once signed out.
                        navController.navigate(Screen.Login.route) {
                            popUpTo(navController.graph.id) { inclusive = true }
                            launchSingleTop = true
                        }
                    },
                )
            }

            composable(Screen.Notifications.route) {
                NotificationsScreen(
                    onBackClick = { navController.popBackStack() },
                )
            }
        }
    }
}

private const val UI_PREFS = "velox_ui"
private const val KEY_MOVIES_TV_SECTION = "movies_tv_section"
