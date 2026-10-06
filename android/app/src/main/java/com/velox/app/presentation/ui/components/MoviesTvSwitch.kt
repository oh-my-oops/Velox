package com.velox.app.presentation.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.presentation.navigation.MoviesTvSection
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.VeloxTheme

// Movies and Series share the Movies & TV tab; this sits in their top bar.
@Composable
fun MoviesTvSwitch(
    selected: MoviesTvSection,
    onSelect: (MoviesTvSection) -> Unit,
    modifier: Modifier = Modifier,
) {
    Row(
        modifier = modifier.selectableGroup(),
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        MoviesTvSection.entries.forEach { section ->
            val on = section == selected
            Box(
                modifier = Modifier
                    .height(34.dp)
                    .clip(CircleShape)
                    .background(if (on) NetflixWhite else NetflixGray)
                    .selectable(selected = on, role = Role.Tab, onClick = { onSelect(section) })
                    .padding(horizontal = 16.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    text = stringResource(if (section == MoviesTvSection.Movies) R.string.nav_movies else R.string.nav_series),
                    color = if (on) NetflixBlack else NetflixWhite,
                    fontSize = 14.sp,
                    fontWeight = if (on) FontWeight.SemiBold else FontWeight.Medium,
                    maxLines = 1,
                )
            }
        }
    }
}

@Preview
@Composable
private fun MoviesTvSwitchPreview() {
    VeloxTheme {
        MoviesTvSwitch(selected = MoviesTvSection.Movies, onSelect = {})
    }
}
