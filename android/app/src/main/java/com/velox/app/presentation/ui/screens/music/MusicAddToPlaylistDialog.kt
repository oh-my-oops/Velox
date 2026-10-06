package com.velox.app.presentation.ui.screens.music

import android.widget.Toast
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalResources
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.velox.app.R
import com.velox.app.domain.model.music.MusicPlaylist
import com.velox.app.presentation.ui.screens.music.components.MusicLoading
import com.velox.app.presentation.ui.screens.music.components.PlaylistCover
import com.velox.app.presentation.viewmodel.music.AddToPlaylistResult
import com.velox.app.presentation.viewmodel.music.MusicAddToPlaylistViewModel
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

// Adds tracks to an existing playlist or a new one, or (without tracks) names
// a new, empty playlist. Shown as a dialog destination, so it can be opened
// from any music screen.
@Composable
fun MusicAddToPlaylistDialog(onDismiss: () -> Unit, viewModel: MusicAddToPlaylistViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val context = LocalContext.current
    val resources = LocalResources.current
    var name by rememberSaveable { mutableStateOf("") }

    LaunchedEffect(viewModel) {
        viewModel.results.collect { result ->
            when (result) {
                is AddToPlaylistResult.Added -> {
                    val text = resources.getString(R.string.music_playlist_added, result.playlistName)
                    Toast.makeText(context, text, Toast.LENGTH_SHORT).show()
                    onDismiss()
                }
                is AddToPlaylistResult.Created -> {
                    val text = resources.getString(R.string.music_playlist_created, result.playlistName)
                    Toast.makeText(context, text, Toast.LENGTH_SHORT).show()
                    onDismiss()
                }
                AddToPlaylistResult.Failed ->
                    Toast.makeText(context, R.string.music_action_failed, Toast.LENGTH_SHORT).show()
            }
        }
    }

    Surface(shape = RoundedCornerShape(12.dp), color = NetflixDark) {
        Column(modifier = Modifier.padding(20.dp)) {
            val title = if (viewModel.createOnly) R.string.music_action_new_playlist else R.string.music_action_add_to_playlist
            Text(
                text = stringResource(title),
                color = NetflixWhite,
                fontSize = 18.sp,
                fontWeight = FontWeight.Bold,
            )
            Spacer(modifier = Modifier.height(16.dp))
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                OutlinedTextField(
                    value = name,
                    onValueChange = { name = it.take(MAX_NAME_LENGTH) },
                    placeholder = { Text(stringResource(R.string.music_playlist_name), color = NetflixLightGray) },
                    singleLine = true,
                    colors = musicTextFieldColors(),
                    modifier = Modifier.weight(1f),
                )
                Button(
                    onClick = { viewModel.create(name) },
                    enabled = name.isNotBlank() && !state.busy,
                    colors = ButtonDefaults.buttonColors(containerColor = NetflixRed, contentColor = NetflixWhite),
                ) {
                    Text(stringResource(R.string.music_action_create))
                }
            }
            val playlists = state.playlists
            if (!viewModel.createOnly) {
                Spacer(modifier = Modifier.height(12.dp))
                if (playlists == null) {
                    MusicLoading(Modifier.height(96.dp))
                } else {
                    LazyColumn(modifier = Modifier.heightIn(max = 320.dp)) {
                        items(playlists, key = { it.id }) { playlist ->
                            PlaylistOption(playlist, enabled = !state.busy, onClick = { viewModel.add(playlist) })
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun PlaylistOption(playlist: MusicPlaylist, enabled: Boolean, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(6.dp))
            .clickable(enabled = enabled, onClick = onClick)
            .padding(vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        PlaylistCover(playlist.covers, Modifier.size(44.dp))
        Column {
            Text(playlist.name, color = NetflixWhite, fontSize = 14.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(
                pluralStringResource(R.plurals.music_count_songs, playlist.trackCount, playlist.trackCount),
                color = NetflixLightGray,
                fontSize = 12.sp,
            )
        }
    }
}
