package com.velox.app.presentation.ui.screens.music.components

import androidx.annotation.StringRes
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.AppliedGain
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.model.music.CrossfeedLevel
import com.velox.app.domain.model.music.EqMode
import com.velox.app.playback.music.AudioOutput
import com.velox.app.playback.music.AudioOutputType
import com.velox.app.playback.music.MusicQueueItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixWhite
import java.util.Locale
import kotlin.math.abs
import kotlin.math.roundToInt

// The lossless codecs as ffprobe names them, besides pcm_* and dsd_*. Keep in
// sync with qualityCond in the server's music repository.
private val LOSSLESS = setOf("flac", "alac", "ape", "wavpack", "tta", "wmalossless", "mlp", "truehd")

private val CODEC_NAMES = mapOf(
    "flac" to "FLAC",
    "alac" to "ALAC",
    "mp3" to "MP3",
    "aac" to "AAC",
    "opus" to "Opus",
    "vorbis" to "Vorbis",
    "ape" to "APE",
    "wavpack" to "WavPack",
    "tta" to "TTA",
    "wmav1" to "WMA",
    "wmav2" to "WMA",
    "wmapro" to "WMA Pro",
    "wmalossless" to "WMA Lossless",
)

fun isLossless(codec: String): Boolean = codec in LOSSLESS || codec.startsWith("pcm_") || codec.startsWith("dsd_")

// Lossless above CD quality: 24-bit, or more than 48 kHz.
fun isHiRes(codec: String, bitDepth: Int, sampleRate: Int): Boolean =
    isLossless(codec) && (bitDepth >= 24 || sampleRate > 48_000)

// How players name a codec: "FLAC", "PCM", "DSD64". ffprobe reports DSD at an
// eighth of its rate: DSD64 is 352.8 kHz.
fun codecName(codec: String, sampleRate: Int): String = when {
    codec.startsWith("pcm_") -> "PCM"
    codec.startsWith("dsd_") -> if (sampleRate > 0) "DSD${Math.round(sampleRate * 8 / 44_100.0)}" else "DSD"
    else -> CODEC_NAMES[codec] ?: codec.uppercase(Locale.ROOT)
}

// -6.2 → "−6.2 dB", 3 → "+3.0 dB".
fun formatDb(db: Float): String =
    (if (db > 0) "+" else if (db < 0) "−" else "") + String.format(Locale.ROOT, "%.1f", abs(db)) + " dB"

// 44100 → "44.1 kHz", 96000 → "96 kHz".
fun kHz(rate: Int): String = String.format(Locale.ROOT, "%.1f", rate / 1000.0).removeSuffix(".0") + " kHz"

// "FLAC · 24-bit / 96 kHz", "MP3 · 320 kbps".
fun audioFormat(codec: String, bitDepth: Int, sampleRate: Int, bitrate: Long): String {
    val name = codecName(codec, sampleRate)
    if (codec.startsWith("dsd_")) return name
    val detail = if (isLossless(codec)) {
        listOfNotNull(bitDepth.takeIf { it > 0 }?.let { "$it-bit" }, sampleRate.takeIf { it > 0 }?.let(::kHz))
            .joinToString(" / ")
    } else {
        bitrate.takeIf { it > 0 }?.let { "${Math.round(it / 1000.0)} kbps" }.orEmpty()
    }
    return if (detail.isEmpty()) name else "$name · $detail"
}

// FormatInfo shows what is playing, with a Hi-Res or Lossless badge. Tapping
// it opens the signal path: the file, how it is streamed, what changes the
// sound (processing, one line each), and where it comes out.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun FormatInfo(
    item: MusicQueueItem,
    output: AudioOutput,
    processing: List<String>,
    downloaded: Boolean, // plays from a download on the device
    modifier: Modifier = Modifier,
) {
    var open by rememberSaveable { mutableStateOf(false) }
    val color = Color.White.copy(alpha = 0.72f)
    Row(
        modifier = modifier
            .height(32.dp)
            .clip(RoundedCornerShape(50))
            .clickable { open = true }
            .padding(horizontal = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        QualityBadge(trackQuality(item.codec, item.bitDepth, item.sampleRate), background = Color.White.copy(alpha = 0.16f))
        Text(
            text = audioFormat(item.codec, item.bitDepth, item.sampleRate, item.bitrate),
            color = color,
            fontSize = 13.sp,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f, fill = false),
        )
        Icon(
            LucideIcons.ChevronDown,
            contentDescription = stringResource(R.string.music_signal_title),
            tint = color,
            modifier = Modifier.size(16.dp),
        )
    }
    if (open) {
        ModalBottomSheet(onDismissRequest = { open = false }, containerColor = NetflixDark) {
            SignalPath(item, output, processing, downloaded)
        }
    }
}

