package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.animation.core.EaseInOut
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.StartOffset
import androidx.compose.animation.core.StartOffsetType
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.ReadOnlyComposable
import androidx.compose.runtime.State
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicQuality
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.MusicAccent
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.MusicFill
import com.velox.app.ui.theme.MusicFillStrong
import com.velox.app.ui.theme.TextSecondary

// The small pieces the music screens share, after designs/music-screen.

// Tablets and landscape screens get the wide layout.
@Composable
@ReadOnlyComposable
fun isWideLayout(): Boolean = LocalConfiguration.current.screenWidthDp >= MusicDimens.WIDE_MIN_WIDTH

// The side margin of the music screens.
@Composable
@ReadOnlyComposable
fun musicGutter(): Dp = if (isWideLayout()) MusicDimens.GutterWide else MusicDimens.Gutter

fun trackQuality(codec: String, bitDepth: Int, sampleRate: Int): MusicQuality? = when {
    isHiRes(codec, bitDepth, sampleRate) -> MusicQuality.HiRes
    isLossless(codec) -> MusicQuality.Lossless
    else -> null
}

// "Hi-Res" or "Lossless"; nothing for lossy music.
@Composable
fun QualityBadge(quality: MusicQuality?, modifier: Modifier = Modifier, background: Color = MusicFillStrong) {
    if (quality == null) return
    Text(
        text = stringResource(if (quality == MusicQuality.HiRes) R.string.music_quality_hires else R.string.music_quality_lossless),
        color = Color.White,
        fontSize = 10.sp,
        lineHeight = 16.sp,
        fontWeight = FontWeight.Bold,
        maxLines = 1,
        modifier = modifier
            .clip(RoundedCornerShape(4.dp))
            .background(background)
            .padding(horizontal = 5.dp, vertical = 1.dp),
    )
}

// Bars bouncing next to what is playing; they stand still while paused.
@Composable
fun EqBars(playing: Boolean, modifier: Modifier = Modifier) {
    val bars: List<State<Float>> = if (playing) {
        val transition = rememberInfiniteTransition(label = "eq")
        EQ_BAR_OFFSETS.map { offset ->
            transition.animateFloat(
                initialValue = 0.2f,
                targetValue = 1f,
                animationSpec = infiniteRepeatable(
                    animation = tween(EQ_BAR_MS, easing = EaseInOut),
                    repeatMode = RepeatMode.Reverse,
                    initialStartOffset = StartOffset(offset, StartOffsetType.FastForward),
                ),
                label = "bar",
            )
        }
    } else {
        EQ_BAR_PAUSED.map { remember { mutableFloatStateOf(it) } }
    }
    Canvas(modifier = modifier.size(14.dp)) {
        val gap = 2.dp.toPx()
        val width = (size.width - gap * 2) / 3
        bars.forEachIndexed { i, bar ->
            val height = size.height * bar.value
            drawRoundRect(
                color = MusicAccent,
                topLeft = Offset(i * (width + gap), size.height - height),
                size = Size(width, height),
                cornerRadius = CornerRadius(1.dp.toPx()),
            )
        }
    }
}

private const val EQ_BAR_MS = 900
private val EQ_BAR_OFFSETS = listOf(0, 450, 200)
private val EQ_BAR_PAUSED = listOf(0.45f, 1f, 0.7f)

// A filter chip: white when selected (.chip).
@Composable
fun MusicChip(label: String, selected: Boolean, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Box(
        modifier = modifier
            .height(34.dp)
            .clip(CircleShape)
            .background(if (selected) Color.White else MusicFill)
            .selectable(selected = selected, role = Role.Tab, onClick = onClick)
            .padding(horizontal = 16.dp),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            text = label,
            color = if (selected) Color.Black else Color.White,
            fontSize = 14.sp,
            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Medium,
            maxLines = 1,
        )
    }
}

// Two to four options in a pill, the chosen one white (.seg).
@Composable
fun <T> Segmented(
    options: List<Pair<T, String>>,
    selected: T,
    onSelect: (T) -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
) {
    Row(modifier = modifier.clip(CircleShape).background(MusicFill).padding(3.dp)) {
        options.forEach { (value, label) ->
            val on = value == selected
            Box(
                modifier = Modifier
                    .height(28.dp)
                    .clip(CircleShape)
                    .background(if (on) Color.White else Color.Transparent)
                    .selectable(selected = on, enabled = enabled, role = Role.RadioButton) { onSelect(value) }
                    .padding(horizontal = 12.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    text = label,
                    color = if (on) Color.Black else TextSecondary,
                    fontSize = 12.sp,
                    fontWeight = FontWeight.SemiBold,
                    maxLines = 1,
                )
            }
        }
    }
}

