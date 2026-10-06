package com.velox.app.playback.music

import android.app.Notification
import android.app.PendingIntent
import android.content.Intent
import androidx.annotation.OptIn
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.offline.Download
import androidx.media3.exoplayer.offline.DownloadManager
import androidx.media3.exoplayer.offline.DownloadNotificationHelper
import androidx.media3.exoplayer.offline.DownloadService
import androidx.media3.exoplayer.scheduler.PlatformScheduler
import androidx.media3.exoplayer.scheduler.Scheduler
import com.velox.app.MainActivity
import com.velox.app.R
import dagger.hilt.android.AndroidEntryPoint
import javax.inject.Inject

// MusicDownloadService saves songs in the background, with a notification
// while it works. Downloads waiting for a network go on once there is one;
// on Android 11 and older, also after the app was closed (Media3 schedules a
// job, which Android 12 no longer lets start a foreground service).
@OptIn(UnstableApi::class)
@AndroidEntryPoint
class MusicDownloadService : DownloadService(
    NOTIFICATION_ID,
    DEFAULT_FOREGROUND_NOTIFICATION_UPDATE_INTERVAL,
    CHANNEL_ID,
    R.string.music_download_channel,
    0,
) {
    @Inject lateinit var downloads: MusicDownloads

    private val notifications by lazy { DownloadNotificationHelper(this, CHANNEL_ID) }

    override fun getDownloadManager(): DownloadManager = downloads.manager

    override fun getScheduler(): Scheduler = PlatformScheduler(this, JOB_ID)

    override fun getForegroundNotification(downloads: MutableList<Download>, notMetRequirements: Int): Notification =
        notifications.buildProgressNotification(
            this,
            android.R.drawable.stat_sys_download,
            // Its own request code: the music notification's intent opens the player.
            PendingIntent.getActivity(
                this,
                NOTIFICATION_ID,
                Intent(this, MainActivity::class.java).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
                PendingIntent.FLAG_IMMUTABLE,
            ),
            null,
            downloads,
            notMetRequirements,
        )

    // Android 15 allows a dataSync service 6 hours a day: it must stop when told, or the app crashes.
    override fun onTimeout(startId: Int, fgsType: Int) {
        stopSelf()
    }

    private companion object {
        const val NOTIFICATION_ID = 2002
        const val CHANNEL_ID = "velox_music_downloads"
        const val JOB_ID = 2002
    }
}
