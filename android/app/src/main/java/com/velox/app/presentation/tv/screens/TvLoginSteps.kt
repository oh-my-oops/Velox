package com.velox.app.presentation.tv.screens

import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusDirection
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalFocusManager
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.tv.material3.Button
import androidx.tv.material3.ButtonDefaults
import androidx.tv.material3.ClickableSurfaceDefaults
import androidx.tv.material3.Icon
import androidx.tv.material3.LocalContentColor
import androidx.tv.material3.Surface
import androidx.tv.material3.Text
import com.velox.app.R
import com.velox.app.domain.model.DiscoveredServer
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.ui.screens.auth.ForgotPasswordHelp
import com.velox.app.presentation.viewmodel.ConnectionInfo
import com.velox.app.presentation.viewmodel.ConnectionStatus
import com.velox.app.presentation.viewmodel.LanScanState
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite

private val ConnectedGreen = Color(0xFF4ADE80)

/**
 * Step 1: the server address, or a server found on the local network. Focus starts
 * on "Scan local network" (typing an address with a remote is slow), and moves to
 * the first server found.
 */
@Composable
internal fun TvServerStep(
    serverUrl: String,
    onServerUrlChange: (String) -> Unit,
    serverUrlError: String?,
    onContinue: () -> Unit,
    lanScan: LanScanState,
    onScan: () -> Unit,
    onPickServer: (String) -> Unit,
) {
    val scanFocus = remember { FocusRequester() }
    val firstServerFocus = remember { FocusRequester() }
    var scanFocused by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) { scanFocus.requestFocus() }
    LaunchedEffect(lanScan.servers) {
        if (scanFocused && lanScan.servers.isNotEmpty()) firstServerFocus.requestFocus()
    }

    TvTextField(
        value = serverUrl,
        onValueChange = onServerUrlChange,
        label = R.string.login_server_url,
        supportingText = serverUrlError ?: stringResource(R.string.login_no_api_suffix),
        isError = serverUrlError != null,
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = { onContinue() }),
    )

    Button(onClick = onContinue, colors = tvButtonColors(primary = true), modifier = Modifier.fillMaxWidth()) {
        Text(text = stringResource(R.string.login_continue), fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
    }

    Button(
        onClick = onScan,
        colors = tvButtonColors(primary = false),
        modifier = Modifier
            .fillMaxWidth()
            .focusRequester(scanFocus)
            .onFocusChanged { scanFocused = it.isFocused },
    ) {
        if (lanScan.isScanning) {
            CircularProgressIndicator(modifier = Modifier.size(20.dp), strokeWidth = 2.dp, color = LocalContentColor.current)
        } else {
            Icon(imageVector = LucideIcons.Search, contentDescription = null, modifier = Modifier.size(20.dp))
        }
        Spacer(modifier = Modifier.width(12.dp))
        Text(
            text = stringResource(if (lanScan.isScanning) R.string.login_scanning_network else R.string.login_scan_network),
            fontSize = 18.sp,
        )
    }

    if (lanScan.hasScanned && lanScan.servers.isEmpty()) {
        Text(text = stringResource(R.string.login_scan_none), fontSize = 16.sp, color = NetflixLightGray)
    }

    lanScan.servers.forEachIndexed { index, server ->
        TvFoundServer(
            server = server,
            onClick = { onPickServer(server.url) },
            modifier = if (index == 0) Modifier.focusRequester(firstServerFocus) else Modifier,
        )
    }
}

