package com.velox.app.presentation.ui.screens.music

import android.os.Build
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.blur
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.withLink
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil.compose.AsyncImage
import com.velox.app.R
import com.velox.app.playback.music.MusicQueueItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.LyricsView
import com.velox.app.presentation.ui.screens.music.components.MusicArtwork
import com.velox.app.presentation.ui.screens.music.components.MusicPlaybackButtons
import com.velox.app.presentation.ui.screens.music.components.MusicSeekBar
import com.velox.app.presentation.ui.screens.music.components.QueueView
import com.velox.app.presentation.viewmodel.music.NowPlayingViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

private enum class NowPlayingPanel { Lyrics, Queue }

// The full-screen player: big cover and controls, with the lyrics or the
// queue under them.
@Composable
fun NowPlayingScreen(
    onClose: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    viewModel: NowPlayingViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val progress by viewModel.progress.collectAsStateWithLifecycle()
    val lyrics by viewModel.lyrics.collectAsStateWithLifecycle()
    var panel by rememberSaveable { mutableStateOf(NowPlayingPanel.Lyrics) }
    val current = state.current

    // Leave once the queue is gone (cleared, or the session ended).
    var hadTrack by remember { mutableStateOf(false) }
    LaunchedEffect(current == null) {
        if (current != null) hadTrack = true else if (hadTrack) onClose()
    }

    Box(modifier = Modifier.fillMaxSize().background(NetflixBlack)) {
        if (current == null) return@Box
        Backdrop(current.artworkUrl)
        Column(
            modifier = Modifier
                .fillMaxSize()
                .statusBarsPadding()
                .navigationBarsPadding()
                .verticalScroll(rememberScrollState()),
        ) {
            Header(onClose)
            Column(
                modifier = Modifier.padding(horizontal = 24.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                MusicArtwork(current.artworkUrl, Modifier.widthIn(max = 440.dp).fillMaxWidth())
                Spacer(modifier = Modifier.height(24.dp))
                TrackInfo(current, onAlbumClick, onArtistClick)
                Spacer(modifier = Modifier.height(12.dp))
                MusicSeekBar(
                    positionMs = progress.positionMs,
                    durationMs = progress.durationMs,
                    fallbackDurationMs = current.durationMs,
                    onSeek = viewModel::seekTo,
                )
                MusicPlaybackButtons(
                    state = state,
                    onToggleShuffle = viewModel::toggleShuffle,
                    onPrevious = viewModel::previous,
                    onTogglePlay = viewModel::togglePlay,
                    onNext = viewModel::next,
                    onCycleRepeat = viewModel::cycleRepeat,
                )
                if (state.failed) {
                    Text(stringResource(R.string.music_player_failed), color = NetflixRed, fontSize = 14.sp)
                }
                Spacer(modifier = Modifier.height(24.dp))
                PanelTabs(selected = panel, onSelect = { panel = it })
                Spacer(modifier = Modifier.height(12.dp))
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .height((LocalConfiguration.current.screenHeightDp * 0.7f).dp)
                        .clip(RoundedCornerShape(12.dp))
                        .background(Color.Black.copy(alpha = 0.25f))
                        .padding(12.dp),
                ) {
                    when (panel) {
                        NowPlayingPanel.Lyrics -> LyricsView(lyrics, progress.positionMs, onSeek = viewModel::seekTo)
                        NowPlayingPanel.Queue -> QueueView(state, onJump = viewModel::jumpTo, onRemove = viewModel::removeAt)
                    }
                }
                Spacer(modifier = Modifier.height(24.dp))
            }
        }
    }
}

// The cover, blurred, behind everything. Blur needs Android 12; older
// versions keep the plain background.
@Composable
private fun Backdrop(artworkUrl: String?) {
    if (artworkUrl == null || Build.VERSION.SDK_INT < Build.VERSION_CODES.S) return
    AsyncImage(
        model = artworkUrl,
        contentDescription = null,
        contentScale = ContentScale.Crop,
        modifier = Modifier
            .fillMaxSize()
            .graphicsLayer {
                scaleX = 1.25f
                scaleY = 1.25f
                alpha = 0.3f
            }
            .blur(64.dp),
    )
}

@Composable
private fun Header(onClose: () -> Unit) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        IconButton(onClick = onClose) {
            Icon(
                LucideIcons.ChevronDown,
                contentDescription = stringResource(R.string.music_player_close),
                tint = NetflixLightGray,
                modifier = Modifier.size(32.dp),
            )
        }
        Text(
            text = stringResource(R.string.music_player_now_playing).uppercase(),
            color = NetflixLightGray,
            fontSize = 12.sp,
            fontWeight = FontWeight.SemiBold,
            letterSpacing = 2.sp,
            textAlign = TextAlign.Center,
            modifier = Modifier.weight(1f),
        )
        Spacer(modifier = Modifier.size(48.dp))
    }
}

// Title, then "Artist · Album" linking to both.
@Composable
private fun TrackInfo(current: MusicQueueItem, onAlbumClick: (Long) -> Unit, onArtistClick: (Long) -> Unit) {
    Text(
        text = current.title,
        color = NetflixWhite,
        fontSize = 22.sp,
        fontWeight = FontWeight.Bold,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        textAlign = TextAlign.Center,
        modifier = Modifier.fillMaxWidth(),
    )
    val links = TextLinkStyles(SpanStyle(color = NetflixLightGray))
    val subtitle = buildAnnotatedString {
        val artistId = current.artistId
        if (artistId != null) {
            withLink(LinkAnnotation.Clickable("artist", links) { onArtistClick(artistId) }) { append(current.artist) }
        } else {
            append(current.artist)
        }
        append(" · ")
        withLink(LinkAnnotation.Clickable("album", links) { onAlbumClick(current.albumId) }) { append(current.album) }
    }
    Text(
        text = subtitle,
        color = NetflixLightGray,
        fontSize = 15.sp,
        maxLines = 1,
        overflow = TextOverflow.Ellipsis,
        textAlign = TextAlign.Center,
        modifier = Modifier.fillMaxWidth(),
    )
}

@Composable
private fun PanelTabs(selected: NowPlayingPanel, onSelect: (NowPlayingPanel) -> Unit) {
    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        NowPlayingPanel.entries.forEach { panel ->
            val isSelected = panel == selected
            Text(
                text = stringResource(
                    if (panel == NowPlayingPanel.Lyrics) R.string.music_player_lyrics else R.string.music_player_queue,
                ),
                color = if (isSelected) Color.Black else NetflixWhite.copy(alpha = 0.7f),
                fontSize = 14.sp,
                fontWeight = FontWeight.Medium,
                modifier = Modifier
                    .clip(RoundedCornerShape(50))
                    .background(if (isSelected) NetflixWhite else NetflixWhite.copy(alpha = 0.1f))
                    .clickable { onSelect(panel) }
                    .padding(horizontal = 16.dp, vertical = 8.dp),
            )
        }
    }
}
