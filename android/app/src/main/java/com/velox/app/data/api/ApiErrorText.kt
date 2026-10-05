package com.velox.app.data.api

import android.app.Application
import android.content.res.Configuration
import java.util.Locale

/** The app's text for the server's error codes, in the app language. */
object ApiErrorText {
    /** Set by [com.velox.app.VeloxApp]. Unset in unit tests, which then get the server's message. */
    @Volatile
    var app: Application? = null

    /** The text for [code] (MODULE:NNNNN), or null when the app has none. */
    fun of(code: String?): String? {
        val res = API_ERROR_TEXTS[code] ?: return null
        val app = app ?: return null
        // MainActivity makes the app language the default locale.
        val config = Configuration(app.resources.configuration).apply { setLocale(Locale.getDefault()) }
        return app.createConfigurationContext(config).getString(res)
    }
}
