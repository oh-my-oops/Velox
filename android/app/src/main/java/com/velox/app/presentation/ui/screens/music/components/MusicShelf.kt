package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp

// A titled section, 28dp under the one before it (.sec).
@Composable
fun MusicSection(title: String, onSeeAll: (() -> Unit)? = null, content: @Composable () -> Unit) {
    Column(modifier = Modifier.padding(top = 28.dp)) {
        SectionHeader(title = title, onSeeAll = onSeeAll)
        content()
    }
}

// A row of cards that scrolls sideways (.shelf).
@Composable
fun MusicShelf(content: LazyListScope.() -> Unit) {
    LazyRow(
        contentPadding = PaddingValues(start = musicGutter(), end = musicGutter(), bottom = 4.dp),
        horizontalArrangement = Arrangement.spacedBy(18.dp),
        content = content,
    )
}
