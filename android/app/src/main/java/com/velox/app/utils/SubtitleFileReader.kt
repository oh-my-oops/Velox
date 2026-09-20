package com.velox.app.utils

import android.content.Context
import android.net.Uri
import android.provider.OpenableColumns
import timber.log.Timber

private const val MAX_SUBTITLE_UPLOAD_BYTES = 2 * 1024 * 1024

/** Must match the backend whitelist in service.allowedSubtitleExtensions. */
private val ALLOWED_EXTENSIONS = listOf(".srt", ".vtt")

/**
 * MIME types offered to the document picker.
 *
 * Android's MimeTypeMap has no entry for .srt or .vtt, so the system reports
 * them as octet-stream — which is why that catch-all has to be in the list and
 * why the picker alone cannot enforce the extension. [readSubtitleUpload] does
 * the real check once a file comes back.
 */
val SUBTITLE_PICKER_MIME_TYPES = arrayOf(
    "application/x-subrip",
    "text/vtt",
    "text/plain",
    "application/octet-stream",
)

/** Outcome of reading a picked file, carrying a showable reason on rejection. */
sealed interface PickedSubtitle {
    class Ok(val fileName: String, val bytes: ByteArray) : PickedSubtitle
    data class Rejected(val reason: String) : PickedSubtitle
}

/**
 * Reads a subtitle the user picked, returning its display name and bytes.
 *
 * Only the UI layer holds a ContentResolver, so the bytes are read here and
 * handed to the view model rather than passing the Uri down. The checks mirror
 * the server's so an obvious mistake fails immediately with a clear reason
 * instead of after a round trip; the server repeats all of them regardless.
 */
fun readSubtitleUpload(context: Context, uri: Uri): PickedSubtitle {
    return try {
        val name = context.contentResolver.query(uri, null, null, null, null)?.use { cursor ->
            val index = cursor.getColumnIndex(OpenableColumns.DISPLAY_NAME)
            if (index >= 0 && cursor.moveToFirst()) cursor.getString(index) else null
        } ?: "subtitle.srt"

        if (ALLOWED_EXTENSIONS.none { name.endsWith(it, ignoreCase = true) }) {
            return PickedSubtitle.Rejected("Only .srt and .vtt files are supported.")
        }

        val bytes = context.contentResolver.openInputStream(uri)?.use { it.readBytes() }
            ?: return PickedSubtitle.Rejected("Could not open that file.")

        when {
            bytes.isEmpty() -> PickedSubtitle.Rejected("That file is empty.")
            bytes.size > MAX_SUBTITLE_UPLOAD_BYTES ->
                PickedSubtitle.Rejected("Subtitles must be 2 MB or smaller.")
            else -> PickedSubtitle.Ok(name, bytes)
        }
    } catch (e: Exception) {
        Timber.e(e, "Failed to read picked subtitle")
        PickedSubtitle.Rejected("Could not read that file.")
    }
}