/** Step 2: the account, under the chosen server and its connection status. */
@Composable
internal fun TvCredentialsStep(
    serverUrl: String,
    onChangeServer: () -> Unit,
    connectionInfo: ConnectionInfo,
    onRetryConnection: () -> Unit,
    username: String,
    onUsernameChange: (String) -> Unit,
    password: String,
    onPasswordChange: (String) -> Unit,
    isLoading: Boolean,
    errorMessage: String?,
    onSignIn: () -> Unit,
) {
    val usernameFocus = remember { FocusRequester() }
    val focusManager = LocalFocusManager.current
    val keyboard = LocalSoftwareKeyboardController.current
    var showForgotPassword by remember { mutableStateOf(false) }

    LaunchedEffect(Unit) { usernameFocus.requestFocus() }

    Surface(
        onClick = onChangeServer,
        shape = ClickableSurfaceDefaults.shape(RoundedCornerShape(8.dp)),
        colors = tvSurfaceColors(),
        modifier = Modifier.fillMaxWidth(),
    ) {
        Row(modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(imageVector = LucideIcons.Cloud, contentDescription = null, modifier = Modifier.size(20.dp))
            Spacer(modifier = Modifier.width(12.dp))
            Text(text = serverUrl.removeSuffix("/api/"), fontSize = 16.sp, modifier = Modifier.weight(1f))
            Text(text = stringResource(R.string.login_change), fontSize = 16.sp, fontWeight = FontWeight.SemiBold, color = NetflixRed)
        }
    }

    TvConnectionBanner(connectionInfo = connectionInfo, onRetry = onRetryConnection)

    if (errorMessage != null && connectionInfo.status != ConnectionStatus.FAILED) {
        Text(text = errorMessage, fontSize = 16.sp, color = NetflixRed)
    }

    TvTextField(
        value = username,
        onValueChange = onUsernameChange,
        label = R.string.login_username,
        keyboardOptions = KeyboardOptions(imeAction = ImeAction.Next),
        keyboardActions = KeyboardActions(onNext = { focusManager.moveFocus(FocusDirection.Down) }),
        modifier = Modifier.focusRequester(usernameFocus),
    )

    TvTextField(
        value = password,
        onValueChange = onPasswordChange,
        label = R.string.login_password,
        visualTransformation = PasswordVisualTransformation(),
        keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Password, imeAction = ImeAction.Done),
        keyboardActions = KeyboardActions(onDone = {
            keyboard?.hide()
            if (!isLoading) onSignIn()
        }),
    )

    Button(onClick = { if (!isLoading) onSignIn() }, colors = tvButtonColors(primary = true), modifier = Modifier.fillMaxWidth()) {
        if (isLoading) {
            CircularProgressIndicator(modifier = Modifier.size(20.dp), strokeWidth = 2.dp, color = LocalContentColor.current)
        } else {
            Text(text = stringResource(R.string.login_sign_in), fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
        }
    }

    Button(onClick = { showForgotPassword = !showForgotPassword }, colors = tvButtonColors(primary = false)) {
        Text(text = stringResource(R.string.login_forgot_password), fontSize = 16.sp)
    }
    if (showForgotPassword) {
        ForgotPasswordHelp(username = username)
    }
}

@Composable
private fun TvFoundServer(server: DiscoveredServer, onClick: () -> Unit, modifier: Modifier = Modifier) {
    Surface(
        onClick = onClick,
        shape = ClickableSurfaceDefaults.shape(RoundedCornerShape(8.dp)),
        colors = tvSurfaceColors(),
        modifier = modifier.fillMaxWidth(),
    ) {
        Row(modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp), verticalAlignment = Alignment.CenterVertically) {
            Icon(imageVector = LucideIcons.Cloud, contentDescription = null, tint = NetflixRed, modifier = Modifier.size(24.dp))
            Spacer(modifier = Modifier.width(16.dp))
            Column(modifier = Modifier.weight(1f)) {
                Text(text = listOfNotNull("Velox", server.version).joinToString(" "), fontSize = 18.sp, fontWeight = FontWeight.SemiBold)
                Text(text = server.url.removePrefix("http://"), fontSize = 15.sp, color = LocalContentColor.current.copy(alpha = 0.7f))
            }
            Icon(imageVector = LucideIcons.ChevronRight, contentDescription = null)
        }
    }
}

