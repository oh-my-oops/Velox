package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.drag
import androidx.compose.foundation.gestures.waitForUpOrCancellation
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.layout.Layout
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.ProgressBarRangeInfo
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.disabled
import androidx.compose.ui.semantics.progressBarRangeInfo
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.setProgress
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.unit.Density
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.EqFilter
import com.velox.app.domain.model.music.Equalizer
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import kotlin.math.abs
import kotlin.math.log10
import kotlin.math.roundToInt

private const val CURVE_RANGE_DB = 15f // the curve shows ±15 dB
private val CURVE_GRID_DB = listOf(-12f, -6f, 0f, 6f, 12f)
private val CURVE_GRID_FREQS = listOf(100f to "100", 1000f to "1k", 10_000f to "10k")
private val SLIDER_HEIGHT = 140.dp
private val THUMB_RADIUS = 8.dp
private val THUMB_GRAB = 24.dp // half the 48 dp touch target
private const val BAND_STEP_DB = 0.5f

// Where a frequency sits across the curve: 20 Hz–20 kHz is three decades.
private fun curveX(freq: Float): Float = log10(freq / 20f) / 3f

// EqCurve draws how the equalizer changes the sound across frequencies.
@Composable
fun EqCurve(filters: List<EqFilter>, modifier: Modifier = Modifier) {
    val gains = remember(filters) { Equalizer.response(filters, Equalizer.CURVE_FREQS) }
    val description = stringResource(R.string.music_eq_curve)
    Column(modifier) {
        Canvas(
            modifier = Modifier
                .fillMaxWidth()
                .height(96.dp)
                .clip(RoundedCornerShape(8.dp))
                .background(NetflixWhite.copy(alpha = 0.05f))
                .semantics { contentDescription = description },
        ) {
            fun y(db: Float) = size.height / 2 * (1 - db.coerceIn(-CURVE_RANGE_DB, CURVE_RANGE_DB) / CURVE_RANGE_DB)
            val line = 1.dp.toPx()
            CURVE_GRID_DB.forEach { db ->
                val color = NetflixWhite.copy(alpha = if (db == 0f) 0.25f else 0.1f)
                drawLine(color, Offset(0f, y(db)), Offset(size.width, y(db)), line)
            }
            CURVE_GRID_FREQS.forEach { (freq, _) ->
                val x = curveX(freq) * size.width
                drawLine(NetflixWhite.copy(alpha = 0.1f), Offset(x, 0f), Offset(x, size.height), line)
            }
            val path = Path()
            Equalizer.CURVE_FREQS.forEachIndexed { i, freq ->
                val x = curveX(freq) * size.width
                if (i == 0) path.moveTo(x, y(gains[i])) else path.lineTo(x, y(gains[i]))
            }
            drawPath(path, NetflixRed, style = Stroke(width = 2.dp.toPx()))
        }
        // The frequency labels, each centred under its grid line.
        Layout(
            content = { CURVE_GRID_FREQS.forEach { (_, label) -> Text(label, color = NetflixLightGray, fontSize = 10.sp) } },
            modifier = Modifier.fillMaxWidth(),
        ) { measurables, constraints ->
            val labels = measurables.map { it.measure(constraints.copy(minWidth = 0)) }
            layout(constraints.maxWidth, labels.maxOf { it.height }) {
                labels.forEachIndexed { i, label ->
                    label.place((curveX(CURVE_GRID_FREQS[i].first) * constraints.maxWidth - label.width / 2f).roundToInt(), 0)
                }
            }
        }
    }
}

