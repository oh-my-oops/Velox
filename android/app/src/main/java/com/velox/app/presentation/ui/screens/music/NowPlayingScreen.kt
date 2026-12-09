package com.velox.app.presentation.ui.screens.music

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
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
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.music.components.AudioLabSections
import com.velox.app.presentation.ui.screens.music.components.AudioPanel
import com.velox.app.presentation.ui.screens.music.components.FormatInfo
import com.velox.app.presentation.ui.screens.music.components.LyricsView
import com.velox.app.presentation.ui.screens.music.components.MusicPlaybackButtons
import com.velox.app.presentation.ui.screens.music.components.MusicSeekBar
import com.velox.app.presentation.ui.screens.music.components.NowPlayingBar
import com.velox.app.presentation.ui.screens.music.components.NowPlayingCover
import com.velox.app.presentation.ui.screens.music.components.NowPlayingFittedCover
import com.velox.app.presentation.ui.screens.music.components.NowPlayingHeader
import com.velox.app.presentation.ui.screens.music.components.NowPlayingLayout
import com.velox.app.presentation.ui.screens.music.components.NowPlayingMetaRow
import com.velox.app.presentation.ui.screens.music.components.NowPlayingTitle
import com.velox.app.presentation.ui.screens.music.components.PanelIconTabs
import com.velox.app.presentation.ui.screens.music.components.PanelTabs
import com.velox.app.presentation.ui.screens.music.components.PlayerPanel
import com.velox.app.presentation.ui.screens.music.components.QueueView
import com.velox.app.presentation.ui.screens.music.components.SignalRows
import com.velox.app.presentation.ui.screens.music.components.SleepTimerButton
import com.velox.app.presentation.ui.screens.music.components.SoundCard
import com.velox.app.presentation.ui.screens.music.components.coverColor
import com.velox.app.presentation.ui.screens.music.components.isWideLayout
import com.velox.app.presentation.ui.screens.music.components.lyricsCardColor
import com.velox.app.presentation.ui.screens.music.components.playerBackground
import com.velox.app.presentation.ui.screens.music.components.signalProcessing
import com.velox.app.presentation.viewmodel.music.AudioLabViewModel
import com.velox.app.presentation.viewmodel.music.LyricsState
import com.velox.app.presentation.viewmodel.music.NowPlayingViewModel
import com.velox.app.ui.theme.MusicAccent

private enum class NowPlayingPanel { Lyrics, Queue, Sound }

