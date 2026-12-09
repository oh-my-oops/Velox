package com.velox.app.presentation.tv

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.velox.app.BuildConfig
import com.velox.app.data.api.AuthManager
import com.velox.app.data.api.ServerPrefsManager
import com.velox.app.data.model.AppVersionDto
import com.velox.app.domain.repository.AuthRepository
import com.velox.app.domain.repository.SettingsRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import javax.inject.Inject

sealed interface TvUpdateCheck {
    data object Idle : TvUpdateCheck
    data object Checking : TvUpdateCheck
    data object UpToDate : TvUpdateCheck
    data object Failed : TvUpdateCheck
    data class Available(val version: AppVersionDto) : TvUpdateCheck
}

/** The TV settings screen (account, update check) and the update notice on start. */
@HiltViewModel
class TvSettingsViewModel @Inject constructor(
    private val authRepository: AuthRepository,
    private val settingsRepository: SettingsRepository,
    authManager: AuthManager,
    serverPrefsManager: ServerPrefsManager,
) : ViewModel() {

    val displayName: StateFlow<String?> =
        authManager.displayName.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5_000), null)

    /** The server as the user typed it, without the "/api/" suffix. */
    val serverUrl: String = serverPrefsManager.getServerUrlSync().removeSuffix("/").removeSuffix("/api")

    private val _update = MutableStateFlow<TvUpdateCheck>(TvUpdateCheck.Idle)
    val update: StateFlow<TvUpdateCheck> = _update.asStateFlow()

    fun checkForUpdate() {
        if (_update.value == TvUpdateCheck.Checking) return
        _update.value = TvUpdateCheck.Checking
        viewModelScope.launch {
            val latest = settingsRepository.fetchLatestAppVersion("android").getOrNull()
            _update.value = when {
                latest == null || latest.error != null -> TvUpdateCheck.Failed
                latest.versionCode > BuildConfig.VERSION_CODE && latest.downloadUrl.isNotBlank() ->
                    TvUpdateCheck.Available(latest)
                else -> TvUpdateCheck.UpToDate
            }
        }
    }

    /** Signs out; the local tokens go even when the server can't be reached. */
    fun signOut(onSignedOut: () -> Unit) {
        viewModelScope.launch {
            authRepository.logout()
            onSignedOut()
        }
    }
}
