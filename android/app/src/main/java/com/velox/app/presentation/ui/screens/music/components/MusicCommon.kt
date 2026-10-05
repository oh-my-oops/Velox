package com.velox.app.presentation.ui.screens.music.components

import android.widget.Toast
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.LinkAnnotation
import androidx.compose.ui.text.SpanStyle
import androidx.compose.ui.text.TextLinkStyles
import androidx.compose.ui.text.buildAnnotatedString
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.withLink
import androidx.compose.ui.text.withStyle
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import coil.compose.AsyncImage
import com.velox.app.R
import com.velox.app.domain.model.ImageResource
import com.velox.app.presentation.ui.components.ActionMenu
import com.velox.app.presentation.ui.components.ActionMenuItem
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.components.ResponsiveImage
import com.velox.app.presentation.ui.components.player.formatTime
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import kotlinx.coroutines.flow.Flow

private val CoverShape = RoundedCornerShape(6.dp)

// Square album art, or a round artist photo, with an icon standing in when
// there is no image.
@Composable
fun MusicCover(image: ImageResource?, modifier: Modifier = Modifier, round: Boolean = false) {
    Box(
        modifier = modifier
            .aspectRatio(1f)
            .clip(if (round) CircleShape else CoverShape)
            .background(NetflixGray),
        contentAlignment = Alignment.Center,
    ) {
        if (image == null) {
            CoverPlaceholder(if (round) LucideIcons.Mic else LucideIcons.Album)
        } else {
            ResponsiveImage(data = image, contentDescription = null, modifier = Modifier.fillMaxSize())
        }
    }
}

// A playlist's first album covers as a 2×2 mosaic.
@Composable
fun PlaylistCover(covers: List<ImageResource>, modifier: Modifier = Modifier) {
    when {
        covers.isEmpty() -> Box(
            modifier = modifier.aspectRatio(1f).clip(CoverShape).background(NetflixGray),
            contentAlignment = Alignment.Center,
        ) {
            CoverPlaceholder(LucideIcons.QueueMusic)
        }
        covers.size < 4 -> MusicCover(covers.first(), modifier)
        else -> Column(modifier = modifier.aspectRatio(1f).clip(CoverShape).background(NetflixGray)) {
            covers.take(4).chunked(2).forEach { row ->
                Row(modifier = Modifier.weight(1f)) {
                    row.forEach { cover ->
                        ResponsiveImage(
                            data = cover,
                            contentDescription = null,
                            modifier = Modifier.weight(1f).fillMaxHeight(),
                        )
                    }
                }
            }
        }
    }
}

// Cover art by URL, for queue entries (which carry no image metadata).
@Composable
fun MusicArtwork(url: String?, modifier: Modifier = Modifier) {
    Box(
        modifier = modifier.aspectRatio(1f).clip(CoverShape).background(NetflixGray),
        contentAlignment = Alignment.Center,
    ) {
        if (url == null) {
            CoverPlaceholder(LucideIcons.Album)
        } else {
            AsyncImage(
                model = url,
                contentDescription = null,
                contentScale = ContentScale.Crop,
                modifier = Modifier.fillMaxSize(),
            )
        }
    }
}

@Composable
private fun CoverPlaceholder(icon: ImageVector) {
    Icon(icon, contentDescription = null, tint = NetflixLightGray, modifier = Modifier.fillMaxSize(0.33f))
}

@Composable
fun MusicLoading(modifier: Modifier = Modifier) {
    Box(modifier = modifier.fillMaxWidth().height(192.dp), contentAlignment = Alignment.Center) {
        CircularProgressIndicator(color = NetflixRed)
    }
}

// An empty or error state: icon and text, with a retry button for errors.
@Composable
fun MusicMessage(
    icon: ImageVector,
    text: String,
    modifier: Modifier = Modifier,
    onRetry: (() -> Unit)? = null,
) {
    Column(
        modifier = modifier
            .fillMaxWidth()
            .padding(16.dp)
            .clip(RoundedCornerShape(8.dp))
            .background(NetflixDark)
            .padding(horizontal = 24.dp, vertical = 40.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icon, contentDescription = null, tint = NetflixLightGray, modifier = Modifier.size(40.dp))
        Text(text, color = NetflixLightGray, fontSize = 14.sp, textAlign = TextAlign.Center)
        if (onRetry != null) {
            TextButton(onClick = onRetry) {
                Text(stringResource(R.string.music_retry), color = NetflixWhite, fontWeight = FontWeight.SemiBold)
            }
        }
    }
}

// The album, artist and playlist screens: a back button over the content.
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun MusicDetailScaffold(onBack: () -> Unit, content: @Composable () -> Unit) {
    Scaffold(
        topBar = {
            TopAppBar(
                title = {},
                navigationIcon = {
                    IconButton(onClick = onBack) {
                        Icon(LucideIcons.ArrowBack, contentDescription = stringResource(R.string.music_back), tint = NetflixWhite)
                    }
                },
                colors = TopAppBarDefaults.topAppBarColors(containerColor = NetflixBlack),
            )
        },
        containerColor = NetflixBlack,
    ) { padding ->
        Box(modifier = Modifier.fillMaxSize().padding(padding)) { content() }
    }
}