@Composable
private fun SignalPath(item: MusicQueueItem, output: AudioOutput, processing: List<String>, downloaded: Boolean) {
    Column(
        modifier = Modifier.fillMaxWidth().padding(start = 24.dp, end = 24.dp, bottom = 32.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            text = stringResource(R.string.music_signal_title).uppercase(),
            color = NetflixLightGray,
            fontSize = 12.sp,
            fontWeight = FontWeight.SemiBold,
            letterSpacing = 2.sp,
        )
        SignalRows(item, output, processing, downloaded)
    }
}

// The signal path, a row each: the file, how it is streamed, what changes
// the sound, and where it comes out.
@Composable
fun SignalRows(item: MusicQueueItem, output: AudioOutput, processing: List<String>, downloaded: Boolean) {
    val channels = when {
        item.channels == 1 -> stringResource(R.string.music_signal_mono)
        item.channels == 2 -> stringResource(R.string.music_signal_stereo)
        item.channels > 2 -> stringResource(R.string.music_signal_channels, item.channels)
        else -> null
    }
    val source = listOfNotNull(
        codecName(item.codec, item.sampleRate),
        item.bitDepth.takeIf { it > 0 && !item.codec.startsWith("dsd_") }?.let { "$it-bit" },
        item.sampleRate.takeIf { it > 0 }?.let(::kHz),
        channels,
        item.bitrate.takeIf { it > 0 }?.let { "${Math.round(it / 1000.0)} kbps" },
    ).joinToString(" · ")
    SignalRow(R.string.music_signal_source, source)
    val stream = when {
        downloaded -> R.string.music_signal_downloaded
        item.converted -> R.string.music_signal_converted
        else -> R.string.music_signal_original
    }
    SignalRow(R.string.music_signal_stream, stringResource(stream))
    SignalRow(R.string.music_signal_processing, processing.joinToString("\n").ifEmpty { stringResource(R.string.music_signal_none) })
    SignalRow(R.string.music_signal_output, outputName(output))
}

@Composable
private fun SignalRow(@StringRes label: Int, value: String) {
    Row {
        Text(stringResource(label), color = NetflixLightGray, fontSize = 14.sp, modifier = Modifier.width(110.dp))
        Text(value, color = NetflixWhite, fontSize = 14.sp)
    }
}

@Composable
fun outputName(output: AudioOutput): String = when (output.type) {
    AudioOutputType.Speaker -> stringResource(R.string.music_output_speaker)
    AudioOutputType.Wired -> stringResource(R.string.music_output_wired)
    AudioOutputType.Usb -> stringResource(R.string.music_output_usb, output.name)
    AudioOutputType.Bluetooth -> stringResource(R.string.music_output_bluetooth, output.name)
    AudioOutputType.Hdmi -> "HDMI"
    AudioOutputType.Other -> output.name
}

// What changes the sound, one line each, for the signal path: ReplayGain,
// then the Audio Lab.
@Composable
fun signalProcessing(applied: AppliedGain?, lab: AudioLab): List<String> {
    val eq = remember(lab) { lab.effects() }
    return listOfNotNull(
        applied?.let { stringResource(R.string.music_signal_replay_gain, formatDb(it.db), stringResource(it.sourceLabel())) },
        if (eq.filters.isEmpty()) {
            null
        } else {
            val name = lab.headphone?.takeIf { lab.eqMode == EqMode.Headphone }?.name
            stringResource(R.string.music_signal_eq, name ?: stringResource(R.string.music_eq_bands))
        },
        if (lab.crossfeed == CrossfeedLevel.Off) {
            null
        } else {
            stringResource(R.string.music_signal_crossfeed, stringResource(lab.crossfeed.label()))
        },
        if (lab.mono) stringResource(R.string.music_channels_mono) else null,
        if ((abs(lab.balance) * 100).roundToInt() == 0) {
            null
        } else {
            stringResource(R.string.music_signal_balance, balanceLabel(lab.balance))
        },
    )
}
