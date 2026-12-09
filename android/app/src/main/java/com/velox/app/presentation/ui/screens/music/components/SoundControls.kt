package com.velox.app.presentation.ui.screens.music.components

import androidx.annotation.StringRes
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.toggleable
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderState
import androidx.compose.material3.Text
import androidx.compose.material3.minimumInteractiveComponentSize
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.ui.theme.MusicAccent
import com.velox.app.ui.theme.MusicFill
import com.velox.app.ui.theme.TextSecondary

// The controls of the sound panel, after the design's .sound cards.

// A card of settings: title, a grey hint, then its controls (.sound-card).
// trailing sits at the end of the title, e.g. the equalizer's switch.
@Composable
fun SoundCard(
    @StringRes title: Int,
    @StringRes hint: Int?,
    trailing: (@Composable () -> Unit)? = null,
    content: @Composable ColumnScope.() -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(10.dp))
            .background(MusicFill)
            .padding(16.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(
                text = stringResource(title),
                color = Color.White,
                fontSize = 15.sp,
                fontWeight = FontWeight.Bold,
                modifier = Modifier.weight(1f),
            )
            trailing?.invoke()
        }
        hint?.let { SoundHint(stringResource(it), Modifier.padding(top = 4.dp)) }
        Column(
            modifier = Modifier.padding(top = 12.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
            content = content,
        )
    }
}

// Small grey text: hints and notes.
@Composable
fun SoundHint(text: String, modifier: Modifier = Modifier) {
    Text(text, color = TextSecondary, fontSize = 12.sp, lineHeight = 18.sp, modifier = modifier)
}

// A label, then its control (.sound-line). Faded while disabled.
@Composable
fun SoundLine(label: String, modifier: Modifier = Modifier, enabled: Boolean = true, control: @Composable RowScope.() -> Unit) {
    Row(
        modifier = modifier.fillMaxWidth().alpha(if (enabled) 1f else 0.4f),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(label, color = Color.White, fontSize = 13.sp)
        control()
    }
}

// A thin white slider (.slider): a 4dp line and a 12dp dot.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MusicSlider(
    value: Float,
    onValueChange: (Float) -> Unit,
    valueRange: ClosedFloatingPointRange<Float>,
    steps: Int,
    modifier: Modifier = Modifier,
    onValueChangeFinished: (() -> Unit)? = null,
    enabled: Boolean = true,
) {
    // Material3 1.5 takes custom thumbs and tracks only with a SliderState.
    val state = remember(steps, valueRange) { SliderState(value, steps, valueRange) }
    state.value = value
    Slider(
        state = state,
        onValueChange = onValueChange,
        modifier = modifier,
        enabled = enabled,
        onValueChangeFinished = onValueChangeFinished,
        thumb = { Box(modifier = Modifier.size(12.dp).shadow(2.dp, CircleShape).background(Color.White, CircleShape)) },
        track = { state -> SliderLine(state) },
    )
}

@OptIn(ExperimentalMaterial3Api::class)
@Composable
private fun SliderLine(state: SliderState) {
    Box(
        modifier = Modifier.fillMaxWidth().height(4.dp).drawBehind {
            val range = state.trackRange
            val fraction = ((state.value - range.start) / (range.endInclusive - range.start)).coerceIn(0f, 1f)
            val radius = CornerRadius(size.height / 2)
            drawRoundRect(Color.White.copy(alpha = 0.2f), cornerRadius = radius)
            drawRoundRect(Color.White, size = Size(size.width * fraction, size.height), cornerRadius = radius)
        },
    )
}

// An on/off switch, red while on (.switch). TalkBack reads its label.
@Composable
fun MusicSwitch(checked: Boolean, onCheckedChange: (Boolean) -> Unit, label: String, enabled: Boolean = true) {
    val track by animateColorAsState(if (checked) MusicAccent else Color.White.copy(alpha = 0.25f), label = "switch")
    val thumb by animateDpAsState(if (checked) 16.dp else 0.dp, label = "thumb")
    Box(
        modifier = Modifier
            .minimumInteractiveComponentSize()
            .toggleable(value = checked, enabled = enabled, role = Role.Switch, onValueChange = onCheckedChange)
            .semantics { contentDescription = label },
        contentAlignment = Alignment.Center,
    ) {
        Box(modifier = Modifier.width(40.dp).height(24.dp).clip(CircleShape).background(track).padding(3.dp)) {
            Box(modifier = Modifier.offset { IntOffset(thumb.roundToPx(), 0) }.size(18.dp).background(Color.White, CircleShape))
        }
    }
}
