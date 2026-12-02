package com.velox.app.presentation.tv.components

import android.view.KeyEvent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.input.key.onKeyEvent
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.tooling.preview.Devices
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Icon
import androidx.tv.material3.ListItem
import androidx.tv.material3.ListItemDefaults
import androidx.tv.material3.Text
import com.velox.app.R
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.AudioTrackUi
import com.velox.app.presentation.viewmodel.PlayerUiState
import com.velox.app.presentation.viewmodel.QualityOptionUi
import com.velox.app.presentation.viewmodel.SubtitleTrackUi
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.SurfaceDark
import com.velox.app.ui.theme.TextMuted
import com.velox.app.ui.theme.TextPrimary
import com.velox.app.ui.theme.TextSecondary

/**
 * Side panel of the TV player for subtitles, audio and quality. It opens on the
 * first subtitle entry ("Off"), so callers open it only once subtitleTracks is filled.
 * Back closes it.
 */
@Composable
fun TvPlayerSettingsPanel(
    uiState: PlayerUiState,
    onSelectSubtitle: (trackIndex: Int) -> Unit,
    onSelectAudio: (trackIndex: Int) -> Unit,
    onSelectQuality: (height: Int) -> Unit,
    onDismiss: () -> Unit,
) {
    val firstItemFocus = remember { FocusRequester() }
    LaunchedEffect(Unit) { firstItemFocus.requestFocus() }

    Box(
        modifier = Modifier
            .fillMaxSize()
            .onKeyEvent { event ->
                val key = event.nativeKeyEvent
                val isBack = key.keyCode == KeyEvent.KEYCODE_BACK || key.keyCode == KeyEvent.KEYCODE_ESCAPE
                if (isBack && key.action == KeyEvent.ACTION_DOWN) onDismiss()
                isBack
            },
        contentAlignment = Alignment.CenterEnd
    ) {
        Column(
            modifier = Modifier
                .fillMaxHeight()
                .width(400.dp)
                .background(SurfaceDark.copy(alpha = 0.95f))
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 16.dp, vertical = 24.dp)
        ) {
            SectionTitle(stringResource(R.string.player_subtitles))
            uiState.subtitleTracks.forEachIndexed { i, track ->
                OptionItem(
                    label = if (track.index == -1) stringResource(R.string.player_subtitles_off) else subtitleLabel(track),
                    selected = track.index == uiState.selectedSubtitleIndex,
                    onClick = { onSelectSubtitle(track.index) },
                    modifier = if (i == 0) Modifier.focusRequester(firstItemFocus) else Modifier
                )
            }

            if (uiState.audioTracks.isNotEmpty()) {
                SectionTitle(stringResource(R.string.player_audio))
                uiState.audioTracks.forEach { track ->
                    OptionItem(
                        label = audioLabel(track),
                        selected = track.index == uiState.selectedAudioTrackIndex,
                        onClick = { onSelectAudio(track.index) }
                    )
                }
            }

            // Like the phone and the web: the server's heights, then Auto (0).
            if (uiState.qualityOptions.isNotEmpty()) {
                SectionTitle(stringResource(R.string.player_quality))
                uiState.qualityOptions.forEach { option ->
                    OptionItem(
                        label = option.label,
                        selected = option.height == uiState.maxQuality,
                        onClick = { onSelectQuality(option.height) }
                    )
                }
                OptionItem(
                    label = stringResource(R.string.player_auto),
                    selected = uiState.maxQuality == 0,
                    onClick = { onSelectQuality(0) }
                )
            }
        }
    }
}

// Embedded tracks often have no title; fall back like the phone's subtitle menu.
private fun subtitleLabel(track: SubtitleTrackUi): String =
    track.label.ifBlank { track.language.ifBlank { "Track ${track.index}" } }

private fun audioLabel(track: AudioTrackUi): String = buildString {
    append(track.label.ifBlank { track.language })
    if (track.codec.isNotBlank()) append(" · ${track.codec.uppercase()}")
    if (track.channels > 0) append(" ${track.channels}ch")
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun SectionTitle(text: String) {
    Text(
        text = text,
        color = TextMuted,
        fontSize = 14.sp,
        fontWeight = FontWeight.SemiBold,
        modifier = Modifier.padding(start = 12.dp, top = 16.dp, bottom = 8.dp)
    )
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun OptionItem(
    label: String,
    selected: Boolean,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
) {
    ListItem(
        selected = selected,
        onClick = onClick,
        headlineContent = { Text(text = label, maxLines = 1, overflow = TextOverflow.Ellipsis) },
        trailingContent = if (selected) {
            { Icon(imageVector = LucideIcons.Check, contentDescription = null) }
        } else {
            null
        },
        colors = ListItemDefaults.colors(
            contentColor = TextSecondary,
            focusedContainerColor = NetflixWhite,
            focusedContentColor = NetflixBlack,
            selectedContainerColor = NetflixGray,
            selectedContentColor = TextPrimary,
            focusedSelectedContainerColor = NetflixWhite,
            focusedSelectedContentColor = NetflixBlack
        ),
        modifier = modifier
    )
}

@Preview(device = Devices.TV_1080p, showBackground = true, backgroundColor = 0xFF000000)
@Composable
private fun TvPlayerSettingsPanelPreview() {
    TvPlayerSettingsPanel(
        uiState = PlayerUiState(
            subtitleTracks = listOf(
                SubtitleTrackUi(id = -1, index = -1, label = "Off", language = "", format = null),
                SubtitleTrackUi(id = 7, index = 0, label = "English", language = "en", format = "srt"),
                SubtitleTrackUi(id = 8, index = 1, label = "Tiếng Việt", language = "vi", format = "srt"),
            ),
            selectedSubtitleIndex = 1,
            audioTracks = listOf(
                AudioTrackUi(index = 0, label = "English", language = "en", codec = "eac3", channels = 6, isDefault = true),
            ),
            maxQuality = 480,
            qualityOptions = listOf(
                QualityOptionUi(height = 1080, label = "Original (1080p)"),
                QualityOptionUi(height = 720, label = "720p"),
                QualityOptionUi(height = 480, label = "480p"),
            ),
        ),
        onSelectSubtitle = {},
        onSelectAudio = {},
        onSelectQuality = {},
        onDismiss = {}
    )
}
