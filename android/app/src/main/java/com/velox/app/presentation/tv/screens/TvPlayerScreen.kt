package com.velox.app.presentation.tv.screens

import android.view.ViewGroup
import android.widget.FrameLayout
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.media3.ui.PlayerView
import com.velox.app.presentation.tv.components.TvPlayerOSD
import com.velox.app.presentation.tv.components.TvPlayerSettingsPanel
import com.velox.app.presentation.ui.components.DualSubtitleOverlay
import com.velox.app.presentation.ui.components.SubtitleAppearance
import com.velox.app.presentation.ui.components.SubtitleCue
import com.velox.app.presentation.ui.components.calculateLetterboxHeight
import com.velox.app.presentation.viewmodel.PlayerViewModel
import com.velox.app.presentation.viewmodel.SubtitleBackgroundUi
import com.velox.app.presentation.viewmodel.SubtitleSizeUi
import kotlinx.coroutines.delay
import androidx.compose.ui.res.stringResource
import com.velox.app.R

@Composable
fun TvPlayerScreen(
    mediaId: Int,
    onNavigateBack: () -> Unit,
    viewModel: PlayerViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val context = LocalContext.current
    var showSettings by remember { mutableStateOf(false) }
    var isOsdVisible by remember { mutableStateOf(true) }

    DisposableEffect(Unit) {
        onDispose {
            viewModel.saveProgress(completed = false)
        }
    }

    // Moves the OSD clock and the subtitles, and saves progress every 10 s (see updatePosition).
    LaunchedEffect(uiState.isPlaying) {
        while (uiState.isPlaying) {
            viewModel.updatePosition()
            delay(500)
        }
    }

    BoxWithConstraints(
        modifier = Modifier
            .fillMaxSize()
            .background(Color.Black)
    ) {
        // Render ExoPlayer
        if (viewModel.player != null) {
            AndroidView(
                factory = {
                    PlayerView(context).apply {
                        this.player = viewModel.player
                        this.useController = false // Disable native ExoPlayer controls
                        this.layoutParams = FrameLayout.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT,
                            ViewGroup.LayoutParams.MATCH_PARENT
                        )
                    }
                },
                modifier = Modifier.fillMaxSize()
            )
        }

        // Text subtitles: the ViewModel turns ExoPlayer's own text track off and hands the cues here.
        val letterboxPx = calculateLetterboxHeight(
            videoWidth = uiState.videoWidth,
            videoHeight = uiState.videoHeight,
            containerWidth = constraints.maxWidth,
            containerHeight = constraints.maxHeight
        )
        DualSubtitleOverlay(
            primaryCues = uiState.primarySubtitleCues.map { SubtitleCue(it.start, it.end, it.text) },
            secondaryCues = uiState.secondarySubtitleCues.map { SubtitleCue(it.start, it.end, it.text) },
            currentPosition = uiState.currentPosition,
            visible = uiState.secondarySubtitleEnabled || uiState.primarySubtitleCues.isNotEmpty(),
            letterboxHeightDp = with(LocalDensity.current) { letterboxPx.toDp() },
            isVideoReady = uiState.videoWidth > 0 && uiState.videoHeight > 0,
            appearance = SubtitleAppearance(
                size = when (uiState.subtitleSize) {
                    SubtitleSizeUi.Small -> "small"
                    SubtitleSizeUi.Medium -> "medium"
                    SubtitleSizeUi.Large -> "large"
                },
                color = uiState.subtitleColor,
                background = when (uiState.subtitleBackground) {
                    SubtitleBackgroundUi.None -> "none"
                    SubtitleBackgroundUi.Semi -> "semi"
                    SubtitleBackgroundUi.Solid -> "solid"
                },
            ),
            offsetSeconds = uiState.subtitleDelay,
            // Lifted above the OSD controls while they show, so neither covers the other.
            modifier = Modifier
                .fillMaxSize()
                .padding(bottom = if (isOsdVisible) 140.dp else 0.dp)
        )

        // TV Optimized OSD Overlay
        TvPlayerOSD(
            isPlaying = uiState.isPlaying,
            title = uiState.mediaTitle ?: uiState.mediaDetail?.title ?: stringResource(R.string.tv_playing),
            currentPosition = uiState.currentPosition,
            duration = uiState.effectiveDuration,
            onPlayPause = { viewModel.togglePlayPause() },
            onSeekForward = { viewModel.seekForward(10) },
            onSeekBackward = { viewModel.seekBackward(10) },
            onShowSettings = {
                // The track lists arrive with the playback info.
                if (uiState.subtitleTracks.isNotEmpty()) showSettings = true
            },
            onBack = onNavigateBack,
            isVisible = isOsdVisible,
            onVisibleChange = { isOsdVisible = it },
            isSettingsOpen = showSettings
        )

        if (showSettings) {
            TvPlayerSettingsPanel(
                uiState = uiState,
                onSelectSubtitle = {
                    viewModel.selectSubtitleTrack(it)
                    showSettings = false
                },
                onSelectAudio = {
                    viewModel.selectAudioTrack(it)
                    showSettings = false
                },
                onSelectQuality = {
                    viewModel.setMaxQuality(it)
                    showSettings = false
                },
                onDismiss = { showSettings = false }
            )
        }
    }
}
