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
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicLyrics
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicQueueItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.music.LyricsState
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.TextMuted
import com.velox.app.ui.theme.TextSecondary

// Lines show up a little early: the eye reads ahead of the singer.
private const val LYRICS_LEAD_SECONDS = 0.3

// The line being sung sits this far down the card.
private const val LYRICS_LINE_AT = 0.32f

// Rendering thousands of queue rows would only slow the panel down.
private const val QUEUE_SHOWN = 200

// A track's lyrics (.lyrics). Synced lyrics follow the playback, keeping the
// line being sung a third of the way down; tapping a line seeks to it.
@Composable
fun LyricsView(
    lyrics: LyricsState,
    positionMs: Long,
    onSeek: (Long) -> Unit,
    onRetry: () -> Unit,
    modifier: Modifier = Modifier,
) {
    when (lyrics) {
        LyricsState.Loading -> Box(modifier = modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
            CircularProgressIndicator(color = TextSecondary, modifier = Modifier.size(24.dp))
        }
        LyricsState.None -> PanelMessage(stringResource(R.string.music_player_no_lyrics), modifier)
        is LyricsState.Failed -> PanelMessage(lyrics.message, modifier) {
            TextButton(onClick = onRetry) {
                Text(stringResource(R.string.music_retry), color = Color.White, fontWeight = FontWeight.SemiBold)
            }
        }
        is LyricsState.Ready -> LyricsLines(lyrics.lyrics, positionMs, onSeek, modifier)
    }
}

// A line of grey text in the middle of a panel (.panel-empty).
@Composable
private fun PanelMessage(text: String, modifier: Modifier, action: @Composable () -> Unit = {}) {
    Column(
        modifier = modifier.fillMaxSize().padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Text(text, color = TextSecondary, fontSize = 14.sp, textAlign = TextAlign.Center)
        action()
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
    FollowLine(listState, active)

    // 22sp on a phone, up to 28sp on a tablet.
    val size = (LocalConfiguration.current.screenWidthDp * 0.023f).coerceIn(22f, 28f)
    BoxWithConstraints(modifier = modifier.fillMaxSize()) {
        // Room under the last line, so it can come up to its place too.
        LazyColumn(
            state = listState,
            modifier = Modifier.fillMaxSize().fadeEdges(),
            contentPadding = PaddingValues(start = 32.dp, end = 32.dp, top = 32.dp, bottom = maxHeight * 0.4f),
        ) {
            if (lyrics.synced) {
                itemsIndexed(lines) { i, line ->
                    SyncedLine(line.text, i - active, size) { onSeek((line.timeSeconds * 1000).toLong()) }
                }
            } else {
                items(lines) { line ->
                    if (line.text.isEmpty()) {
                        Spacer(modifier = Modifier.height(20.dp))
                    } else {
                        Text(
                            text = line.text,
                            color = Color.White,
                            fontSize = 18.sp,
                            lineHeight = 26.sp,
                            fontWeight = FontWeight.Bold,
                            modifier = Modifier.padding(vertical = 2.dp),
                        )
                    }
                }
            }
            if (lyrics.source == "lrclib") {
                item {
                    Text(
                        text = stringResource(R.string.music_player_lyrics_from),
                        color = Color.White.copy(alpha = 0.7f),
                        fontSize = 12.sp,
                        fontWeight = FontWeight.SemiBold,
                        modifier = Modifier.padding(top = 28.dp),
                    )
                }
            }
        }
    }
}

// Keeps the line being sung a third of the way down the card.
@Composable
private fun FollowLine(listState: LazyListState, active: Int) {
    LaunchedEffect(active) {
        if (active < 0) return@LaunchedEffect
        var line = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.index == active }
        if (line == null) {
            listState.scrollToItem(active)
            line = listState.layoutInfo.visibleItemsInfo.firstOrNull { it.index == active } ?: return@LaunchedEffect
        }
        val layout = listState.layoutInfo
        val target = layout.viewportStartOffset + (layout.viewportEndOffset - layout.viewportStartOffset) * LYRICS_LINE_AT
        listState.animateScrollBy(line.offset - target)
    }
}

