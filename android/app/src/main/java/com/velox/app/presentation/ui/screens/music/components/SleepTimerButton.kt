package com.velox.app.presentation.ui.screens.music.components

import android.os.SystemClock
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.playback.music.SleepTimer
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.player.formatTime
import com.velox.app.ui.theme.NetflixRed
import kotlinx.coroutines.delay

private val MINUTES = listOf(15, 30, 45, 60, 90)

// SleepTimerButton sets the sleep timer: stop after some minutes, or at the
// end of the current song. While one is set, it shows the time left.
@Composable
fun SleepTimerButton(
    timer: SleepTimer,
    onStart: (Int) -> Unit,
    onStopAfterTrack: () -> Unit,
    onCancel: () -> Unit,
    modifier: Modifier = Modifier,
) {
    var expanded by remember { mutableStateOf(false) }
    val leftMs by produceState(0L, timer) {
        if (timer !is SleepTimer.At) return@produceState
        while (true) {
            value = (timer.endsAtMs - SystemClock.elapsedRealtime()).coerceAtLeast(0)
            delay(1_000)
        }
    }
    val active = timer != SleepTimer.Off
    Box(modifier = modifier) {
        // The design's .sleep: a pill of text, white while a timer runs.
        val color = if (active) Color.White else Color.White.copy(alpha = 0.72f)
        Row(
            modifier = Modifier
                .height(32.dp)
                .clip(CircleShape)
                .clickable(onClickLabel = stringResource(R.string.music_sleep_timer)) { expanded = true }
                .padding(horizontal = 10.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Icon(LucideIcons.Schedule, contentDescription = null, tint = color, modifier = Modifier.size(16.dp))
            Text(
                text = when (timer) {
                    is SleepTimer.At -> formatTime(leftMs)
                    SleepTimer.EndOfTrack -> stringResource(R.string.music_sleep_end_of_track)
                    SleepTimer.Off -> stringResource(R.string.music_sleep_timer)
                },
                color = color,
                fontSize = 13.sp,
                maxLines = 1,
            )
        }
        DropdownMenu(expanded = expanded, onDismissRequest = { expanded = false }) {
            MINUTES.forEach { minutes ->
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.music_sleep_minutes, minutes)) },
                    onClick = {
                        expanded = false
                        onStart(minutes)
                    },
                )
            }
            DropdownMenuItem(
                text = { Text(stringResource(R.string.music_sleep_end_of_track)) },
                onClick = {
                    expanded = false
                    onStopAfterTrack()
                },
            )
            if (active) {
                HorizontalDivider()
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.music_sleep_off), color = NetflixRed) },
                    onClick = {
                        expanded = false
                        onCancel()
                    },
                )
            }
        }
    }
}
