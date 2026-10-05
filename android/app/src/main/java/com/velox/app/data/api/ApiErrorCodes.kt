package com.velox.app.data.api

import com.velox.app.R

/**
 * The app's text for each server error code (`errorCode`, MODULE:NNNNN). Keep in sync
 * with strings_errors.xml in res/values and res/values-vi, and with the backend's
 * internal/apperror packages.
 */
internal val API_ERROR_TEXTS: Map<String, Int> = mapOf(
    "AUTH:10001" to R.string.error_auth_10001,
    "AUTH:10002" to R.string.error_auth_10002,
    "AUTH:10003" to R.string.error_auth_10003,
    "AUTH:10004" to R.string.error_auth_10004,
    "AUTH:10005" to R.string.error_auth_10005,
    "INTERNAL:00000" to R.string.error_internal_00000,
    "MEDIA:10001" to R.string.error_media_10001,
    "MEDIA:10002" to R.string.error_media_10002,
    "MEDIA:10003" to R.string.error_media_10003,
    "MUSIC:10001" to R.string.error_music_10001,
    "MUSIC:10002" to R.string.error_music_10002,
    "MUSIC:10003" to R.string.error_music_10003,
    "NOT_FOUND:00001" to R.string.error_not_found_00001,
    "SERIES:10001" to R.string.error_series_10001,
    "SERIES:10002" to R.string.error_series_10002,
    "SERIES:10003" to R.string.error_series_10003,
    "SUBTITLE:10001" to R.string.error_subtitle_10001,
    "VALIDATION:00001" to R.string.error_validation_00001,
)