// EqBands is the 10-band equalizer: a vertical slider per band, with its
// gain above and its frequency below.
@Composable
fun EqBands(bands: List<Float>, enabled: Boolean, onBand: (Int, Float) -> Unit) {
    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        Equalizer.BANDS.forEachIndexed { i, freq ->
            Column(
                modifier = Modifier.weight(1f),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(4.dp),
            ) {
                val gain = bands.getOrElse(i) { 0f }
                Text(bandGain(gain), color = NetflixLightGray, fontSize = 10.sp, maxLines = 1)
                BandSlider(
                    gain = gain,
                    label = stringResource(R.string.music_eq_band, freq.roundToInt()),
                    enabled = enabled,
                    onChange = { onBand(i, it) },
                    modifier = Modifier.fillMaxWidth(),
                )
                Text(bandLabel(freq), color = NetflixLightGray, fontSize = 10.sp, maxLines = 1)
            }
        }
    }
}

// Material 3 has no vertical slider yet. The thumb drags; elsewhere a tap
// moves it there and a drag scrolls the panel, so scrolling past the bands
// doesn't change them.
@Composable
private fun BandSlider(gain: Float, label: String, enabled: Boolean, onChange: (Float) -> Unit, modifier: Modifier) {
    val change by rememberUpdatedState(onChange)
    val current by rememberUpdatedState(gain)
    val state = formatDb(gain)
    val max = Equalizer.MAX_BAND_DB
    Canvas(
        modifier = modifier
            .height(SLIDER_HEIGHT)
            .pointerInput(enabled) {
                if (!enabled) return@pointerInput
                awaitEachGesture {
                    val down = awaitFirstDown()
                    val height = size.height.toFloat()
                    if (abs(down.position.y - thumbY(current, height)) <= THUMB_GRAB.toPx()) {
                        down.consume()
                        drag(down.id) {
                            change(gainAt(it.position.y, height))
                            it.consume()
                        }
                    } else {
                        waitForUpOrCancellation()?.let { up ->
                            change(gainAt(up.position.y, height))
                            up.consume()
                        }
                    }
                }
            }
            .semantics {
                contentDescription = label
                stateDescription = state
                progressBarRangeInfo = ProgressBarRangeInfo(gain, -max..max, steps = (2 * max / BAND_STEP_DB).toInt() - 1)
                if (enabled) {
                    setProgress { value ->
                        change(snap(value))
                        true
                    }
                } else {
                    disabled()
                }
            },
    ) {
        val x = size.width / 2
        val y = thumbY(gain, size.height)
        val pad = THUMB_RADIUS.toPx()
        val track = 4.dp.toPx()
        drawLine(NetflixWhite.copy(alpha = 0.15f), Offset(x, pad), Offset(x, size.height - pad), track, StrokeCap.Round)
        drawLine(NetflixRed, Offset(x, size.height / 2), Offset(x, y), track, StrokeCap.Round)
        drawCircle(NetflixWhite, pad, Offset(x, y))
    }
}

// Where the thumb of a gain sits along the slider, and the reverse.
private fun Density.thumbY(gain: Float, height: Float): Float {
    val pad = THUMB_RADIUS.toPx()
    val max = Equalizer.MAX_BAND_DB
    return pad + (1 - (gain + max) / (2 * max)) * (height - 2 * pad)
}

private fun Density.gainAt(y: Float, height: Float): Float {
    val pad = THUMB_RADIUS.toPx()
    val max = Equalizer.MAX_BAND_DB
    return snap(max - (y - pad) / (height - 2 * pad) * 2 * max)
}

private fun snap(db: Float): Float {
    val max = Equalizer.MAX_BAND_DB
    return ((db / BAND_STEP_DB).roundToInt() * BAND_STEP_DB).coerceIn(-max, max)
}

// 3 → "+3", -4.5 → "-4.5".
private fun bandGain(db: Float): String {
    val text = if (db % 1f == 0f) db.toInt().toString() else db.toString()
    return if (db > 0) "+$text" else text
}

// 62 → "62", 1000 → "1k", 16000 → "16k".
private fun bandLabel(freq: Float): String = if (freq >= 1000) "${(freq / 1000).roundToInt()}k" else freq.roundToInt().toString()
