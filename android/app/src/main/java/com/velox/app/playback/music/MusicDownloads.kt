package com.velox.app.playback.music

import android.content.Context
import androidx.annotation.OptIn
import androidx.media3.common.util.UnstableApi
import androidx.media3.database.StandaloneDatabaseProvider
import androidx.media3.datasource.DataSource
import androidx.media3.datasource.cache.CacheDataSource
import androidx.media3.datasource.cache.NoOpCacheEvictor
import androidx.media3.datasource.cache.SimpleCache
import androidx.media3.datasource.okhttp.OkHttpDataSource
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadManager
import androidx.media3.exoplayer.offline.DownloadRequest
import androidx.media3.exoplayer.offline.DownloadService
import androidx.media3.exoplayer.scheduler.Requirements
import com.velox.app.data.api.AuthManager
import com.velox.app.data.api.ServerPrefsManager
import com.velox.app.domain.model.music.MusicDownload
import com.velox.app.domain.model.music.MusicDownloadState
import com.velox.app.domain.model.music.MusicTrack
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import okhttp3.OkHttpClient
import okhttp3.logging.HttpLoggingInterceptor
import timber.log.Timber
import java.io.File
import java.io.IOException
import java.util.concurrent.Executors
import javax.inject.Inject
import javax.inject.Singleton

