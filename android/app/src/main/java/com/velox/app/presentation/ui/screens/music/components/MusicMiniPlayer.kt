package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.playback.music.MusicPlayerState
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.MusicAccent
import com.velox.app.ui.theme.MusicDimens

// The bar above the tab bar while music plays (.mini), in the colour of the
// cover; tapping it opens the player. progress is read only when drawn.
@Composable
fun MusicMiniPlayer(
    state: MusicPlayerState,
    progress: () -> Float,
    onOpen: () -> Unit,
    onTogglePlay: () -> Unit,
    onPrevious: () -> Unit,
    onNext: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val current = state.current ?: return
    val wide = isWideLayout()
    val height = if (wide) MusicDimens.MiniPlayerWide else MusicDimens.MiniPlayer
    val background by animateColorAsState(miniPlayerColor(coverColor(current.blurhash)), tween(600), label = "mini")
    val shape = RoundedCornerShape(8.dp)
    Box(
        modifier = modifier
            .fillMaxWidth()
            .padding(start = if (wide) 12.dp else 8.dp, end = if (wide) 12.dp else 8.dp, bottom = if (wide) 10.dp else 8.dp)
            .height(height)
            .shadow(12.dp, shape)
            .clip(shape)
            .background(background)
            .clickable(onClickLabel = stringResource(R.string.music_player_open), onClick = onOpen),
    ) {
        Row(
            modifier = Modifier.fillMaxHeight().padding(start = 8.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            MusicArtwork(current.artworkUrl, Modifier.size(height - 16.dp), radius = 4.dp)
            Column(modifier = Modifier.weight(1f)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    Text(
                        text = current.title,
                        color = Color.White,
                        fontSize = 14.sp,
                        fontWeight = FontWeight.Bold,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f, fill = false),
                    )
                    QualityBadge(trackQuality(current.codec, current.bitDepth, current.sampleRate))
                }
                Text(
                    text = if (state.failed) stringResource(R.string.music_player_failed) else current.artist,
                    color = if (state.failed) MusicAccent else Color.White.copy(alpha = 0.72f),
                    fontSize = 13.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.padding(top = 1.dp),
                )
            }
            if (wide) {
                MusicIconButton(LucideIcons.SkipPrevious, stringResource(R.string.music_player_previous), onPrevious, size = 44.dp)
            }
            MusicIconButton(
                icon = if (state.isPlaying) LucideIcons.Pause else LucideIcons.PlayArrow,
                contentDescription = stringResource(if (state.isPlaying) R.string.music_player_pause else R.string.music_player_play),
                onClick = onTogglePlay,
                size = 44.dp,
                iconSize = 28.dp,
            )
            MusicIconButton(LucideIcons.SkipNext, stringResource(R.string.music_player_next), onNext, size = 44.dp)
        }
        // The 2dp progress line along the bottom (.mini-progress).
        Box(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .padding(horizontal = 8.dp)
                .fillMaxWidth()
                .height(2.dp)
                .drawBehind {
                    val radius = CornerRadius(size.height / 2)
                    drawRoundRect(Color.White.copy(alpha = 0.22f), cornerRadius = radius)
                    drawRoundRect(Color.White, size = Size(size.width * progress().coerceIn(0f, 1f), size.height), cornerRadius = radius)
                },
        )
    }
}
