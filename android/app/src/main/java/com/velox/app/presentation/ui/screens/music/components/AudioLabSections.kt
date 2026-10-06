package com.velox.app.presentation.ui.screens.music.components

import androidx.annotation.StringRes
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.rememberScrollState
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.alpha
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.model.music.CrossfeedLevel
import com.velox.app.domain.model.music.EqMode
import com.velox.app.domain.model.music.Equalizer
import com.velox.app.playback.music.AudioOutput
import com.velox.app.presentation.viewmodel.music.AudioLabActions
import com.velox.app.presentation.viewmodel.music.HeadphoneSearch
import com.velox.app.ui.theme.TextSecondary
import kotlin.math.abs
import kotlin.math.roundToInt

// The Audio Lab of the sound panel: equalizer, crossfeed and channels, kept
// apart for each output (speaker, wired, each USB or Bluetooth device).
@Composable
fun AudioLabSections(output: AudioOutput, lab: AudioLab, search: HeadphoneSearch, actions: AudioLabActions) {
    SoundHint(stringResource(R.string.music_lab_for, outputName(output)))
    EqualizerCard(lab, search, actions)
    CrossfeedCard(lab.crossfeed) { level -> actions.update { it.copy(crossfeed = level) } }
    ChannelsCard(lab, actions)
}

@Composable
private fun EqualizerCard(lab: AudioLab, search: HeadphoneSearch, actions: AudioLabActions) {
    val eq = remember(lab.eqMode, lab.bands, lab.headphone) { lab.eqSettings() }
    SoundCard(
        title = R.string.music_eq_title,
        hint = R.string.music_eq_hint,
        trailing = { MusicSwitch(lab.eq, { on -> actions.update { it.copy(eq = on) } }, stringResource(R.string.music_eq_title)) },
    ) {
        Column(
            modifier = Modifier.alpha(if (lab.eq) 1f else 0.4f),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                Segmented(
                    options = EqMode.entries.map { it to stringResource(it.label()) },
                    selected = lab.eqMode,
                    onSelect = { mode -> actions.update { it.copy(eqMode = mode) } },
                    enabled = lab.eq,
                )
                if (eq.preampDb < 0) SoundHint(stringResource(R.string.music_eq_preamp, formatDb(eq.preampDb)))
            }
            EqCurve(eq.filters)
            if (lab.eqMode == EqMode.Bands) {
                EqBands(lab.bands, enabled = lab.eq) { band, db ->
                    actions.update { it.copy(bands = it.bands.mapIndexed { i, gain -> if (i == band) db else gain }) }
                }
                LabButton(R.string.music_eq_reset, enabled = lab.eq) { actions.update { it.copy(bands = Equalizer.FLAT) } }
            } else {
                HeadphonePicker(lab, search, actions)
            }
        }
    }
}

@Composable
private fun CrossfeedCard(level: CrossfeedLevel, onLevel: (CrossfeedLevel) -> Unit) {
    SoundCard(R.string.music_crossfeed_title, R.string.music_crossfeed_hint) {
        Segmented(
            options = CrossfeedLevel.entries.map { it to stringResource(it.label()) },
            selected = level,
            onSelect = onLevel,
            modifier = Modifier.horizontalScroll(rememberScrollState()),
        )
    }
}

@Composable
private fun ChannelsCard(lab: AudioLab, actions: AudioLabActions) {
    SoundCard(R.string.music_channels_title, hint = null) {
        SoundLine(stringResource(R.string.music_channels_balance)) {
            Spacer(Modifier.weight(1f))
            Text(balanceLabel(lab.balance), color = TextSecondary, fontSize = 13.sp)
        }
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Text(stringResource(R.string.music_channels_left_short), color = TextSecondary, fontSize = 12.sp)
            MusicSlider(
                value = lab.balance,
                onValueChange = { value -> actions.update { it.copy(balance = (value * 20).roundToInt() / 20f) } },
                valueRange = -1f..1f,
                steps = 39,
                modifier = Modifier.weight(1f),
            )
            Text(stringResource(R.string.music_channels_right_short), color = TextSecondary, fontSize = 12.sp)
        }
        SoundLine(stringResource(R.string.music_channels_mono)) {
            Spacer(Modifier.weight(1f))
            MusicSwitch(lab.mono, { on -> actions.update { it.copy(mono = on) } }, stringResource(R.string.music_channels_mono))
        }
        SoundHint(stringResource(R.string.music_channels_mono_hint))
    }
}

// "Center", "Left 30%", "Right 100%".
@Composable
fun balanceLabel(balance: Float): String {
    val pct = (abs(balance) * 100).roundToInt()
    return when {
        pct == 0 -> stringResource(R.string.music_channels_center)
        balance < 0 -> stringResource(R.string.music_channels_left, pct)
        else -> stringResource(R.string.music_channels_right, pct)
    }
}

@StringRes
private fun EqMode.label(): Int = when (this) {
    EqMode.Bands -> R.string.music_eq_bands
    EqMode.Headphone -> R.string.music_eq_headphone
}

@StringRes
fun CrossfeedLevel.label(): Int = when (this) {
    CrossfeedLevel.Off -> R.string.music_crossfeed_off
    CrossfeedLevel.Light -> R.string.music_crossfeed_light
    CrossfeedLevel.Medium -> R.string.music_crossfeed_medium
    CrossfeedLevel.Strong -> R.string.music_crossfeed_strong
}

@Composable
fun LabButton(@StringRes text: Int, enabled: Boolean, onClick: () -> Unit) {
    PillButton(stringResource(text), icon = null, onClick = onClick, enabled = enabled)
}