// MusicDownloads keeps songs on the device, to play without the server. A
// download belongs to the server and user it was made for: other accounts
// don't see it, and signing out keeps it for when its owner is back.
@OptIn(UnstableApi::class)
@Singleton
class MusicDownloads @Inject constructor(
    @ApplicationContext private val context: Context,
    okHttpClient: OkHttpClient,
    private val serverPrefsManager: ServerPrefsManager,
    authManager: AuthManager,
) {
    private val scope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate)

    // The app client logs whole bodies in debug builds, which would hold an
    // entire audio file in memory.
    private val client = okHttpClient.newBuilder()
        .apply { interceptors().removeAll { it is HttpLoggingInterceptor } }
        .build()

    private val database = StandaloneDatabaseProvider(context)

    // A file leaves the cache only with its download.
    private val cache = SimpleCache(File(context.filesDir, DIRECTORY), NoOpCacheEvictor(), database)

    internal val manager = DownloadManager(
        context,
        database,
        cache,
        OkHttpDataSource.Factory(client),
        Executors.newFixedThreadPool(PARALLEL_DOWNLOADS),
    ).apply {
        requirements = Requirements(Requirements.NETWORK)
        maxParallelDownloads = PARALLEL_DOWNLOADS
    }

    // The music player's source: a downloaded song from the device, any other
    // from the server. Only downloads write to the cache.
    internal val playbackSource: DataSource.Factory = CacheDataSource.Factory()
        .setCache(cache)
        .setUpstreamDataSourceFactory(OkHttpDataSource.Factory(client))
        .setCacheWriteDataSinkFactory(null)

    // "{user id}@{server url}"; null when signed out.
    private val owner: Flow<String?> =
        combine(serverPrefsManager.serverUrl, authManager.userId) { url, user -> user?.let { "$it@$url" } }

    private class Entry(val download: Download, val track: MusicTrack)

    // Every download on the device, by id.
    private val entries = MutableStateFlow<Map<String, Entry>>(emptyMap())
    private val loaded = CompletableDeferred<Unit>()
    private val tick = MutableStateFlow(0)

    // The signed-in user's downloads.
    val downloads: StateFlow<List<MusicDownload>> = combine(owner, entries, tick) { owner, entries, _ ->
        // Progress is kept in the manager's own copies.
        val live = manager.currentDownloads.associateBy { it.request.id }
        owner?.let { entries.of(it) }.orEmpty()
            .mapNotNull { (id, entry) -> (live[id] ?: entry.download).toMusicDownload(entry.track) }
    }.stateIn(scope, SharingStarted.Eagerly, emptyList())

    init {
        manager.addListener(
            object : DownloadManager.Listener {
                override fun onDownloadChanged(manager: DownloadManager, download: Download, finalException: Exception?) {
                    val id = download.request.id
                    val track = entries.value[id]?.track ?: download.request.data.toDownloadedTrack() ?: return
                    entries.update { it + (id to Entry(download, track)) }
                }

                override fun onDownloadRemoved(manager: DownloadManager, download: Download) {
                    entries.update { it - download.request.id }
                }
            },
        )
        scope.launch {
            val saved = withContext(Dispatchers.IO) { savedEntries() }
            // Changes reported while reading are newer.
            entries.update { saved + it }
            loaded.complete(Unit)
            runOnlyOwn(owner.first())
            // The manager starts paused: the service picks up downloads left
            // unfinished when the app was closed.
            if (saved.values.any { !it.download.isTerminalState }) startService()
            owner.distinctUntilChanged().collect { runOnlyOwn(it) }
        }
        // Progress isn't reported: it is read every second while songs download.
        scope.launch {
            entries.map { all -> all.values.any { it.download.state == Download.STATE_DOWNLOADING } }
                .distinctUntilChanged()
                .collectLatest { downloading ->
                    while (downloading) {
                        delay(PROGRESS_MS)
                        tick.update { it + 1 }
                    }
                }
        }
    }

    // Saves songs on the device. Songs saved or on their way already are left
    // as they are; failed ones start again.
    suspend fun download(tracks: List<MusicTrack>) {
        val owner = owner.first() ?: return
        val base = serverPrefsManager.serverUrl.first()
        val have = downloads.value.filter { it.state != MusicDownloadState.Failed }.mapTo(HashSet()) { it.track.id }
        val requests = tracks.distinctBy { it.id }.filter { it.id !in have }.map { track ->
            val id = downloadId(owner, track.id)
            DownloadRequest.Builder(id, MusicStream.uri(base, track))
                .setCustomCacheKey(id)
                .setData(track.toDownloadData())
                .build()
        }
        if (requests.isEmpty()) return
        requests.forEach(manager::addDownload)
        startService()
    }

    // Deletes songs from the device.
    suspend fun remove(trackIds: Collection<Long>) {
        val owner = owner.first() ?: return
        trackIds.forEach { manager.removeDownload(downloadId(owner, it)) }
    }

    // Whether the signed-in user has songs to play without the server.
    suspend fun hasDownloads(): Boolean {
        loaded.await()
        val owner = owner.first() ?: return false
        return entries.value.of(owner).values.any { it.download.state == Download.STATE_COMPLETED }
    }

    // The signed-in user, as downloads name their owner.
    internal suspend fun owner(): String? = owner.first()

    // Only the signed-in user's songs download: another user's would be fetched
    // with this user's token, even from that user's server. They wait, stopped,
    // until their owner signs in again.
    private fun runOnlyOwn(owner: String?) {
        entries.value.forEach { (id, entry) ->
            if (entry.download.isTerminalState) return@forEach
            val own = owner != null && id.startsWith("$owner#")
            manager.setStopReason(id, if (own) Download.STOP_REASON_NONE else STOPPED_OTHER_OWNER)
        }
    }

    // Runs the downloads, keeping the app alive with a notification while
    // they save. Android doesn't allow starting it from the background (as
    // when Android Auto starts the music); downloads then wait for the app.
    private fun startService() {
        try {
            DownloadService.start(context, MusicDownloadService::class.java)
        } catch (e: IllegalStateException) {
            Timber.w(e, "Music downloads wait for the app to open")
        }
    }

    private fun savedEntries(): Map<String, Entry> = try {
        buildMap {
            manager.downloadIndex.getDownloads().use { cursor ->
                while (cursor.moveToNext()) {
                    val download = cursor.download
                    download.request.data.toDownloadedTrack()?.let { put(download.request.id, Entry(download, it)) }
                }
            }
        }
    } catch (e: IOException) {
        // A broken database mustn't keep the app from starting.
        Timber.e(e, "Couldn't read the music downloads")
        emptyMap()
    }

    private fun Map<String, Entry>.of(owner: String) = filterKeys { it.startsWith("$owner#") }

    private fun Download.toMusicDownload(track: MusicTrack): MusicDownload? {
        val state = when (state) {
            Download.STATE_COMPLETED -> MusicDownloadState.Done
            Download.STATE_DOWNLOADING -> MusicDownloadState.Downloading
            Download.STATE_FAILED -> MusicDownloadState.Failed
            Download.STATE_REMOVING -> return null
            // Queued, waiting for a network, or starting over.
            else -> MusicDownloadState.Queued
        }
        return MusicDownload(track, state, percentDownloaded, bytesDownloaded)
    }

    private companion object {
        const val DIRECTORY = "music_downloads"
        const val PARALLEL_DOWNLOADS = 2
        const val PROGRESS_MS = 1000L
        const val STOPPED_OTHER_OWNER = 1 // a download's stop reason
    }
}

// A download's id, which is also the cache key of its file.
internal fun downloadId(owner: String, trackId: Long) = "$owner#$trackId"
