package com.velox.app.playback.music

import android.content.Context
import android.net.Uri
import androidx.annotation.OptIn
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.MediaMetadata
import androidx.media3.common.util.UnstableApi
import androidx.media3.session.LibraryResult
import androidx.media3.session.MediaLibraryService.LibraryParams
import androidx.media3.session.MediaLibraryService.MediaLibrarySession
import androidx.media3.session.MediaSession
import androidx.media3.session.MediaSession.MediaItemsWithStartPosition
import androidx.media3.session.SessionError
import com.google.common.collect.ImmutableList
import com.google.common.util.concurrent.Futures
import com.google.common.util.concurrent.ListenableFuture
import com.google.common.util.concurrent.SettableFuture
import com.velox.app.R
import com.velox.app.domain.model.DataResult
import com.velox.app.domain.model.music.MusicAlbum
import com.velox.app.domain.model.music.MusicArtist
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.domain.repository.music.MusicRepository
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.launch

// Browsing for Android Auto (root → albums / artists / playlists), and turning
// the media items controllers send into playable ones.
@OptIn(UnstableApi::class)
internal class MusicLibraryCallback(
    private val context: Context,
    private val repository: MusicRepository,
    private val downloads: MusicDownloads,
    private val serverUrl: () -> String,
    private val scope: CoroutineScope,
) : MediaLibrarySession.Callback {

    override fun onGetLibraryRoot(
        session: MediaLibrarySession,
        browser: MediaSession.ControllerInfo,
        params: LibraryParams?,
    ): ListenableFuture<LibraryResult<MediaItem>> = Futures.immediateFuture(
        LibraryResult.ofItem(
            folder(MusicMediaId.ROOT, context.getString(R.string.music_title), MediaMetadata.MEDIA_TYPE_FOLDER_MIXED),
            params,
        ),
    )

    override fun onGetChildren(
        session: MediaLibrarySession,
        browser: MediaSession.ControllerInfo,
        parentId: String,
        page: Int,
        pageSize: Int,
        params: LibraryParams?,
    ): ListenableFuture<LibraryResult<ImmutableList<MediaItem>>> = scope.future {
        val limit = pageSize.coerceIn(1, MAX_PAGE)
        val offset = (page.toLong() * pageSize).coerceAtMost(Int.MAX_VALUE.toLong()).toInt()
        val parsed = MusicMediaId.parse(parentId)
        val children: DataResult<List<MediaItem>> = when {
            parentId == MusicMediaId.ROOT -> DataResult.success(
                listOf(
                    folder(MusicMediaId.ALBUMS, context.getString(R.string.music_tab_albums), MediaMetadata.MEDIA_TYPE_FOLDER_ALBUMS),
                    folder(MusicMediaId.ARTISTS, context.getString(R.string.music_tab_artists), MediaMetadata.MEDIA_TYPE_FOLDER_ARTISTS),
                    folder(MusicMediaId.PLAYLISTS, context.getString(R.string.music_tab_playlists), MediaMetadata.MEDIA_TYPE_FOLDER_PLAYLISTS),
                ),
            )
            parentId == MusicMediaId.ALBUMS ->
                repository.getAlbums(null, null, limit, offset).map { albums -> albums.map { it.toBrowseItem() } }
            parentId == MusicMediaId.ARTISTS ->
                repository.getArtists(null, null, limit, offset).map { artists -> artists.map { it.toBrowseItem() } }
            // The lists below aren't paged by the server: only page 0 has items.
            page > 0 -> DataResult.success(emptyList())
            parentId == MusicMediaId.PLAYLISTS ->
                repository.getPlaylists().map { playlists -> playlists.map { it.toBrowseItem() } }
            parsed?.kind == KIND_ALBUM -> expand(parentId).map { it.first }
            parsed?.kind == KIND_PLAYLIST -> expand(parentId).map { it.first }
            parsed?.kind == KIND_ARTIST ->
                repository.getArtist(parsed.id).map { artist -> (artist.albums + artist.appearsOn).map { it.toBrowseItem() } }
            else -> DataResult.notFound()
        }
        when (children) {
            is DataResult.Success -> LibraryResult.ofItemList(children.data, params)
            is DataResult.Error -> LibraryResult.ofError(SessionError.ERROR_IO)
        }
    }

    override fun onAddMediaItems(
        mediaSession: MediaSession,
        controller: MediaSession.ControllerInfo,
        mediaItems: List<MediaItem>,
    ): ListenableFuture<List<MediaItem>> = scope.future {
        mediaItems.flatMap { item -> playable(item)?.let(::listOf) ?: expand(item.mediaId).orThrow().first }.withCacheKeys()
    }

    override fun onSetMediaItems(
        mediaSession: MediaSession,
        controller: MediaSession.ControllerInfo,
        mediaItems: List<MediaItem>,
        startIndex: Int,
        startPositionMs: Long,
    ): ListenableFuture<MediaItemsWithStartPosition> = scope.future {
        val single = mediaItems.singleOrNull()
        if (single != null && playable(single) == null) {
            // An Android Auto pick stands for its album or playlist, played
            // from that track.
            val (items, start) = expand(single.mediaId).orThrow()
            MediaItemsWithStartPosition(items.withCacheKeys(), start, C.TIME_UNSET)
        } else {
            MediaItemsWithStartPosition(mediaItems.mapNotNull(::playable).withCacheKeys(), startIndex, startPositionMs)
        }
    }

    // A downloaded song plays from the device: the player's cache keeps its
    // file under the download's id.
    private suspend fun List<MediaItem>.withCacheKeys(): List<MediaItem> {
        val owner = downloads.owner() ?: return this
        return map { it.buildUpon().setCustomCacheKey(downloadId(owner, it.trackId())).build() }
    }

    // The item with its stream URI, or null when it only has a media id.
    private fun playable(item: MediaItem): MediaItem? {
        if (item.localConfiguration != null) return item
        val uri: Uri = item.requestMetadata.mediaUri ?: return null
        return item.buildUpon().setUri(uri).build()
    }

    // An album or playlist id as its playable tracks, with the index of the
    // track the id names (0 when it names none).
    private suspend fun expand(mediaId: String): DataResult<Pair<List<MediaItem>, Int>> {
        val parsed = MusicMediaId.parse(mediaId) ?: return DataResult.notFound()
        val base = serverUrl()
        return when (parsed.kind) {
            KIND_ALBUM -> repository.getAlbum(parsed.id).map { album ->
                val items = album.tracks.map { it.toMediaItem(MusicMediaId.albumTrack(parsed.id, it.id), MusicStream.uri(base, it)) }
                items to album.tracks.indexOfFirst { it.id == parsed.childId }.coerceAtLeast(0)
            }
            KIND_PLAYLIST -> repository.getPlaylist(parsed.id).map { playlist ->
                val items = playlist.items.map {
                    it.track.toMediaItem(MusicMediaId.playlistItem(parsed.id, it.itemId), MusicStream.uri(base, it.track))
                }
                items to playlist.items.indexOfFirst { it.itemId == parsed.childId }.coerceAtLeast(0)
            }
            else -> DataResult.notFound()
        }
    }

    private fun folder(id: String, title: String, mediaType: Int) = MediaItem.Builder()
        .setMediaId(id)
        .setMediaMetadata(
            MediaMetadata.Builder()
                .setTitle(title)
                .setIsBrowsable(true)
                .setIsPlayable(false)
                .setMediaType(mediaType)
                .build(),
        )
        .build()

    private fun MusicAlbum.toBrowseItem() = MediaItem.Builder()
        .setMediaId(MusicMediaId.album(id))
        .setMediaMetadata(
            MediaMetadata.Builder()
                .setTitle(title)
                .setArtist(artistName)
                .setSubtitle(artistName)
                .setArtworkUri(cover?.let { Uri.parse(it.artworkUrl()) })
                .setIsBrowsable(true)
                .setIsPlayable(true)
                .setMediaType(MediaMetadata.MEDIA_TYPE_ALBUM)
                .build(),
        )
        .build()

    private fun MusicArtist.toBrowseItem() = MediaItem.Builder()
        .setMediaId(MusicMediaId.artist(id))
        .setMediaMetadata(
            MediaMetadata.Builder()
                .setTitle(name)
                .setArtworkUri(image?.let { Uri.parse(it.artworkUrl()) })
                .setIsBrowsable(true)
                .setIsPlayable(false)
                .setMediaType(MediaMetadata.MEDIA_TYPE_ARTIST)
                .build(),
        )
        .build()

    private fun MusicPlaylist.toBrowseItem() = MediaItem.Builder()
        .setMediaId(MusicMediaId.playlist(id))
        .setMediaMetadata(
            MediaMetadata.Builder()
                .setTitle(name)
                .setArtworkUri(covers.firstOrNull()?.let { Uri.parse(it.artworkUrl()) })
                .setIsBrowsable(true)
                .setIsPlayable(true)
                .setMediaType(MediaMetadata.MEDIA_TYPE_PLAYLIST)
                .build(),
        )
        .build()

    private fun <T> DataResult<T>.orThrow(): T = when (this) {
        is DataResult.Success -> data
        is DataResult.Error -> throw IllegalStateException(error.message)
    }

    private companion object {
        const val KIND_ALBUM = "album"
        const val KIND_ARTIST = "artist"
        const val KIND_PLAYLIST = "playlist"

        // Android Auto asks for whole lists at once; the server pages by 500.
        const val MAX_PAGE = 500
    }
}

// Runs block in scope and hands its result to Media3 as a ListenableFuture.
internal fun <T> CoroutineScope.future(block: suspend () -> T): ListenableFuture<T> {
    val future = SettableFuture.create<T>()
    launch {
        try {
            future.set(block())
        } catch (e: CancellationException) {
            future.cancel(false)
            throw e
        } catch (e: Exception) {
            future.setException(e)
        }
    }
    return future
}
