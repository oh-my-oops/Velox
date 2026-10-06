package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.FlowRowScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.asPaddingValues
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBars
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.ImageResource
import com.velox.app.domain.model.music.MusicQuality
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.music.MusicDetailState
import com.velox.app.ui.theme.MusicAccent
import com.velox.app.ui.theme.MusicBackground
import com.velox.app.ui.theme.MusicDimens
import com.velox.app.ui.theme.TextSecondary
import kotlin.math.min

// The bar above an album, artist or playlist: back, title and play button.
private val BAR_HEIGHT = 66.dp

// The bar turns solid, with title and play button, past this much scrolling.
private val SCROLLED = 220.dp

// An album, artist or playlist page (.album): a glow in the cover's colour
// behind the hero, under a bar whose title and play button fade in once the
// hero has scrolled away. barAction is that play button.
@Composable
fun MusicDetailPage(
    title: String,
    color: Color,
    onBack: () -> Unit,
    listState: LazyListState,
    barAction: (@Composable () -> Unit)? = null,
    content: LazyListScope.() -> Unit,
) {
    val scrolledPx = with(LocalDensity.current) { SCROLLED.roundToPx() }
    val scrolled by remember(listState) {
        derivedStateOf { listState.firstVisibleItemIndex > 0 || listState.firstVisibleItemScrollOffset > scrolledPx }
    }
    val top = WindowInsets.statusBars.asPaddingValues().calculateTopPadding() + BAR_HEIGHT
    Box(modifier = Modifier.fillMaxSize().background(MusicBackground)) {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .height(MusicDimens.DetailTint)
                .graphicsLayer {
                    val offset = if (listState.firstVisibleItemIndex == 0) listState.firstVisibleItemScrollOffset else Int.MAX_VALUE
                    translationY = -offset.coerceAtMost(size.height.toInt()).toFloat()
                }
                .background(detailTint(color)),
        )
        LazyColumn(
            state = listState,
            modifier = Modifier.fillMaxSize(),
            contentPadding = PaddingValues(top = top, bottom = 48.dp),
            content = content,
        )
        DetailBar(title, color, scrolled, onBack, barAction)
    }
}

// The page's one item while it isn't ready: loading, not found or failed.
fun LazyListScope.detailStatus(state: MusicDetailState<*>, icon: ImageVector, onRetry: () -> Unit) {
    when (state) {
        MusicDetailState.Loading -> item { MusicLoading() }
        MusicDetailState.NotFound -> item { MusicMessage(icon, stringResource(R.string.music_not_found)) }
        MusicDetailState.Failed -> item { MusicMessage(icon, stringResource(R.string.music_load_failed), onRetry = onRetry) }
        is MusicDetailState.Ready -> Unit
    }
}

@Composable
private fun DetailBar(title: String, color: Color, scrolled: Boolean, onBack: () -> Unit, action: (@Composable () -> Unit)?) {
    val background by animateColorAsState(if (scrolled) detailBarColor(color) else Color.Transparent, tween(250), label = "bar")
    val shown by animateFloatAsState(if (scrolled) 1f else 0f, tween(200), label = "barContent")
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(background)
            .statusBarsPadding()
            .padding(start = musicGutter() - 8.dp, end = musicGutter(), top = 8.dp, bottom = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Box(
            modifier = Modifier
                .size(40.dp)
                .clip(CircleShape)
                .background(Color.Black.copy(alpha = 0.3f))
                .clickable(role = Role.Button, onClick = onBack),
            contentAlignment = Alignment.Center,
        ) {
            Icon(
                imageVector = LucideIcons.ArrowBack,
                contentDescription = stringResource(R.string.music_back),
                tint = Color.White,
                modifier = Modifier.size(22.dp),
            )
        }
        Text(
            text = title,
            color = Color.White,
            fontSize = 17.sp,
            fontWeight = FontWeight.Bold,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f).graphicsLayer { alpha = shown },
        )
        // Hidden, it keeps its room but takes no taps.
        Box(
            modifier = Modifier.size(48.dp).graphicsLayer {
                alpha = shown
                scaleX = 0.8f + 0.2f * shown
                scaleY = 0.8f + 0.2f * shown
            },
        ) {
            if (scrolled && action != null) action()
        }
    }
}

