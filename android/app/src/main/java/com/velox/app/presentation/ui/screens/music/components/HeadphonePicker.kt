package com.velox.app.presentation.ui.screens.music.components

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.music.AudioLab
import com.velox.app.domain.model.music.Headphone
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.music.AudioLabActions
import com.velox.app.presentation.viewmodel.music.HeadphoneSearch
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.TextSecondary

// HeadphonePicker finds a headphone model to load its AutoEq profile, or
// shows the one chosen.
@Composable
fun HeadphonePicker(lab: AudioLab, search: HeadphoneSearch, actions: AudioLabActions) {
    val headphone = lab.headphone
    if (headphone != null && !search.open) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    headphone.name,
                    color = NetflixWhite,
                    fontSize = 13.sp,
                    fontWeight = FontWeight.Bold,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    stringResource(R.string.music_eq_measured_by, headphone.source),
                    color = TextSecondary,
                    fontSize = 12.sp,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }
            LabButton(R.string.music_eq_change, enabled = lab.eq, onClick = { actions.setSearchOpen(true) })
        }
        return
    }
    val keyboard = LocalSoftwareKeyboardController.current
    Row(verticalAlignment = Alignment.CenterVertically) {
        OutlinedTextField(
            value = search.query,
            onValueChange = actions::setQuery,
            enabled = lab.eq,
            modifier = Modifier.weight(1f),
            placeholder = { Text(stringResource(R.string.music_eq_search), color = NetflixLightGray, maxLines = 1) },
            leadingIcon = { Icon(LucideIcons.Search, contentDescription = null, tint = NetflixLightGray) },
            keyboardOptions = KeyboardOptions(imeAction = ImeAction.Search),
            keyboardActions = KeyboardActions(onSearch = { keyboard?.hide() }),
            colors = OutlinedTextFieldDefaults.colors(
                focusedTextColor = NetflixWhite,
                unfocusedTextColor = NetflixWhite,
                focusedBorderColor = NetflixRed,
                unfocusedBorderColor = NetflixGray,
                cursorColor = NetflixRed,
            ),
            singleLine = true,
            shape = RoundedCornerShape(8.dp),
        )
        if (headphone != null) {
            TextButton(onClick = { actions.setSearchOpen(false) }) {
                Text(stringResource(R.string.music_eq_cancel), color = NetflixLightGray)
            }
        }
    }
    val status = when {
        search.query.isBlank() -> stringResource(R.string.music_eq_choose)
        search.searching -> stringResource(R.string.music_eq_searching)
        search.error == null && search.results.isEmpty() -> stringResource(R.string.music_eq_no_results)
        else -> null
    }
    status?.let { Text(it, color = NetflixLightGray, fontSize = 14.sp) }
    search.error?.let { Text(it, color = NetflixRed, fontSize = 14.sp) }
    if (search.query.isNotBlank() && search.results.isNotEmpty()) {
        Column(modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(8.dp)).background(NetflixWhite.copy(alpha = 0.05f))) {
            search.results.forEach { result -> HeadphoneRow(result, search.choosing, enabled = lab.eq, onClick = actions::choose) }
        }
    }
}

@Composable
private fun HeadphoneRow(headphone: Headphone, choosing: String?, enabled: Boolean, onClick: (Headphone) -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .heightIn(min = 48.dp)
            .background(if (choosing == headphone.path) NetflixWhite.copy(alpha = 0.1f) else Color.Transparent)
            .clickable(enabled = enabled && choosing == null) { onClick(headphone) }
            .padding(horizontal = 12.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Text(
            headphone.name,
            color = NetflixWhite,
            fontSize = 14.sp,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        Text(
            headphone.rig?.let { "${headphone.source} · $it" } ?: headphone.source,
            color = NetflixLightGray,
            fontSize = 12.sp,
            maxLines = 1,
        )
    }
}