// A synced line: white once sung, dark while still to come, as Spotify
// does; from is its place after the line being sung (0 for that line).
@Composable
private fun SyncedLine(text: String, from: Int, size: Float, onClick: () -> Unit) {
    val color by animateColorAsState(
        targetValue = when {
            from == 0 -> Color.White
            from < 0 -> Color.White.copy(alpha = 0.62f)
            else -> Color.Black.copy(alpha = 0.55f)
        },
        animationSpec = tween(350),
        label = "lyric",
    )
    Text(
        text = text.ifEmpty { "♪" },
        color = color,
        fontSize = size.sp,
        lineHeight = (size * 1.28f).sp,
        fontWeight = FontWeight.ExtraBold,
        letterSpacing = (-0.015f * size).sp,
        modifier = Modifier.fillMaxWidth().clickable(onClick = onClick).padding(vertical = 6.dp),
    )
}

// Lines fade out at the top and bottom edges of the card.
private fun Modifier.fadeEdges(): Modifier = graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }
    .drawWithContent {
        drawContent()
        drawRect(
            Brush.verticalGradient(0f to Color.Transparent, 0.08f to Color.Black, 0.88f to Color.Black, 1f to Color.Transparent),
            blendMode = BlendMode.DstIn,
        )
    }

// The current track and what plays after it (.queue); tap to jump, × to
// remove.
@Composable
fun QueueView(state: MusicPlayerState, onJump: (Int) -> Unit, onRemove: (Int) -> Unit, modifier: Modifier = Modifier) {
    val upNext = state.upNext
    val shown = upNext.take(QUEUE_SHOWN)
    LazyColumn(
        modifier = modifier.fillMaxSize(),
        contentPadding = PaddingValues(start = 20.dp, end = 12.dp, top = 20.dp, bottom = 20.dp),
    ) {
        state.current?.let { current ->
            item(key = "now-label") { QueueHeading(stringResource(R.string.music_player_now_playing)) }
            item(key = "now") {
                val mark = if (state.isPlaying) PlayMark.Playing else PlayMark.Paused
                QueueRow(current, mark, onClick = null, onRemove = null, modifier = Modifier.padding(bottom = 18.dp))
            }
        }
        item(key = "next-label") { QueueHeading(stringResource(R.string.music_player_queue)) }
        if (shown.isEmpty()) {
            item(key = "empty") {
                Text(stringResource(R.string.music_player_queue_empty), color = TextSecondary, fontSize = 14.sp)
            }
        }
        items(shown, key = { "queue-$it" }) { index ->
            QueueRow(state.queue[index], PlayMark.None, onClick = { onJump(index) }, onRemove = { onRemove(index) })
        }
        if (upNext.size > shown.size) {
            item(key = "more") {
                Text(
                    stringResource(R.string.music_player_more_in_queue, upNext.size - shown.size),
                    color = TextMuted,
                    fontSize = 13.sp,
                    modifier = Modifier.padding(top = 8.dp, bottom = 4.dp),
                )
            }
        }
    }
}

@Composable
private fun QueueHeading(text: String) {
    Text(
        text = text,
        color = Color.White,
        fontSize = 16.sp,
        fontWeight = FontWeight.Bold,
        modifier = Modifier.padding(top = 4.dp, end = 8.dp, bottom = 10.dp),
    )
}

@Composable
private fun QueueRow(item: MusicQueueItem, mark: PlayMark, onClick: (() -> Unit)?, onRemove: (() -> Unit)?, modifier: Modifier = Modifier) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .heightIn(min = 56.dp)
            .clip(RoundedCornerShape(MusicDimens.RowRadius))
            .then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        MusicArtwork(item.artworkUrl, Modifier.size(44.dp), radius = 4.dp)
        TrackTitles(item.title, item.artist, mark, Modifier.weight(1f), bars = true)
        if (onRemove != null) {
            MusicIconButton(
                icon = LucideIcons.Close,
                contentDescription = stringResource(R.string.music_player_remove),
                onClick = onRemove,
                iconSize = 20.dp,
                tint = TextSecondary,
            )
        }
    }
}
