package com.velox.app.playback.music

import androidx.annotation.OptIn
import androidx.media3.common.C
import androidx.media3.common.ForwardingPlayer
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.ShuffleOrder.DefaultShuffleOrder

// MusicPlayer shuffles the way the web player does: turning shuffle on (or
// starting a shuffled queue) plays the current track first and the rest in a
// random order, and "play next" stays next while shuffled. Left alone,
// ExoPlayer starts somewhere in the middle of its random order and never plays
// what comes before the current track in it.
@OptIn(UnstableApi::class)
internal class MusicPlayer(private val exo: ExoPlayer) : ForwardingPlayer(exo) {

    override fun setShuffleModeEnabled(shuffleModeEnabled: Boolean) {
        if (shuffleModeEnabled) exo.setShuffleOrder(orderStartingAt(exo.currentMediaItemIndex))
        super.setShuffleModeEnabled(shuffleModeEnabled)
    }

    override fun setMediaItems(mediaItems: List<MediaItem>, startIndex: Int, startPositionMs: Long) {
        super.setMediaItems(mediaItems, startIndex, startPositionMs)
        if (exo.shuffleModeEnabled) exo.setShuffleOrder(orderStartingAt(exo.currentMediaItemIndex))
    }

    override fun setMediaItems(mediaItems: List<MediaItem>, resetPosition: Boolean) {
        super.setMediaItems(mediaItems, resetPosition)
        if (exo.shuffleModeEnabled) exo.setShuffleOrder(orderStartingAt(exo.currentMediaItemIndex))
    }

    override fun addMediaItems(mediaItems: List<MediaItem>) = addMediaItems(exo.mediaItemCount, mediaItems)

    override fun addMediaItems(index: Int, mediaItems: List<MediaItem>) {
        if (!exo.shuffleModeEnabled || mediaItems.isEmpty() || exo.mediaItemCount == 0) {
            super.addMediaItems(index, mediaItems)
            return
        }
        val count = mediaItems.size
        val shift = { i: Int -> if (i >= index) i + count else i }
        val current = shift(exo.currentMediaItemIndex)
        val order = playOrder().map(shift)
        super.addMediaItems(index, mediaItems)
        // Inserted right after the current track means "play next"; anything
        // else joins the end of the shuffled queue.
        val at = if (index == current + 1) order.indexOf(current) + 1 else order.size
        val added = (index until index + count).toList()
        setOrder(order.take(at) + added + order.drop(at))
    }

    // Plays other's queue from index, in its order and modes: a crossfade
    // moves the queue to this player.
    fun takeQueue(other: MusicPlayer, index: Int) {
        exo.setMediaItems(List(other.mediaItemCount) { other.getMediaItemAt(it) }, index, 0)
        exo.repeatMode = other.repeatMode
        exo.shuffleModeEnabled = other.shuffleModeEnabled
        if (other.shuffleModeEnabled) setOrder(other.playOrder())
        exo.pauseAtEndOfMediaItems = false
    }

    // Swaps the item at index (the FLAC fallback) without reshuffling the queue.
    fun replaceKeepingOrder(index: Int, mediaItem: MediaItem) {
        val order = if (exo.shuffleModeEnabled) playOrder() else null
        exo.replaceMediaItem(index, mediaItem)
        order?.let(::setOrder)
    }

    private fun orderStartingAt(start: Int): DefaultShuffleOrder {
        val rest = (0 until exo.mediaItemCount).filter { it != start }.shuffled()
        return if (start in 0 until exo.mediaItemCount) {
            DefaultShuffleOrder((listOf(start) + rest).toIntArray(), System.nanoTime())
        } else {
            DefaultShuffleOrder(rest.toIntArray(), System.nanoTime())
        }
    }

    private fun setOrder(order: List<Int>) {
        exo.setShuffleOrder(DefaultShuffleOrder(order.toIntArray(), System.nanoTime()))
    }

    // Queue indices in the order they play while shuffled.
    private fun playOrder(): List<Int> {
        val timeline = exo.currentTimeline
        val order = ArrayList<Int>(timeline.windowCount)
        var i = if (timeline.isEmpty) C.INDEX_UNSET else timeline.getFirstWindowIndex(true)
        while (i != C.INDEX_UNSET) {
            order += i
            i = timeline.getNextWindowIndex(i, Player.REPEAT_MODE_OFF, true)
        }
        return order
    }
}
