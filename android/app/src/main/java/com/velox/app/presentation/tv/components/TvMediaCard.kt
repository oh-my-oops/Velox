package com.velox.app.presentation.tv.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.Card
import androidx.tv.material3.CardDefaults
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Text
import com.velox.app.domain.model.ImageResource
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.SurfaceDark
import com.velox.app.ui.theme.TextPrimary
import com.velox.app.ui.theme.TextSecondary

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
fun TvMediaCard(
    title: String,
    posterPath: String?,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    isLandscape: Boolean = false,
    image: ImageResource? = null,
    subtitle: String? = null,
    progress: Float? = null,
) {
    Card(
        onClick = onClick,
        modifier = modifier
            .width(if (isLandscape) 280.dp else 160.dp)
            .padding(8.dp),
        scale = CardDefaults.scale(focusedScale = 1.05f),
        border = CardDefaults.border(
            focusedBorder = androidx.tv.material3.Border(
                border = androidx.compose.foundation.BorderStroke(3.dp, androidx.compose.ui.graphics.Color.White),
                shape = androidx.compose.foundation.shape.RoundedCornerShape(8.dp)
            )
        )
    ) {
        Box(
            modifier = Modifier
                .fillMaxWidth()
                .aspectRatio(if (isLandscape) 16f / 9f else 2f / 3f)
                .background(SurfaceDark)
        ) {
            val hasArtwork = image != null || posterPath != null
            if (hasArtwork) {
                TvArtwork(image = image, url = posterPath, contentDescription = title, modifier = Modifier.fillMaxSize())
            }
            // Backdrops carry no title, and a card without artwork would be a blank box.
            if (isLandscape || !hasArtwork) {
                Column(
                    modifier = Modifier
                        .align(Alignment.BottomStart)
                        .fillMaxWidth()
                        .background(Brush.verticalGradient(listOf(Color.Transparent, NetflixBlack)))
                        .padding(8.dp)
                ) {
                    Text(
                        text = title,
                        color = TextPrimary,
                        fontSize = 14.sp,
                        maxLines = 2,
                        overflow = TextOverflow.Ellipsis
                    )
                    if (subtitle != null) {
                        Text(text = subtitle, color = TextSecondary, fontSize = 12.sp, maxLines = 1)
                    }
                }
            }
            // How much has been watched: a red bar on a gray track, as on the web's Continue Watching.
            if (progress != null) {
                Box(
                    modifier = Modifier
                        .align(Alignment.BottomStart)
                        .fillMaxWidth()
                        .height(4.dp)
                        .background(NetflixGray)
                ) {
                    Box(
                        modifier = Modifier
                            .fillMaxWidth(progress.coerceIn(0f, 1f))
                            .fillMaxHeight()
                            .background(NetflixRed)
                    )
                }
            }
        }
    }
}