// The full-screen player (.np): a glow in the cover's colour, the cover and
// controls, and the lyrics, the queue or the sound settings: beside them on a
// wide screen, in the cover's place on a phone or a tablet held upright.
@Composable
fun NowPlayingScreen(
    onClose: () -> Unit,
    onAlbumClick: (Long) -> Unit,
    onArtistClick: (Long) -> Unit,
    onAddToPlaylist: (Long) -> Unit,
    viewModel: NowPlayingViewModel = hiltViewModel(),
    labViewModel: AudioLabViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val progress by viewModel.progress.collectAsStateWithLifecycle()
    val lyrics by viewModel.lyrics.collectAsStateWithLifecycle()
    val output by viewModel.output.collectAsStateWithLifecycle()
    val sleep by viewModel.sleep.collectAsStateWithLifecycle()
    val audio by viewModel.audio.collectAsStateWithLifecycle()
    val appliedGain by viewModel.appliedGain.collectAsStateWithLifecycle()
    val downloaded by viewModel.playingDownload.collectAsStateWithLifecycle()
    val lab by labViewModel.lab.collectAsStateWithLifecycle()
    val headphoneSearch by labViewModel.search.collectAsStateWithLifecycle()
    // The panel open; none shows the cover in the compact player, Lyrics
    // where panels are always shown.
    var panel by rememberSaveable { mutableStateOf<NowPlayingPanel?>(null) }
    val current = state.current

    // Leave once the queue is gone (cleared, or the session ended).
    var hadTrack by remember { mutableStateOf(false) }
    LaunchedEffect(current == null) {
        if (current != null) hadTrack = true else if (hadTrack) onClose()
    }

    val cover by animateColorAsState(coverColor(current?.blurhash), tween(600), label = "cover")
    Box(modifier = Modifier.fillMaxSize().background(playerBackground(cover))) {
        if (current == null) return@Box
        val processing = signalProcessing(appliedGain, lab)
        val addToPlaylist = { onAddToPlaylist(current.trackId) }
        val controls: @Composable ColumnScope.() -> Unit = {
            MusicSeekBar(progress.positionMs, progress.durationMs, current.durationMs, viewModel::seekTo)
            MusicPlaybackButtons(
                state = state,
                onToggleShuffle = viewModel::toggleShuffle,
                onPrevious = viewModel::previous,
                onTogglePlay = viewModel::togglePlay,
                onNext = viewModel::next,
                onCycleRepeat = viewModel::cycleRepeat,
                modifier = Modifier.align(Alignment.CenterHorizontally).padding(top = 10.dp),
            )
            if (state.failed) {
                Text(
                    text = stringResource(R.string.music_player_failed),
                    color = MusicAccent,
                    fontSize = 14.sp,
                    modifier = Modifier.align(Alignment.CenterHorizontally).padding(top = 8.dp),
                )
            }
        }
        val meta: @Composable () -> Unit = {
            NowPlayingMetaRow {
                FormatInfo(current, output, processing, downloaded, Modifier.weight(1f, fill = false))
                SleepTimerButton(sleep, viewModel::startSleepTimer, viewModel::stopAfterTrack, viewModel::cancelSleepTimer)
            }
        }
        val panelCard: @Composable ColumnScope.(NowPlayingPanel, Modifier, Boolean) -> Unit = { shown, modifier, fill ->
            // Lyrics sit on the cover's colour.
            val lyricsCard = shown == NowPlayingPanel.Lyrics && lyrics is LyricsState.Ready
            PlayerPanel(color = if (lyricsCard) lyricsCardColor(cover) else null, modifier = modifier, fill = fill) {
                when (shown) {
                    NowPlayingPanel.Lyrics -> LyricsView(lyrics, progress.positionMs, viewModel::seekTo, viewModel::retryLyrics)
                    NowPlayingPanel.Queue -> QueueView(state, onJump = viewModel::jumpTo, onRemove = viewModel::removeAt)
                    NowPlayingPanel.Sound -> AudioPanel(
                        settings = audio,
                        applied = appliedGain,
                        onReplayGain = viewModel::setReplayGain,
                        onPreamp = viewModel::setPreamp,
                        onPreventClipping = viewModel::setPreventClipping,
                        onCrossfade = viewModel::setCrossfade,
                    ) {
                        AudioLabSections(output, lab, headphoneSearch, labViewModel)
                        SoundCard(R.string.music_signal_title, hint = null) { SignalRows(current, output, processing, downloaded) }
                    }
                }
            }
        }
        NowPlayingLayout(
            bar = { NowPlayingBar(current, onClose, onAlbumClick, onArtistClick, addToPlaylist) },
            main = {
                NowPlayingCover(current.artworkUrl)
                NowPlayingTitle(current, onArtistClick, addToPlaylist, Modifier.padding(top = 24.dp))
                meta()
                controls()
            },
            side = {
                val shown = panel ?: NowPlayingPanel.Lyrics
                PanelTabs(NowPlayingPanel.entries.map { it to stringResource(it.label()) }, shown) { panel = it }
                panelCard(shown, Modifier, isWideLayout())
            },
            compact = {
                BackHandler(enabled = panel != null) { panel = null }
                // Only opening or closing a panel animates, not moving between them.
                AnimatedContent(targetState = panel, contentKey = { it == null }, modifier = Modifier.weight(1f), label = "panel") { shown ->
                    Column(modifier = Modifier.fillMaxSize()) {
                        if (shown == null) {
                            NowPlayingFittedCover(current.artworkUrl, Modifier.weight(1f))
                            NowPlayingTitle(current, onArtistClick, addToPlaylist, Modifier.padding(top = 24.dp))
                            meta()
                        } else {
                            NowPlayingHeader(current, onArtistClick, addToPlaylist)
                            panelCard(shown, Modifier.padding(top = 16.dp, bottom = 12.dp), true)
                        }
                    }
                }
                controls()
                PanelIconTabs(
                    options = NowPlayingPanel.entries.map { Triple(it, it.icon(), stringResource(it.label())) },
                    selected = panel,
                    onSelect = { panel = if (panel == it) null else it },
                    modifier = Modifier.align(Alignment.CenterHorizontally),
                )
            },
        )
    }
}

private fun NowPlayingPanel.label(): Int = when (this) {
    NowPlayingPanel.Lyrics -> R.string.music_player_lyrics
    NowPlayingPanel.Queue -> R.string.music_player_queue
    NowPlayingPanel.Sound -> R.string.music_player_sound
}

private fun NowPlayingPanel.icon(): ImageVector = when (this) {
    NowPlayingPanel.Lyrics -> LucideIcons.Lyrics
    NowPlayingPanel.Queue -> LucideIcons.QueueMusic
    NowPlayingPanel.Sound -> LucideIcons.Tune
}
