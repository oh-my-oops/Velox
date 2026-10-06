package com.velox.app.presentation.viewmodel.music

import androidx.compose.runtime.Immutable
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.model.music.MusicTrack
import com.velox.app.domain.repository.music.MusicRepository
import kotlinx.coroutines.async
import kotlinx.coroutines.coroutineScope

// The Music tab's "All" view: shortcuts to what the user plays, then shelves
// of the library.

// A quick-access tile: an album or a playlist.
@Immutable
sealed interface MusicShortcut {
    data class Album(val id: Long, val title: String, val cover: ImageResource?) : MusicShortcut

    data class Playlist(val playlist: MusicPlaylist) : MusicShortcut
}

@Immutable
data class MusicHome(
    val shortcuts: List<MusicShortcut> = emptyList(),
    val newest: List<MusicAlbum> = emptyList(),
    val mostPlayed: List<MusicTrack> = emptyList(),
    val artists: List<MusicArtist> = emptyList(),
    val playlists: List<MusicPlaylist> = emptyList(),
    val loaded: Boolean = false,
    val loading: Boolean = false,
    val failed: Boolean = false,
)

const val HOME_SHORTCUTS = 8
private const val HOME_RECENT_PLAYS = 50
private const val HOME_MOST_PLAYED = 6
private const val HOME_SHELF = 12

// The albums of the latest plays, then the latest playlists, then the newest
// albums: up to max tiles, none twice.
fun pickShortcuts(
    recent: List<MusicTrack>,
    playlists: List<MusicPlaylist>,
    newest: List<MusicAlbum>,
    max: Int = HOME_SHORTCUTS,
): List<MusicShortcut> {
    val albums = recent.distinctBy { it.albumId }.map { MusicShortcut.Album(it.albumId, it.albumTitle, it.cover) }
    val played = albums.mapTo(HashSet()) { it.id }
    val unplayed = newest.filter { it.id !in played }.map { MusicShortcut.Album(it.id, it.title, it.cover) }
    return (albums + playlists.map { MusicShortcut.Playlist(it) } + unplayed).take(max)
}

// Fetches every shelf at once. Null when all of them failed; a shelf that
// failed alone stays empty.
suspend fun loadMusicHome(repository: MusicRepository): MusicHome? = coroutineScope {
    val recent = async { repository.getTracks(null, "recent", null, HOME_RECENT_PLAYS, 0) }
    val mostPlayed = async { repository.getTracks(null, "most_played", null, HOME_MOST_PLAYED, 0) }
    val newest = async { repository.getAlbums(null, "added", HOME_SHELF, 0) }
    val artists = async { repository.getArtists(null, "name", HOME_SHELF, 0) }
    val playlists = async { repository.getPlaylists() }
    val results = listOf(recent.await(), mostPlayed.await(), newest.await(), artists.await(), playlists.await())
    if (results.all { it is DataResult.Error }) return@coroutineScope null
    val playlistList = playlists.await().getOrNull().orEmpty()
    val newestList = newest.await().getOrNull().orEmpty()
    MusicHome(
        shortcuts = pickShortcuts(recent.await().getOrNull().orEmpty(), playlistList, newestList),
        newest = newestList,
        mostPlayed = mostPlayed.await().getOrNull().orEmpty(),
        artists = artists.await().getOrNull().orEmpty(),
        playlists = playlistList,
        loaded = true,
    )
}
