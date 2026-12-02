package com.velox.app.presentation.tv.screens

import androidx.activity.compose.BackHandler
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Text
import com.velox.app.R
import com.velox.app.presentation.viewmodel.LoginUiState
import com.velox.app.presentation.viewmodel.LoginViewModel
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import kotlinx.coroutines.launch

private enum class TvLoginStep { SERVER_URL, CREDENTIALS }

/**
 * TV sign-in, in the phone's two steps: the server (typed or found by the local
 * network scan), then the account. The remote's Back goes from the account step
 * back to the server step.
 */
@Composable
fun TvLoginScreen(
    onLoginSuccess: () -> Unit,
    viewModel: LoginViewModel = hiltViewModel(),
) {
    val uiState by viewModel.uiState.collectAsStateWithLifecycle()
    val connectionInfo by viewModel.connectionInfo.collectAsStateWithLifecycle()
    val lanScan by viewModel.lanScan.collectAsStateWithLifecycle()
    val scope = rememberCoroutineScope()

    var step by remember { mutableStateOf(TvLoginStep.SERVER_URL) }
    var serverUrl by remember { mutableStateOf(viewModel.getSavedServerUrl()) }
    var serverUrlError by remember { mutableStateOf<Int?>(null) }
    var username by remember { mutableStateOf("") }
    var password by remember { mutableStateOf("") }

    LaunchedEffect(step) {
        if (step == TvLoginStep.CREDENTIALS) {
            viewModel.saveServerUrl(serverUrl)
            viewModel.checkServerConnection()
        }
    }

    LaunchedEffect(uiState) {
        if (uiState is LoginUiState.Success) onLoginSuccess()
    }

    BackHandler(enabled = step == TvLoginStep.CREDENTIALS) {
        step = TvLoginStep.SERVER_URL
    }

    fun connect(url: String) {
        if (url.isBlank()) {
            serverUrlError = R.string.login_error_empty_url
            return
        }
        val requestUrl = url.trim().let { if (it.startsWith("http://") || it.startsWith("https://")) it else "http://$it" }
        serverUrl = requestUrl
        serverUrlError = null
        scope.launch {
            val ok = viewModel.verifyServerUrl(requestUrl)
            if (ok) step = TvLoginStep.CREDENTIALS else serverUrlError = R.string.login_error_invalid_url
        }
    }

    Row(
        modifier = Modifier
            .fillMaxSize()
            .background(NetflixBlack)
            .padding(horizontal = 64.dp, vertical = 40.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        TvLoginHeading(
            title = if (step == TvLoginStep.SERVER_URL) R.string.login_title_connect else R.string.login_sign_in,
            subtitle = if (step == TvLoginStep.SERVER_URL) R.string.login_subtitle_connect else null,
            footer = if (step == TvLoginStep.SERVER_URL) R.string.login_contact_admin else R.string.login_questions_contact_admin,
            modifier = Modifier.weight(1f),
        )

        Spacer(modifier = Modifier.width(64.dp))

        Column(
            modifier = Modifier
                .weight(1f)
                .verticalScroll(rememberScrollState())
                // Room for a focused button's scale-up, which the scroll would clip.
                .padding(vertical = 8.dp),
            verticalArrangement = Arrangement.spacedBy(16.dp),
        ) {
            when (step) {
                TvLoginStep.SERVER_URL -> TvServerStep(
                    serverUrl = serverUrl,
                    onServerUrlChange = {
                        serverUrl = it
                        serverUrlError = null
                    },
                    serverUrlError = serverUrlError?.let { stringResource(it) },
                    onContinue = { connect(serverUrl) },
                    lanScan = lanScan,
                    onScan = viewModel::scanLocalNetwork,
                    onPickServer = ::connect,
                )

                TvLoginStep.CREDENTIALS -> TvCredentialsStep(
                    serverUrl = serverUrl,
                    onChangeServer = { step = TvLoginStep.SERVER_URL },
                    connectionInfo = connectionInfo,
                    onRetryConnection = viewModel::checkServerConnection,
                    username = username,
                    onUsernameChange = { username = it },
                    password = password,
                    onPasswordChange = { password = it },
                    isLoading = uiState is LoginUiState.Loading,
                    errorMessage = (uiState as? LoginUiState.Error)?.message,
                    onSignIn = { viewModel.login(username, password) },
                )
            }
        }
    }
}

@Composable
private fun TvLoginHeading(
    @StringRes title: Int,
    @StringRes subtitle: Int?,
    @StringRes footer: Int,
    modifier: Modifier = Modifier,
) {
    Column(modifier = modifier) {
        Text(text = "VELOX", fontSize = 48.sp, fontWeight = FontWeight.Bold, color = NetflixRed)
        Spacer(modifier = Modifier.height(32.dp))
        Text(text = stringResource(title), fontSize = 32.sp, fontWeight = FontWeight.SemiBold, color = NetflixWhite)
        if (subtitle != null) {
            Spacer(modifier = Modifier.height(8.dp))
            Text(text = stringResource(subtitle), fontSize = 18.sp, color = NetflixLightGray)
        }
        Spacer(modifier = Modifier.height(32.dp))
        Text(text = stringResource(footer), fontSize = 14.sp, color = NetflixLightGray)
    }
}
