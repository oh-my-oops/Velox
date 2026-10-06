package com.velox.app.presentation.ui.screens.music.components

import androidx.annotation.StringRes
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.AppliedGain
import com.velox.app.domain.model.music.AudioSettings
import com.velox.app.domain.model.music.ReplayGainMode
import kotlin.math.roundToInt

// AudioPanel holds the sound settings of this device: ReplayGain, crossfade,
// then the Audio Lab of the output playing (.sound).
@Composable
fun AudioPanel(
    settings: AudioSettings,
    applied: AppliedGain?,
    onReplayGain: (ReplayGainMode) -> Unit,
    onPreamp: (Float) -> Unit,
    onPreventClipping: (Boolean) -> Unit,
    onCrossfade: (Int) -> Unit,
    audioLab: @Composable () -> Unit,
) {
    Column(
        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(20.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        ReplayGainCard(settings, applied, onReplayGain, onPreamp, onPreventClipping)
        CrossfadeCard(settings.crossfadeSeconds, onCrossfade)
        audioLab()
    }
}

@Composable
private fun ReplayGainCard(
    settings: AudioSettings,
    applied: AppliedGain?,
    onReplayGain: (ReplayGainMode) -> Unit,
    onPreamp: (Float) -> Unit,
    onPreventClipping: (Boolean) -> Unit,
) {
    val on = settings.replayGain != ReplayGainMode.Off
    SoundCard(R.string.music_audio_replay_gain, R.string.music_audio_replay_gain_hint) {
        Segmented(
            options = ReplayGainMode.entries.map { it to stringResource(it.label()) },
            selected = settings.replayGain,
            onSelect = onReplayGain,
            modifier = Modifier.horizontalScroll(rememberScrollState()),
        )
        if (settings.replayGain == ReplayGainMode.Auto) SoundHint(stringResource(R.string.music_audio_rg_auto_hint))
        if (on) {
            SoundHint(
                applied?.let {
                    stringResource(R.string.music_audio_rg_current, formatDb(it.db), stringResource(it.sourceLabel()))
                } ?: stringResource(R.string.music_audio_rg_no_data),
            )
        }
        // Saved once the slider is let go, not on every step of a drag.
        var preamp by remember(settings.preampDb) { mutableFloatStateOf(settings.preampDb) }
        SoundLine(stringResource(R.string.music_audio_preamp), enabled = on) {
            MusicSlider(
                value = preamp,
                onValueChange = { preamp = it },
                onValueChangeFinished = { onPreamp(preamp) },
                valueRange = -15f..15f,
                steps = 59,
                enabled = on,
                modifier = Modifier.weight(1f),
            )
            SoundValue(formatDb(preamp))
        }
        SoundLine(stringResource(R.string.music_audio_prevent_clipping), enabled = on) {
            Spacer(Modifier.weight(1f))
            MusicSwitch(settings.preventClipping, onPreventClipping, stringResource(R.string.music_audio_prevent_clipping), enabled = on)
        }
    }
}

@Composable
private fun CrossfadeCard(seconds: Int, onChange: (Int) -> Unit) {
    SoundCard(R.string.music_crossfade_title, R.string.music_crossfade_hint) {
        // Saved once the slider is let go.
        var value by remember(seconds) { mutableIntStateOf(seconds) }
        SoundLine(stringResource(R.string.music_crossfade_length)) {
            MusicSlider(
                value = value.toFloat(),
                onValueChange = { value = it.roundToInt() },
                onValueChangeFinished = { onChange(value) },
                valueRange = 0f..MAX_CROSSFADE_SECONDS.toFloat(),
                steps = MAX_CROSSFADE_SECONDS - 1,
                modifier = Modifier.weight(1f),
            )
            SoundValue(
                if (value == 0) stringResource(R.string.music_crossfade_off) else stringResource(R.string.music_crossfade_seconds, value),
            )
        }
    }
}

// The value at the end of a slider's line: "+3.0 dB", "6 s".
@Composable
private fun SoundValue(text: String) {
    Text(text, color = Color.White, fontSize = 13.sp, textAlign = TextAlign.End, modifier = Modifier.width(64.dp))
}

private const val MAX_CROSSFADE_SECONDS = 12

@StringRes
private fun ReplayGainMode.label(): Int = when (this) {
    ReplayGainMode.Off -> R.string.music_audio_rg_off
    ReplayGainMode.Track -> R.string.music_audio_rg_track
    ReplayGainMode.Album -> R.string.music_audio_rg_album
    ReplayGainMode.Auto -> R.string.music_audio_rg_auto
}

@StringRes
fun AppliedGain.sourceLabel(): Int = if (album) R.string.music_audio_rg_album else R.string.music_audio_rg_track
