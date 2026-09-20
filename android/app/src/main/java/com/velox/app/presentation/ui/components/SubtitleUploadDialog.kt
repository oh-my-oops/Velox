package com.velox.app.presentation.ui.components

import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.Checkbox
import androidx.compose.material3.CheckboxDefaults
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Surface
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
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.utils.PickedSubtitle
import com.velox.app.utils.SUBTITLE_PICKER_MIME_TYPES
import com.velox.app.utils.readSubtitleUpload

/**
 * Languages offered for subtitle search and upload, shared by both so the two
 * lists cannot drift apart.
 */
val SUBTITLE_LANGUAGES = listOf(
    "en" to "English",
    "vi" to "Vietnamese",
    "fr" to "French",
    "de" to "German",
    "es" to "Spanish",
    "ja" to "Japanese",
    "ko" to "Korean",
    "zh" to "Chinese",
)

/**
 * Shows the upload dialog, which owns the file picker rather than the other way
 * round — the same shape as the web modal, where the form is what you see first
 * and browsing for a file is one field inside it.
 *
 * Returns the lambda that opens the dialog.
 *
 * [onRejected] reports a file the picker allowed but [readSubtitleUpload]
 * refused; the dialog stays open so the choice can be retried. [onConfirmed]
 * fires only when Upload is tapped with a file selected.
 */
@Composable
fun rememberSubtitleUploadFlow(
    defaultLanguage: String,
    onRejected: (String) -> Unit,
    onConfirmed: (
        fileName: String,
        bytes: ByteArray,
        language: String,
        title: String?,
        isShared: Boolean,
    ) -> Unit,
): () -> Unit {
    var showDialog by remember { mutableStateOf(false) }

    if (showDialog) {
        SubtitleUploadDialog(
            defaultLanguage = defaultLanguage,
            onRejected = onRejected,
            onDismiss = { showDialog = false },
            onConfirm = { fileName, bytes, language, title, isShared ->
                showDialog = false
                onConfirmed(fileName, bytes, language, title, isShared)
            },
        )
    }

    return { showDialog = true }
}

