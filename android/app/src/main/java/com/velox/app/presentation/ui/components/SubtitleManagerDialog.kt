package com.velox.app.presentation.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.presentation.viewmodel.ManagedSubtitleUi
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

/**
 * Lists a title's subtitles and lets the user remove the ones that are theirs.
 *
 * Which those are is not decided here: each row carries isOwnUpload straight
 * from the server, so the dialog never has to reason about ownership.
 */
@Composable
fun SubtitleManagerDialog(
    subtitles: List<ManagedSubtitleUi>,
    isLoading: Boolean,
    deletingId: Int?,
    deleteError: String?,
    onDelete: (Int) -> Unit,
    onDismiss: () -> Unit,
) {
    // Kept by id, not by position: the list reloads after every delete.
    var pendingDelete by remember { mutableStateOf<ManagedSubtitleUi?>(null) }

    pendingDelete?.let { target ->
        AlertDialog(
            onDismissRequest = { pendingDelete = null },
            containerColor = Color(0xFF1A1A1A),
            title = { Text("Delete subtitle", color = NetflixWhite) },
            text = {
                Text(
                    text = "“${target.displayName()}” will be removed. This cannot be undone.",
                    color = NetflixWhite.copy(alpha = 0.7f),
                    fontSize = 14.sp,
                )
            },
            confirmButton = {
                TextButton(onClick = {
                    onDelete(target.id)
                    pendingDelete = null
                }) {
                    Text("Delete", color = NetflixRed)
                }
            },
            dismissButton = {
                TextButton(onClick = { pendingDelete = null }) {
                    Text("Cancel", color = NetflixWhite.copy(alpha = 0.7f))
                }
            },
        )
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color(0xFF1A1A1A),
        title = { Text("Subtitles", color = NetflixWhite) },
        text = {
            Column {
                // A failed delete is reported here rather than in a snackbar: this
                // dialog stays open afterwards and would cover one. Success says
                // itself — the row disappears.
                deleteError?.let {
                    Text(
                        text = it,
                        color = NetflixRed,
                        fontSize = 13.sp,
                        modifier = Modifier.padding(bottom = 12.dp),
                    )
                }

                when {
                    isLoading -> Row(
                        modifier = Modifier.fillMaxWidth().padding(vertical = 24.dp),
                        horizontalArrangement = Arrangement.Center,
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        CircularProgressIndicator(color = NetflixRed, modifier = Modifier.size(24.dp))
                    }

                    subtitles.isEmpty() -> Text(
                        text = "No subtitles for this title yet.",
                        color = NetflixWhite.copy(alpha = 0.4f),
                        fontSize = 14.sp,
                        modifier = Modifier.padding(vertical = 16.dp),
                    )

                    else -> Column(
                        modifier = Modifier
                            .heightIn(max = 360.dp)
                            .verticalScroll(rememberScrollState()),
                    ) {
                        subtitles.forEach { subtitle ->
                            SubtitleManagerRow(
                                subtitle = subtitle,
                                isDeleting = deletingId == subtitle.id,
                                onRequestDelete = { pendingDelete = subtitle },
                            )
                        }
                    }
                }
            }
        },
        confirmButton = {
            TextButton(onClick = onDismiss) {
                Text("Close", color = NetflixWhite.copy(alpha = 0.7f))
            }
        },
    )
}

@Composable
private fun SubtitleManagerRow(
    subtitle: ManagedSubtitleUi,
    isDeleting: Boolean,
    onRequestDelete: () -> Unit,
) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(
            imageVector = LucideIcons.Subtitles,
            contentDescription = null,
            tint = NetflixWhite.copy(alpha = 0.3f),
            modifier = Modifier.size(18.dp),
        )
        Spacer(modifier = Modifier.width(12.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(
                text = subtitle.displayName(),
                color = NetflixWhite,
                fontSize = 14.sp,
                maxLines = 1,
                overflow = TextOverflow.Ellipsis,
            )
            Spacer(modifier = Modifier.height(2.dp))
            Text(
                text = listOfNotNull(
                    subtitle.language.takeIf { it.isNotBlank() },
                    subtitle.format?.takeIf { it.isNotBlank() },
                ).joinToString(" • "),
                color = NetflixWhite.copy(alpha = 0.4f),
                fontSize = 12.sp,
            )
        }

        when {
            isDeleting -> CircularProgressIndicator(
                color = NetflixRed,
                modifier = Modifier.size(18.dp),
            )

            subtitle.isOwnUpload -> IconButton(
                onClick = onRequestDelete,
                modifier = Modifier.size(36.dp),
            ) {
                Icon(
                    imageVector = LucideIcons.Delete,
                    contentDescription = "Delete ${subtitle.displayName()}",
                    tint = NetflixWhite.copy(alpha = 0.35f),
                    modifier = Modifier.size(18.dp),
                )
            }
        }
    }
}

private fun ManagedSubtitleUi.displayName(): String =
    label.takeIf { it.isNotBlank() }
        ?: language.takeIf { it.isNotBlank() }
        ?: "Track $id"