@Composable
private fun TvConnectionBanner(connectionInfo: ConnectionInfo, onRetry: () -> Unit) {
    val status = connectionInfo.status
    val color = when (status) {
        ConnectionStatus.CONNECTED -> ConnectedGreen
        ConnectionStatus.FAILED -> NetflixRed
        else -> NetflixLightGray
    }
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .background(NetflixDark, RoundedCornerShape(8.dp))
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (status == ConnectionStatus.CHECKING) {
            CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp, color = color)
        } else {
            Icon(
                imageVector = if (status == ConnectionStatus.FAILED) LucideIcons.WifiOff else LucideIcons.Wifi,
                contentDescription = null,
                tint = color,
                modifier = Modifier.size(18.dp),
            )
        }
        Spacer(modifier = Modifier.width(12.dp))
        Text(
            text = when (status) {
                ConnectionStatus.CHECKING -> stringResource(R.string.login_checking_connection)
                ConnectionStatus.CONNECTED ->
                    stringResource(R.string.login_connected) + (connectionInfo.latencyMs?.let { " · ${it}ms" } ?: "")
                ConnectionStatus.FAILED -> connectionInfo.errorMessage ?: stringResource(R.string.login_connection_failed)
                ConnectionStatus.UNKNOWN -> stringResource(R.string.login_not_checked)
            },
            fontSize = 16.sp,
            color = color,
            modifier = Modifier.weight(1f),
        )
        if (status == ConnectionStatus.FAILED) {
            Button(onClick = onRetry, colors = tvButtonColors(primary = false)) {
                Text(text = stringResource(R.string.login_retry_connection), fontSize = 15.sp)
            }
        }
    }
}

@Composable
private fun TvTextField(
    value: String,
    onValueChange: (String) -> Unit,
    @StringRes label: Int,
    modifier: Modifier = Modifier,
    supportingText: String? = null,
    isError: Boolean = false,
    visualTransformation: VisualTransformation = VisualTransformation.None,
    keyboardOptions: KeyboardOptions = KeyboardOptions.Default,
    keyboardActions: KeyboardActions = KeyboardActions.Default,
) {
    OutlinedTextField(
        value = value,
        onValueChange = onValueChange,
        label = { androidx.compose.material3.Text(stringResource(label)) },
        supportingText = supportingText?.let { { androidx.compose.material3.Text(it) } },
        isError = isError,
        singleLine = true,
        visualTransformation = visualTransformation,
        keyboardOptions = keyboardOptions,
        keyboardActions = keyboardActions,
        modifier = modifier.fillMaxWidth(),
        colors = OutlinedTextFieldDefaults.colors(
            focusedBorderColor = NetflixRed,
            unfocusedBorderColor = NetflixLightGray,
            focusedLabelColor = NetflixRed,
            unfocusedLabelColor = NetflixLightGray,
            cursorColor = NetflixRed,
            focusedTextColor = NetflixWhite,
            unfocusedTextColor = NetflixWhite,
            focusedSupportingTextColor = NetflixLightGray,
            unfocusedSupportingTextColor = NetflixLightGray,
        ),
    )
}

// Focus turns white on TV, so it shows from across the room. The buttons are never
// disabled: a disabled TV button still takes the remote's focus but doesn't show it.
// Also used by the detail pages.
@Composable
internal fun tvButtonColors(primary: Boolean, contentColor: Color = NetflixWhite) = ButtonDefaults.colors(
    containerColor = if (primary) NetflixRed else NetflixGray,
    contentColor = contentColor,
    focusedContainerColor = NetflixWhite,
    focusedContentColor = NetflixBlack,
    pressedContainerColor = NetflixWhite,
    pressedContentColor = NetflixBlack,
)

@Composable
private fun tvSurfaceColors() = ClickableSurfaceDefaults.colors(
    containerColor = NetflixGray,
    contentColor = NetflixWhite,
    focusedContainerColor = NetflixWhite,
    focusedContentColor = NetflixBlack,
    pressedContainerColor = NetflixWhite,
    pressedContentColor = NetflixBlack,
)