@Composable
private fun SubtitleUploadDialog(
    defaultLanguage: String,
    onRejected: (String) -> Unit,
    onDismiss: () -> Unit,
    onConfirm: (
        fileName: String,
        bytes: ByteArray,
        language: String,
        title: String?,
        isShared: Boolean,
    ) -> Unit,
) {
    val context = LocalContext.current
    var picked by remember { mutableStateOf<PickedSubtitle.Ok?>(null) }
    // Playback tracks may carry a 3-letter code, and the upload endpoint expects
    // one of the codes above, so anything unrecognised starts on English rather
    // than being sent through as-is.
    var language by remember(defaultLanguage) {
        mutableStateOf(SUBTITLE_LANGUAGES.firstOrNull { it.first == defaultLanguage }?.first ?: "en")
    }
    var title by remember { mutableStateOf("") }
    var isShared by remember { mutableStateOf(false) }

    val picker = rememberLauncherForActivityResult(
        ActivityResultContracts.OpenDocument(),
    ) { uri ->
        // A null uri means the user backed out of the picker — nothing to report.
        if (uri == null) return@rememberLauncherForActivityResult
        when (val result = readSubtitleUpload(context, uri)) {
            is PickedSubtitle.Rejected -> onRejected(result.reason)
            is PickedSubtitle.Ok -> picked = result
        }
    }

    AlertDialog(
        onDismissRequest = onDismiss,
        containerColor = Color(0xFF1A1A1A),
        title = { Text("Upload Subtitle", color = NetflixWhite) },
        text = {
            Column(modifier = Modifier.verticalScroll(rememberScrollState())) {
                val file = picked
                Surface(
                    onClick = { picker.launch(SUBTITLE_PICKER_MIME_TYPES) },
                    modifier = Modifier.fillMaxWidth(),
                    color = Color(0xFF141414),
                    shape = RoundedCornerShape(12.dp),
                    border = BorderStroke(1.dp, NetflixWhite.copy(alpha = 0.15f)),
                ) {
                    Column(
                        modifier = Modifier.fillMaxWidth().padding(vertical = 20.dp, horizontal = 12.dp),
                        horizontalAlignment = Alignment.CenterHorizontally,
                    ) {
                        Text(
                            text = file?.fileName ?: "Tap to choose a subtitle file",
                            color = NetflixWhite.copy(alpha = if (file == null) 0.6f else 1f),
                            fontSize = 14.sp,
                            maxLines = 1,
                            overflow = TextOverflow.Ellipsis,
                            textAlign = TextAlign.Center,
                        )
                        Spacer(modifier = Modifier.height(4.dp))
                        Text(
                            text = file?.let { formatBytes(it.bytes.size) } ?: ".srt or .vtt, up to 2MB",
                            color = NetflixWhite.copy(alpha = 0.4f),
                            fontSize = 12.sp,
                        )
                    }
                }

                Spacer(modifier = Modifier.height(16.dp))

                Text(text = "Language", color = NetflixWhite.copy(alpha = 0.5f), fontSize = 12.sp)
                Spacer(modifier = Modifier.height(8.dp))
                FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    SUBTITLE_LANGUAGES.forEach { (code, name) ->
                        FilterChip(
                            selected = language == code,
                            onClick = { language = code },
                            label = { Text(name) },
                            colors = FilterChipDefaults.filterChipColors(
                                containerColor = Color(0xFF2A2A2A),
                                labelColor = NetflixWhite,
                                selectedContainerColor = NetflixRed,
                                selectedLabelColor = NetflixWhite,
                            ),
                        )
                    }
                }

                Spacer(modifier = Modifier.height(16.dp))

                OutlinedTextField(
                    value = title,
                    onValueChange = { title = it },
                    singleLine = true,
                    label = { Text("Label") },
                    placeholder = { Text("Optional") },
                    modifier = Modifier.fillMaxWidth(),
                )

                Spacer(modifier = Modifier.height(12.dp))

                // Sharing is opt-in on purpose: an upload nobody vetted should
                // not reach other people unless its owner says so.
                Row(
                    modifier = Modifier.fillMaxWidth().clickable { isShared = !isShared },
                    verticalAlignment = Alignment.Top,
                ) {
                    Checkbox(
                        checked = isShared,
                        onCheckedChange = { isShared = it },
                        colors = CheckboxDefaults.colors(
                            checkedColor = NetflixRed,
                            uncheckedColor = NetflixWhite.copy(alpha = 0.4f),
                        ),
                    )
                    Spacer(modifier = Modifier.width(4.dp))
                    Column(modifier = Modifier.padding(top = 14.dp)) {
                        Text("Share with everyone", color = NetflixWhite, fontSize = 13.sp)
                        Text(
                            text = if (isShared) {
                                "Every user on this server will see this subtitle."
                            } else {
                                "Leave unticked and only you can see it."
                            },
                            color = NetflixWhite.copy(alpha = 0.4f),
                            fontSize = 12.sp,
                        )
                    }
                }
            }
        },
        confirmButton = {
            val file = picked
            TextButton(
                onClick = {
                    file?.let {
                        onConfirm(it.fileName, it.bytes, language, title.trim().ifBlank { null }, isShared)
                    }
                },
                enabled = file != null,
            ) {
                Text("Upload", color = if (file != null) NetflixRed else NetflixWhite.copy(alpha = 0.3f))
            }
        },
        dismissButton = {
            TextButton(onClick = onDismiss) {
                Text("Cancel", color = NetflixWhite.copy(alpha = 0.7f))
            }
        },
    )
}

private fun formatBytes(bytes: Int): String = when {
    bytes < 1024 -> "$bytes B"
    bytes < 1024 * 1024 -> "${bytes / 1024} KB"
    else -> "${"%.1f".format(bytes / (1024.0 * 1024.0))} MB"
}
