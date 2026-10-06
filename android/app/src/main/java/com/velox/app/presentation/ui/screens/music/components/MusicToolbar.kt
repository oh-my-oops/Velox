package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.FlowRowScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.MusicQuality
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.ui.theme.MusicFill
import com.velox.app.ui.theme.TextSecondary

// The row above a library list (.toolbar): it wraps on narrow screens.
@OptIn(ExperimentalLayoutApi::class)
@Composable
fun MusicToolbar(modifier: Modifier = Modifier, gutter: Dp = musicGutter(), content: @Composable FlowRowScope.() -> Unit) {
    FlowRow(
        modifier = modifier.fillMaxWidth().padding(start = gutter, end = gutter, top = 4.dp, bottom = 18.dp),
        horizontalArrangement = Arrangement.spacedBy(10.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
        content = content,
    )
}

// The search field of the library lists (.lib-search).
@Composable
fun MusicSearchBox(query: String, onQueryChange: (String) -> Unit, modifier: Modifier = Modifier) {
    val keyboard = LocalSoftwareKeyboardController.current
    BasicTextField(
        value = query,
        onValueChange = onQueryChange,
        modifier = modifier.width(240.dp).height(36.dp),
        singleLine = true,
        textStyle = TextStyle(color = Color.White, fontSize = 13.sp),
        cursorBrush = SolidColor(Color.White),
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
        keyboardActions = KeyboardActions(onSearch = { keyboard?.hide() }),
        decorationBox = { field ->
            Row(
                modifier = Modifier
                    .fillMaxSize()
                    .clip(RoundedCornerShape(6.dp))
                    .background(MusicFill)
                    .padding(start = 12.dp, end = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Icon(LucideIcons.Search, contentDescription = null, tint = TextSecondary, modifier = Modifier.size(16.dp))
                Box(modifier = Modifier.weight(1f), contentAlignment = Alignment.CenterStart) {
                    if (query.isEmpty()) Text(stringResource(R.string.music_search), color = TextSecondary, fontSize = 13.sp, maxLines = 1)
                    field()
                }
                if (query.isNotEmpty()) {
                    MusicIconButton(
                        icon = LucideIcons.Close,
                        contentDescription = stringResource(R.string.music_clear_search),
                        onClick = { onQueryChange("") },
                        size = 28.dp,
                        iconSize = 16.dp,
                        tint = TextSecondary,
                    )
                }
            }
        },
    )
}

// Every format, lossless, Hi-Res.
@Composable
fun qualityOptions(): List<Pair<MusicQuality?, String>> = listOf(
    null to stringResource(R.string.music_quality_all),
    MusicQuality.Lossless to stringResource(R.string.music_quality_lossless),
    MusicQuality.HiRes to stringResource(R.string.music_quality_hires),
)

// Server sort keys with their labels.
@Composable
fun sortOptions(vararg sorts: String): List<Pair<String, String>> = sorts.map { it to stringResource(sortLabel(it)) }
