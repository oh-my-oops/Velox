package com.velox.app.presentation.ui.screens.music.components

import androidx.annotation.StringRes
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.detectHorizontalDragGestures
import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.LocalTextStyle
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.ProgressBarRangeInfo
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.progressBarRangeInfo
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.setProgress
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicRepeatMode
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.player.formatTime
import com.velox.app.ui.theme.MusicAccent

// The seek bar of the player (.seek): a thin line with a dot, the elapsed
// and total time under it. Until the player knows the duration, the
// library's is shown. Taps and drags seek once let go.
@Composable
fun MusicSeekBar(
    positionMs: Long,
    durationMs: Long,
    fallbackDurationMs: Long,
    onSeek: (Long) -> Unit,
    modifier: Modifier = Modifier,
) {
    // Where the finger is while dragging.
    var dragged by remember { mutableStateOf<Float?>(null) }
    val fraction = dragged ?: if (durationMs > 0) (positionMs.toFloat() / durationMs).coerceIn(0f, 1f) else 0f
    val seek by rememberUpdatedState { at: Float -> if (durationMs > 0) onSeek((at * durationMs).toLong()) }
    val shownMs = dragged?.let { (it * durationMs).toLong() } ?: positionMs
    val position = formatTime(shownMs)
    Column(modifier = modifier) {
        Canvas(
            modifier = Modifier
                .fillMaxWidth()
                .height(28.dp)
                .pointerInput(Unit) {
                    detectTapGestures { seek((it.x / size.width).coerceIn(0f, 1f)) }
                }
                .pointerInput(Unit) {
                    detectHorizontalDragGestures(
                        onDragStart = { dragged = (it.x / size.width).coerceIn(0f, 1f) },
                        onDragEnd = {
                            dragged?.let(seek)
                            dragged = null
                        },
                        onDragCancel = { dragged = null },
                    ) { change, _ ->
                        change.consume()
                        dragged = (change.position.x / size.width).coerceIn(0f, 1f)
                    }
                }
                .semantics {
                    stateDescription = position
                    progressBarRangeInfo = ProgressBarRangeInfo(fraction, 0f..1f)
                    setProgress { value ->
                        seek(value.coerceIn(0f, 1f))
                        true
                    }
                },
        ) {
            val y = size.height / 2
            val x = size.width * fraction
            val track = 4.dp.toPx()
            drawLine(Color.White.copy(alpha = 0.24f), Offset(0f, y), Offset(size.width, y), track, StrokeCap.Round)
            drawLine(Color.White, Offset(0f, y), Offset(x, y), track, StrokeCap.Round)
            drawCircle(Color.Black.copy(alpha = 0.3f), 7.dp.toPx(), Offset(x, y + 2.dp.toPx()))
            drawCircle(Color.White, 6.dp.toPx(), Offset(x, y))
        }
        Row(
            modifier = Modifier.fillMaxWidth().offset(y = (-2).dp),
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            // Digits of one width, so the times don't jiggle.
            val style = LocalTextStyle.current.copy(
                color = Color.White.copy(alpha = 0.7f),
                fontSize = 12.sp,
                lineHeight = 16.sp,
                fontFeatureSettings = "tnum",
            )
            Text(position, style = style)
            Text(formatTime(durationMs.takeIf { it > 0 } ?: fallbackDurationMs), style = style)
        }
    }
}

// Shuffle, previous, the big white play button, next and repeat (.controls).
@Composable
fun MusicPlaybackButtons(
    state: MusicPlayerState,
    onToggleShuffle: () -> Unit,
    onPrevious: () -> Unit,
    onTogglePlay: () -> Unit,
    onNext: () -> Unit,
    onCycleRepeat: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier.widthIn(max = 420.dp).fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        ToggleControl(LucideIcons.Shuffle, R.string.music_player_shuffle, on = state.shuffle, onClick = onToggleShuffle)
        val skip = Modifier.size(48.dp)
        MusicIconButton(LucideIcons.SkipPrevious, stringResource(R.string.music_player_previous), onPrevious, skip, iconSize = 34.dp)
        Box(
            modifier = Modifier
                .size(68.dp)
                .clip(CircleShape)
                .background(Color.White)
                .clickable(role = Role.Button, onClick = onTogglePlay),
            contentAlignment = Alignment.Center,
        ) {
            if (state.isBuffering && state.isPlaying) {
                CircularProgressIndicator(color = Color.Black, strokeWidth = 3.dp, modifier = Modifier.size(28.dp))
            } else {
                Icon(
                    if (state.isPlaying) LucideIcons.Pause else LucideIcons.PlayArrow,
                    contentDescription = stringResource(if (state.isPlaying) R.string.music_player_pause else R.string.music_player_play),
                    tint = Color.Black,
                    modifier = Modifier.size(34.dp),
                )
            }
        }
        MusicIconButton(LucideIcons.SkipNext, stringResource(R.string.music_player_next), onNext, skip, iconSize = 34.dp)
        ToggleControl(
            icon = if (state.repeat == MusicRepeatMode.One) LucideIcons.RepeatOne else LucideIcons.Repeat,
            label = if (state.repeat == MusicRepeatMode.One) R.string.music_player_repeat_one else R.string.music_player_repeat,
            on = state.repeat != MusicRepeatMode.Off,
            onClick = onCycleRepeat,
        )
    }
}

// Shuffle or repeat: red with a dot under it while on (.ctl.on).
@Composable
private fun ToggleControl(icon: ImageVector, @StringRes label: Int, on: Boolean, onClick: () -> Unit) {
    Box(
        modifier = Modifier.size(48.dp).clip(CircleShape).clickable(role = Role.Button, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        val color = if (on) MusicAccent else Color.White.copy(alpha = 0.8f)
        Icon(icon, contentDescription = stringResource(label), tint = color, modifier = Modifier.size(24.dp))
        if (on) {
            Box(
                modifier = Modifier
                    .align(Alignment.BottomCenter)
                    .padding(bottom = 3.dp)
                    .size(4.dp)
                    .clip(CircleShape)
                    .background(color),
            )
        }
    }
}
