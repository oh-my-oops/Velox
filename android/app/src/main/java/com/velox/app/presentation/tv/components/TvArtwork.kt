package com.velox.app.presentation.tv.components

import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.layout.ContentScale
import coil.compose.AsyncImage
import com.velox.app.domain.model.ImageResource
import com.velox.app.presentation.ui.components.ResponsiveImage

/**
 * Server artwork. Current servers only send the responsive [image];
 * the plain [url] (posterPath and friends) is for older servers and channel logos.
 */
@Composable
fun TvArtwork(
    image: ImageResource?,
    url: String?,
    contentDescription: String?,
    modifier: Modifier = Modifier,
) {
    if (image != null) {
        ResponsiveImage(data = image, contentDescription = contentDescription, modifier = modifier)
    } else {
        AsyncImage(model = url, contentDescription = contentDescription, contentScale = ContentScale.Crop, modifier = modifier)
    }
}
