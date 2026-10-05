package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.playback.music.MusicRepeatMode
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.player.PlayerSeekBar
import com.velox.app.presentation.ui.components.player.formatTime
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// The seek bar with the elapsed and total time under it. Until the player
// knows the duration, the library's is shown.
@Composable
fun MusicSeekBar(
    positionMs: Long,
    durationMs: Long,
    fallbackDurationMs: Long,
    onSeek: (Long) -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(modifier = modifier) {
        PlayerSeekBar(currentPosition = positionMs, duration = durationMs, onSeek = onSeek)
        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
            Text(formatTime(positionMs), color = NetflixLightGray, fontSize = 12.sp)
            Text(formatTime(durationMs.takeIf { it > 0 } ?: fallbackDurationMs), color = NetflixLightGray, fontSize = 12.sp)
        }
    }
}

@Composable
fun MusicPlaybackButtons(
    state: MusicPlayerState,
    onToggleShuffle: () -> Unit,
    onPrevious: () -> Unit,
    onTogglePlay: () -> Unit,
    onNext: () -> Unit,
    onCycleRepeat: () -> Unit,
) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceEvenly,
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconButton(onClick = onToggleShuffle) {
            Icon(
                LucideIcons.Shuffle,
                contentDescription = stringResource(R.string.music_player_shuffle),
                tint = if (state.shuffle) NetflixRed else NetflixLightGray,
            )
        }
        IconButton(onClick = onPrevious, modifier = Modifier.size(56.dp)) {
            Icon(
                LucideIcons.SkipPrevious,
                contentDescription = stringResource(R.string.music_player_previous),
                tint = NetflixWhite,
                modifier = Modifier.size(36.dp),
            )
        }
        Box(
            modifier = Modifier.size(64.dp).clip(CircleShape).background(NetflixWhite).clickable(onClick = onTogglePlay),
            contentAlignment = Alignment.Center,
        ) {
            if (state.isBuffering && state.isPlaying) {
                CircularProgressIndicator(color = Color.Black, strokeWidth = 3.dp, modifier = Modifier.size(28.dp))
            } else {
                Icon(
                    if (state.isPlaying) LucideIcons.Pause else LucideIcons.PlayArrow,
                    contentDescription = stringResource(if (state.isPlaying) R.string.music_player_pause else R.string.music_player_play),
                    tint = Color.Black,
                    modifier = Modifier.size(36.dp),
                )
            }
        }
        IconButton(onClick = onNext, modifier = Modifier.size(56.dp)) {
            Icon(
                LucideIcons.SkipNext,
                contentDescription = stringResource(R.string.music_player_next),
                tint = NetflixWhite,
                modifier = Modifier.size(36.dp),
            )
        }
        IconButton(onClick = onCycleRepeat) {
            Icon(
                if (state.repeat == MusicRepeatMode.One) LucideIcons.RepeatOne else LucideIcons.Repeat,
                contentDescription = stringResource(
                    if (state.repeat == MusicRepeatMode.One) R.string.music_player_repeat_one else R.string.music_player_repeat,
                ),
                tint = if (state.repeat != MusicRepeatMode.Off) NetflixRed else NetflixLightGray,
            )
        }
    }
}

// The bar above the tab bar while music plays; tapping it opens the player.
@Composable
fun MusicMiniPlayer(
    state: MusicPlayerState,
    progress: Float,
    onOpen: () -> Unit,
    onTogglePlay: () -> Unit,
    onNext: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val current = state.current ?: return
    val shape = RoundedCornerShape(8.dp)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .padding(horizontal = 8.dp, vertical = 6.dp)
            .shadow(8.dp, shape)
            .clip(shape)
            .background(NetflixGray)
            .clickable(onClickLabel = stringResource(R.string.music_player_open), onClick = onOpen),
    ) {
        Row(
            modifier = Modifier.padding(start = 8.dp, top = 8.dp, bottom = 8.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            MusicArtwork(current.artworkUrl, Modifier.size(40.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = current.title,
                    color = NetflixWhite,
                    fontSize = 14.sp,
                    fontWeight = FontWeight.Medium,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    text = if (state.failed) stringResource(R.string.music_player_failed) else current.artist,
                    color = if (state.failed) NetflixRed else NetflixLightGray,
                    fontSize = 12.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            IconButton(onClick = onTogglePlay) {
                Icon(
                    if (state.isPlaying) LucideIcons.Pause else LucideIcons.PlayArrow,
                    contentDescription = stringResource(if (state.isPlaying) R.string.music_player_pause else R.string.music_player_play),
                    tint = NetflixWhite,
                )
            }
            IconButton(onClick = onNext) {
                Icon(LucideIcons.SkipNext, contentDescription = stringResource(R.string.music_player_next), tint = NetflixWhite)
            }
        }
        Box(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .padding(horizontal = 8.dp)
                .fillMaxWidth()
                .height(2.dp)
                .background(NetflixWhite.copy(alpha = 0.1f)),
        ) {
            Box(modifier = Modifier.fillMaxWidth(progress.coerceIn(0f, 1f)).fillMaxHeight().background(NetflixWhite))
        }
    }
}