// The sort order as a small button that opens the choices (.sort-btn).
@Composable
fun <T> SortButton(options: List<Pair<T, String>>, selected: T, onSelect: (T) -> Unit, modifier: Modifier = Modifier) {
    var open by remember { mutableStateOf(false) }
    val sortLabel = stringResource(R.string.music_sort)
    Box(modifier = modifier) {
        Row(
            modifier = Modifier
                .height(36.dp)
                .clip(RoundedCornerShape(6.dp))
                .clickable(onClickLabel = sortLabel) { open = true }
                .padding(horizontal = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Icon(LucideIcons.Sort, contentDescription = sortLabel, tint = Color.White, modifier = Modifier.size(16.dp))
            Text(
                text = options.firstOrNull { it.first == selected }?.second.orEmpty(),
                color = Color.White,
                fontSize = 13.sp,
                fontWeight = FontWeight.SemiBold,
                maxLines = 1,
            )
        }
        DropdownMenu(expanded = open, onDismissRequest = { open = false }) {
            options.forEach { (value, label) ->
                DropdownMenuItem(
                    text = { Text(label) },
                    onClick = {
                        open = false
                        onSelect(value)
                    },
                    trailingIcon = if (value == selected) {
                        { Icon(LucideIcons.Check, contentDescription = null) }
                    } else {
                        null
                    },
                )
            }
        }
    }
}

// A small rounded button with an icon (.pill-btn).
@Composable
fun PillButton(
    text: String,
    icon: ImageVector?,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    enabled: Boolean = true,
) {
    Row(
        modifier = modifier
            .height(32.dp)
            .clip(CircleShape)
            .background(MusicFill)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        val color = if (enabled) Color.White else TextSecondary
        icon?.let { Icon(it, contentDescription = null, tint = color, modifier = Modifier.size(16.dp)) }
        Text(text, color = color, fontSize = 13.sp, fontWeight = FontWeight.SemiBold, maxLines = 1)
    }
}

// The red round play/pause button (.play-fab).
@Composable
fun PlayFab(
    playing: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    size: Dp = 56.dp,
    iconSize: Dp = 24.dp,
    enabled: Boolean = true,
) {
    Box(
        modifier = modifier
            .size(size)
            .shadow(8.dp, CircleShape)
            .clip(CircleShape)
            .background(MusicAccent)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(
            imageVector = if (playing) LucideIcons.Pause else LucideIcons.PlayArrow,
            contentDescription = stringResource(if (playing) R.string.music_player_pause else R.string.music_action_play),
            tint = Color.White,
            modifier = Modifier.size(iconSize),
        )
    }
}

// A round icon button of the design's size (.icon-btn: 40dp).
@Composable
fun MusicIconButton(
    icon: ImageVector,
    contentDescription: String?,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    size: Dp = 40.dp,
    iconSize: Dp = 24.dp,
    tint: Color = Color.White,
    enabled: Boolean = true,
) {
    Box(
        modifier = modifier
            .size(size)
            .clip(CircleShape)
            .clickable(enabled = enabled, role = Role.Button, onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, contentDescription = contentDescription, tint = tint, modifier = Modifier.size(iconSize))
    }
}

// A section title with a "See all" link (.sec-head).
@Composable
fun SectionHeader(title: String, modifier: Modifier = Modifier, onSeeAll: (() -> Unit)? = null) {
    Row(
        modifier = modifier
            .fillMaxWidth()
            .padding(start = musicGutter(), end = musicGutter(), bottom = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Text(
            text = title,
            color = Color.White,
            fontSize = 22.sp,
            lineHeight = 28.sp,
            fontWeight = FontWeight.ExtraBold,
            letterSpacing = (-0.44).sp,
            modifier = Modifier.weight(1f),
        )
        if (onSeeAll != null) {
            Text(
                text = stringResource(R.string.music_see_all),
                color = TextSecondary,
                fontSize = 13.sp,
                fontWeight = FontWeight.Bold,
                maxLines = 1,
                modifier = Modifier.clip(RoundedCornerShape(4.dp)).clickable(role = Role.Button, onClick = onSeeAll),
            )
        }
    }
}
