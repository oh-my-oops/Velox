package com.velox.app.presentation.navigation

sealed class Screen(val route: String) {
    data object Splash : Screen("splash")
    data object Login : Screen("login")
    data object Home : Screen("home")
    // Movies and Series in one tab, with a switch at the top.
    data object MoviesTv : Screen("movies_tv")
    data object Browse : Screen("browse")
    data object Favorites : Screen("favorites")
    data object Search : Screen("search")
    data object MediaDetail : Screen("media/{mediaId}") {
        fun createRoute(mediaId: Int) = "media/$mediaId"
    }
    data object SeriesDetail : Screen("series/{seriesId}") {
        fun createRoute(seriesId: Int) = "series/$seriesId"
    }
    data object Player : Screen("player/{mediaId}") {
        fun createRoute(mediaId: Int) = "player/$mediaId"
    }
    data object Settings : Screen("settings")
    data object Profile : Screen("profile")
    data object Notifications : Screen("notifications")
    data object LiveTv : Screen("livetv")
    data object LiveTvPlayer : Screen("livetv_player/{channelId}") {
        fun createRoute(channelId: Int) = "livetv_player/$channelId"
    }
    data object Music : Screen("music")
    data object MusicAlbum : Screen("music/albums/{albumId}") {
        fun createRoute(albumId: Long) = "music/albums/$albumId"
    }
    data object MusicArtist : Screen("music/artists/{artistId}") {
        fun createRoute(artistId: Long) = "music/artists/$artistId"
    }
    data object MusicPlaylist : Screen("music/playlists/{playlistId}") {
        fun createRoute(playlistId: Long) = "music/playlists/$playlistId"
    }
    data object MusicPlayer : Screen("music/player")
    data object MusicDownloads : Screen("music/downloads?offline={offline}") {
        // offline: the app started without the server, and opened here.
        fun createRoute(offline: Boolean = false) = "music/downloads?offline=$offline"
    }
    // Without tracks it names a new, empty playlist.
    data object MusicAddToPlaylist : Screen("music/add-to-playlist?trackIds={trackIds}") {
        fun createRoute(trackIds: List<Long>) = "music/add-to-playlist?trackIds=${trackIds.joinToString(",")}"
    }
}

// What the Movies & TV tab shows.
enum class MoviesTvSection { Movies, Series }