// The top of the album, artist and playlist screens.
@Composable
fun MusicDetailHeader(
    art: @Composable () -> Unit,
    eyebrow: String,
    title: String,
    meta: @Composable () -> Unit,
    actions: @Composable RowScope.() -> Unit,
) {
    Column(
        modifier = Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 8.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(modifier = Modifier.width(200.dp)) { art() }
        Spacer(modifier = Modifier.height(20.dp))
        Text(
            text = eyebrow.uppercase(),
            color = NetflixLightGray,
            fontSize = 12.sp,
            fontWeight = FontWeight.SemiBold,
            letterSpacing = 2.sp,
        )
        Spacer(modifier = Modifier.height(8.dp))
        Text(
            text = title,
            color = NetflixWhite,
            fontSize = 26.sp,
            lineHeight = 32.sp,
            fontWeight = FontWeight.Bold,
            textAlign = TextAlign.Center,
        )
        Spacer(modifier = Modifier.height(8.dp))
        meta()
        Spacer(modifier = Modifier.height(16.dp))
        Row(
            horizontalArrangement = Arrangement.spacedBy(12.dp),
            verticalAlignment = Alignment.CenterVertically,
            content = actions,
        )
    }
}

// "Artist · 2001 · 12 songs": the lead in bold, a link when it has a click.
@Composable
fun MusicMeta(lead: String?, onLeadClick: (() -> Unit)?, rest: List<String>) {
    val text = buildAnnotatedString {
        if (!lead.isNullOrEmpty()) {
            val style = SpanStyle(color = NetflixWhite, fontWeight = FontWeight.SemiBold)
            if (onLeadClick != null) {
                withLink(LinkAnnotation.Clickable("lead", TextLinkStyles(style)) { onLeadClick() }) { append(lead) }
            } else {
                withStyle(style) { append(lead) }
            }
        }
        rest.forEach { part ->
            if (length > 0) append(" · ")
            append(part)
        }
    }
    Text(text = text, color = NetflixLightGray, fontSize = 14.sp, textAlign = TextAlign.Center)
}

@Composable
fun MusicPlayButtons(onPlay: () -> Unit, onShuffle: () -> Unit, enabled: Boolean = true) {
    Button(
        onClick = onPlay,
        enabled = enabled,
        colors = ButtonDefaults.buttonColors(containerColor = NetflixRed, contentColor = NetflixWhite),
    ) {
        Icon(LucideIcons.PlayArrow, contentDescription = null, modifier = Modifier.size(20.dp))
        Spacer(modifier = Modifier.width(6.dp))
        Text(stringResource(R.string.music_action_play), fontWeight = FontWeight.SemiBold)
    }
    Button(
        onClick = onShuffle,
        enabled = enabled,
        colors = ButtonDefaults.buttonColors(
            containerColor = Color.White.copy(alpha = 0.1f),
            contentColor = NetflixWhite,
        ),
    ) {
        Icon(LucideIcons.Shuffle, contentDescription = null, modifier = Modifier.size(18.dp))
        Spacer(modifier = Modifier.width(6.dp))
        Text(stringResource(R.string.music_action_shuffle), fontWeight = FontWeight.SemiBold)
    }
}

// A "⋮" button opening a menu.
@Composable
fun MusicMoreButton(items: List<ActionMenuItem>, modifier: Modifier = Modifier) {
    var expanded by remember { mutableStateOf(false) }
    Box(modifier = modifier) {
        IconButton(onClick = { expanded = true }) {
            Icon(
                LucideIcons.MoreVert,
                contentDescription = stringResource(R.string.music_action_more),
                tint = NetflixLightGray,
            )
        }
        ActionMenu(expanded = expanded, onDismiss = { expanded = false }, items = items)
    }
}

fun menuItem(label: String, icon: ImageVector, danger: Boolean = false, onClick: () -> Unit): ActionMenuItem =
    ActionMenuItem.Custom(label = label, icon = icon, onClick = onClick, danger = danger)

// Shows a view model's one-shot messages as toasts.
@Composable
fun MusicMessages(messages: Flow<Int>) {
    val context = LocalContext.current
    LaunchedEffect(messages) {
        messages.collect { Toast.makeText(context, it, Toast.LENGTH_SHORT).show() }
    }
}

// m:ss, or h:mm:ss past an hour.
fun formatSeconds(seconds: Double): String = formatTime((seconds * 1000).toLong())

@StringRes
fun sortLabel(sort: String): Int = when (sort) {
    "artist" -> R.string.music_sort_artist
    "album" -> R.string.music_sort_album
    "year" -> R.string.music_sort_year
    "added" -> R.string.music_sort_added
    else -> R.string.music_sort_title
}
