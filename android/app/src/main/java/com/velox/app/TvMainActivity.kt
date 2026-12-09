package com.velox.app

import android.content.Context
import android.content.res.Configuration
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.Text
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import com.velox.app.presentation.tv.TvAppNavigation
import com.velox.app.presentation.tv.TvPrefs
import com.velox.app.presentation.tv.screens.TvUpdateNotice
import com.velox.app.domain.repository.AuthRepository
import dagger.hilt.android.AndroidEntryPoint
import java.util.Locale
import javax.inject.Inject

@AndroidEntryPoint
class TvMainActivity : ComponentActivity() {

    @Inject
    lateinit var authRepository: AuthRepository

    // The language picked in the TV settings, on the whole activity so dialogs get it too. None
    // picked: the TV's own language.
    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(newBase)
        val language = TvPrefs.language(newBase) ?: return
        val locale = Locale.forLanguageTag(language)
        Locale.setDefault(locale)
        applyOverrideConfiguration(Configuration().apply { setLocale(locale) })
    }

    @OptIn(ExperimentalTvMaterial3Api::class)
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            val isLoggedIn by authRepository.isLoggedIn().collectAsState(initial = null)

            // TODO: Wrap with TvTheme once defined
            Box(
                modifier = Modifier
                    .fillMaxSize()
                    .background(Color.Black),
                contentAlignment = Alignment.Center
            ) {
                if (isLoggedIn != null) {
                    val startDestination = if (isLoggedIn == true) "home" else "login"
                    TvAppNavigation(startDestination = startDestination)
                }
                TvUpdateNotice()
            }
        }
    }
}
