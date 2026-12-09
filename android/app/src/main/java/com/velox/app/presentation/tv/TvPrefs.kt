package com.velox.app.presentation.tv

import android.content.Context

/**
 * TV-only settings. Kept out of AuthManager's store, which signing out clears: the language
 * chosen on a TV stays when someone else signs in.
 */
internal object TvPrefs {
    private const val NAME = "velox_tv"
    private const val KEY_LANGUAGE = "language"
    private const val KEY_DISMISSED_UPDATE = "dismissed_update_code"

    private fun prefs(context: Context) = context.getSharedPreferences(NAME, Context.MODE_PRIVATE)

    /** "en" or "vi"; null follows the TV's language. */
    fun language(context: Context): String? = prefs(context).getString(KEY_LANGUAGE, null)

    fun setLanguage(context: Context, language: String?) {
        prefs(context).edit().putString(KEY_LANGUAGE, language).apply()
    }

    /** The version code whose update notice was closed with Later. */
    fun dismissedUpdate(context: Context): Int = prefs(context).getInt(KEY_DISMISSED_UPDATE, 0)

    fun setDismissedUpdate(context: Context, versionCode: Int) {
        prefs(context).edit().putInt(KEY_DISMISSED_UPDATE, versionCode).apply()
    }
}