// Cover, kind ("Album" and its badge), big title, a line of facts and the
// audio format (.album-head). Side by side on a tablet.
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun DetailHero(
    kind: String,
    title: String,
    art: @Composable (Modifier) -> Unit,
    modifier: Modifier = Modifier,
    quality: MusicQuality? = null,
    format: String? = null,
    round: Boolean = false, // an artist's photo
    meta: @Composable FlowRowScope.() -> Unit,
) {
    val wide = isWideLayout()
    val artShape = if (round) CircleShape else RoundedCornerShape(MusicDimens.CoverRadius)
    val screenWidth = LocalConfiguration.current.screenWidthDp
    val info = @Composable { infoModifier: Modifier ->
        Column(modifier = infoModifier) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                Text(kind, color = Color.White, fontSize = 13.sp, fontWeight = FontWeight.SemiBold)
                QualityBadge(quality)
            }
            val size = (screenWidth * 0.052f).coerceIn(32f, 72f)
            Text(
                text = title,
                color = Color.White,
                fontSize = size.sp,
                lineHeight = (size * 0.98f).sp,
                fontWeight = FontWeight.ExtraBold,
                letterSpacing = (-0.04f * size).sp,
                modifier = Modifier.padding(top = 8.dp, bottom = 14.dp),
            )
            FlowRow(
                horizontalArrangement = Arrangement.spacedBy(6.dp),
                verticalArrangement = Arrangement.spacedBy(4.dp),
                content = meta,
            )
            format?.let { Text(it, color = TextSecondary, fontSize = 13.sp, modifier = Modifier.padding(top = 8.dp)) }
        }
    }
    val gutter = musicGutter()
    if (wide) {
        Row(
            modifier = modifier.fillMaxWidth().padding(start = gutter, end = gutter, top = 12.dp, bottom = 22.dp),
            verticalAlignment = Alignment.Bottom,
            horizontalArrangement = Arrangement.spacedBy(28.dp),
        ) {
            art(Modifier.width(232.dp).shadow(24.dp, artShape))
            info(Modifier.weight(1f))
        }
    } else {
        Column(
            modifier = modifier.fillMaxWidth().padding(start = gutter, end = gutter, top = 4.dp, bottom = 22.dp),
            verticalArrangement = Arrangement.spacedBy(20.dp),
        ) {
            val width = min(screenWidth * 0.64f, 280f).dp
            art(Modifier.width(width).align(Alignment.CenterHorizontally).shadow(24.dp, artShape))
            info(Modifier.fillMaxWidth())
        }
    }
}

// The artist in a hero's facts: a small round photo and the name in bold.
@Composable
fun HeroArtist(name: String, image: ImageResource?, onClick: (() -> Unit)?) {
    Row(
        modifier = Modifier
            .clip(RoundedCornerShape(13.dp))
            .then(if (onClick != null) Modifier.clickable(role = Role.Button, onClick = onClick) else Modifier),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        MusicCover(image, Modifier.size(26.dp), round = true)
        Text(name, color = Color.White, fontSize = 14.sp, fontWeight = FontWeight.Bold, maxLines = 1)
    }
}

// One fact after a dot: "• 2023".
@Composable
fun HeroFact(text: String, dot: Boolean = true) {
    Row(horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        if (dot) Text("•", color = TextSecondary, fontSize = 14.sp)
        Text(text, color = TextSecondary, fontSize = 14.sp)
    }
}

// Icon buttons on the left, then shuffle and the big play button
// (.album-actions).
@Composable
fun DetailActions(
    playing: Boolean,
    shuffle: Boolean,
    onPlay: () -> Unit,
    onShuffle: () -> Unit,
    enabled: Boolean = true,
    leading: @Composable RowScope.() -> Unit = {},
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(start = musicGutter() - 8.dp, end = musicGutter(), bottom = 18.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        leading()
        Spacer(modifier = Modifier.weight(1f))
        MusicIconButton(
            icon = LucideIcons.Shuffle,
            contentDescription = stringResource(R.string.music_player_shuffle),
            onClick = onShuffle,
            size = 44.dp,
            tint = if (shuffle) MusicAccent else TextSecondary,
        )
        PlayFab(playing = playing, onClick = onPlay, modifier = Modifier.padding(start = 8.dp), enabled = enabled)
    }
}

// An icon button of the actions row: 44dp, grey.
@Composable
fun DetailActionButton(icon: ImageVector, label: String, onClick: () -> Unit) {
    MusicIconButton(icon = icon, contentDescription = label, onClick = onClick, size = 44.dp, tint = TextSecondary)
}

// The small play button of the bar.
@Composable
fun BarPlayButton(playing: Boolean, onClick: () -> Unit) {
    PlayFab(playing = playing, onClick = onClick, size = 48.dp)
}
