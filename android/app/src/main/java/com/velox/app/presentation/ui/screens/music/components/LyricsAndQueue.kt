package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.animateScrollBy
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicQueueItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.player.formatTime
import com.velox.app.presentation.viewmodel.music.LyricsState
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// Lines show up a little early: the eye reads ahead of the singer.
private const val LYRICS_LEAD_SECONDS = 0.3

// Rendering thousands of queue rows would only slow the panel down.
private const val QUEUE_SHOWN = 200

// A track's lyrics. Synced lyrics follow the playback, keeping the current
// line in the middle; tapping a line seeks to it.
@Composable
fun LyricsView(lyrics: LyricsState, positionMs: Long, onSeek: (Long) -> Unit, modifier: Modifier = Modifier) {
    when (lyrics) {
        LyricsState.Loading -> Box(modifier = modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            CircularProgressIndicator(color = NetflixLightGray, modifier = Modifier.size(24.dp))
        }
        LyricsState.None -> Box(modifier = modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            Text(stringResource(R.string.music_player_no_lyrics), color = NetflixLightGray)
        }
        is LyricsState.Ready -> LyricsLines(lyrics.lyrics, positionMs, onSeek, modifier)
    }
}

@Composable
private fun LyricsLines(lyrics: MusicLyrics, positionMs: Long, onSeek: (Long) -> Unit, modifier: Modifier) {
    val lines = lyrics.lines
    var active = -1
    if (lyrics.synced) {
        val time = positionMs / 1000.0 + LYRICS_LEAD_SECONDS
        for (i in lines.indices) {
            if (lines[i].timeSeconds > time) break
            active = i
        }
    }

    val listState = rememberLazyListState()
    LaunchedEffect(active) {
        if (active < 0) return@LaunchedEffect
        var line = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.index == active }
        if (line == null) {
            listState.scrollToItem(active)
            line = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.index == active } ?: return@LaunchedEffect
        }
        val layout = listState.layoutInfo
        val center = (layout.viewportStartOffset + layout.viewportEndOffset) / 2
        listState.animateScrollBy((line.offset + line.size / 2 - center).toFloat())
    }

    BoxWithConstraints(modifier = modifier.fillMaxSize()) {
        // Room above and below, so the first and last lines can be centred.
        LazyColumn(
            state = listState,
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(horizontal = 8.dp, vertical = maxHeight * 0.3f),
        ) {
            if (lyrics.synced) {
                itemsIndexed(lines) { i, line ->
                    val color by animateColorAsState(
                        targetValue = when {
                            i == active -> NetflixWhite
                            i < active -> NetflixWhite.copy(alpha = 0.4f)
                            else -> NetflixWhite.copy(alpha = 0.25f)
                        },
                        animationSpec = tween(300),
                        label = "lyric",
                    )
                    Text(
                        text = line.text.ifEmpty { "♪" },
                        color = color,
                        fontSize = 22.sp,
                        lineHeight = 28.sp,
                        fontWeight = FontWeight.Bold,
                        modifier = Modifier
                            .fillMaxWidth()
                            .clickable { onSeek((line.timeSeconds * 1000).toLong()) }
                            .padding(vertical = 6.dp),
                    )
                }
            } else {
                items(lines) { line ->
                    if (line.text.isEmpty()) {
                        Spacer(modifier = Modifier.height(20.dp))
                    } else {
                        Text(
                            text = line.text,
                            color = NetflixWhite.copy(alpha = 0.8f),
                            fontSize = 18.sp,
                            modifier = Modifier.padding(vertical = 2.dp),
                        )
                    }
                }
            }
            if (lyrics.source == "lrclib") {
                item {
                    Text(
                        text = stringResource(R.string.music_player_lyrics_from),
                        color = NetflixLightGray,
                        fontSize = 12.sp,
                        modifier = Modifier.padding(top = 32.dp),
                    )
                }
            }
        }
    }
}

// The current track and what plays after it; tap to jump, × to remove.
@Composable
fun QueueView(state: MusicPlayerState, onJump: (Int) -> Unit, onRemove: (Int) -> Unit, modifier: Modifier = Modifier) {
    val upNext = state.upNext
    val shown = upNext.take(QUEUE_SHOWN)
    LazyColumn(modifier = modifier.fillMaxSize()) {
        state.current?.let { current ->
            item(key = "now-label") { QueueLabel(stringResource(R.string.music_player_now_playing)) }
            item(key = "now") { QueueRow(current, isCurrent = true, onClick = {}, onRemove = {}) }
        }
        item(key = "next-label") {
            QueueLabel(stringResource(R.string.music_player_queue), Modifier.padding(top = 16.dp))
        }
        if (shown.isEmpty()) {
            item(key = "empty") {
                Text(
                    stringResource(R.string.music_player_queue_empty),
                    color = NetflixLightGray,
                    fontSize = 14.sp,
                    modifier = Modifier.padding(horizontal = 8.dp),
                )
            }
        }
        items(shown, key = { "queue-$it" }) { index ->
            QueueRow(state.queue[index], isCurrent = false, onClick = { onJump(index) }, onRemove = { onRemove(index) })
        }
        if (upNext.size > shown.size) {
            item(key = "more") {
                Text(
                    stringResource(R.string.music_player_more_in_queue, upNext.size - shown.size),
                    color = NetflixLightGray,
                    fontSize = 12.sp,
                    modifier = Modifier.padding(8.dp),
                )
            }
        }
    }
}

@Composable
private fun QueueLabel(text: String, modifier: Modifier = Modifier) {
    Text(
        text = text.uppercase(),
        color = NetflixLightGray,
        fontSize = 12.sp,
        fontWeight = FontWeight.SemiBold,
        letterSpacing = 1.sp,
        modifier = modifier.padding(horizontal = 8.dp, vertical = 4.dp),
    )
}

@Composable
private fun QueueRow(item: MusicQueueItem, isCurrent: Boolean, onClick: () -> Unit, onRemove: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(6.dp))
            .clickable(enabled = !isCurrent, onClick = onClick)
            .padding(start = 8.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        MusicArtwork(item.artworkUrl, Modifier.size(40.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = item.title,
                color = if (isCurrent) NetflixRed else NetflixWhite,
                fontSize = 14.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Text(
                text = item.artist,
                color = NetflixLightGray,
                fontSize = 12.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
        }
        if (isCurrent) {
            Icon(
                LucideIcons.NowPlaying,
                contentDescription = null,
                tint = NetflixRed,
                modifier = Modifier.padding(end = 16.dp).size(18.dp),
            )
        } else {
            Text(formatTime(item.durationMs), color = NetflixLightGray, fontSize = 12.sp)
            IconButton(onClick = onRemove) {
                Icon(
                    LucideIcons.Close,
                    contentDescription = stringResource(R.string.music_player_remove),
                    tint = NetflixLightGray,
                    modifier = Modifier.size(18.dp),
                )
            }
        }
    }
}
