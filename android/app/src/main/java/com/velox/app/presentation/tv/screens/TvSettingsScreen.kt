package com.velox.app.presentation.tv.screens

import android.app.Activity
import android.content.ActivityNotFoundException
import android.content.Intent
import android.net.Uri
import androidx.annotation.StringRes
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.tv.material3.Button
import androidx.tv.material3.ExperimentalTvMaterial3Api
import androidx.tv.material3.ListItem
import androidx.tv.material3.ListItemDefaults
import androidx.tv.material3.Text
import com.velox.app.BuildConfig
import com.velox.app.R
import com.velox.app.data.model.AppVersionDto
import com.velox.app.presentation.tv.TvPrefs
import com.velox.app.presentation.tv.TvSettingsViewModel
import com.velox.app.presentation.tv.TvUpdateCheck
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.SurfaceDark
import com.velox.app.ui.theme.TextPrimary
import com.velox.app.ui.theme.TextSecondary
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize

/** Account (sign out, which is also how to switch server), language, and app version. */
@Composable
fun TvSettingsScreen(
    onSignedOut: () -> Unit,
    viewModel: TvSettingsViewModel = hiltViewModel(),
) {
    val context = LocalContext.current
    val displayName by viewModel.displayName.collectAsStateWithLifecycle()
    val update by viewModel.update.collectAsStateWithLifecycle()
    var showUpdate by remember { mutableStateOf(false) }

    // The box fills the page, as the other pages do; only the column is kept narrow.
    Box(modifier = Modifier.fillMaxSize()) {
    Column(
        modifier = Modifier
            .fillMaxHeight()
            .widthIn(max = 720.dp)
            .verticalScroll(rememberScrollState())
            .padding(horizontal = 48.dp, vertical = 32.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Text(
            text = stringResource(R.string.settings_title),
            fontSize = 32.sp,
            fontWeight = FontWeight.Bold,
            color = TextPrimary,
        )

        SectionTitle(R.string.tv_settings_account)
        displayName?.let { Info(stringResource(R.string.tv_settings_signed_in, it)) }
        Info(stringResource(R.string.tv_settings_server, viewModel.serverUrl))
        SettingsItem(
            headline = stringResource(R.string.tv_sign_out),
            supporting = stringResource(R.string.tv_sign_out_desc),
            onClick = { viewModel.signOut(onSignedOut) },
        )

        SectionTitle(R.string.tv_settings_language)
        val language = remember { TvPrefs.language(context) }
        listOf(
            null to stringResource(R.string.tv_language_system),
            "en" to "English",
            "vi" to "Tiếng Việt",
        ).forEach { (code, label) ->
            SettingsItem(
                headline = label,
                selected = language == code,
                onClick = {
                    if (language != code) {
                        TvPrefs.setLanguage(context, code)
                        // The language is set on the activity when it is created.
                        (context as? Activity)?.recreate()
                    }
                },
            )
        }

        SectionTitle(R.string.tv_settings_about)
        Info("Velox ${BuildConfig.VERSION_NAME} (${BuildConfig.VERSION_CODE})")
        SettingsItem(
            headline = stringResource(R.string.tv_check_update),
            supporting = when (val u = update) {
                TvUpdateCheck.Idle -> null
                TvUpdateCheck.Checking -> stringResource(R.string.tv_checking_update)
                TvUpdateCheck.UpToDate -> stringResource(R.string.tv_up_to_date)
                TvUpdateCheck.Failed -> stringResource(R.string.tv_update_check_failed)
                is TvUpdateCheck.Available -> stringResource(R.string.tv_update_title, u.version.versionName)
            },
            onClick = {
                if (update is TvUpdateCheck.Available) showUpdate = true else viewModel.checkForUpdate()
            },
        )
    }
    }

    val available = update as? TvUpdateCheck.Available
    LaunchedEffect(available) { if (available != null) showUpdate = true }
    if (showUpdate && available != null) {
        TvUpdateDialog(version = available.version, onDismiss = { showUpdate = false })
    }
}

/**
 * Tells about a newer app version once per version, when the app starts. A mandatory one can't
 * be put off.
 */
@Composable
fun TvUpdateNotice(viewModel: TvSettingsViewModel = hiltViewModel()) {
    val context = LocalContext.current
    val update by viewModel.update.collectAsStateWithLifecycle()
    var dismissed by remember { mutableStateOf(false) }
    LaunchedEffect(Unit) { viewModel.checkForUpdate() }

    val version = (update as? TvUpdateCheck.Available)?.version ?: return
    if (dismissed || (!version.isMandatory && TvPrefs.dismissedUpdate(context) >= version.versionCode)) return
    TvUpdateDialog(
        version = version,
        onDismiss = {
            TvPrefs.setDismissedUpdate(context, version.versionCode)
            dismissed = true
        },
    )
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun TvUpdateDialog(version: AppVersionDto, onDismiss: () -> Unit) {
    val context = LocalContext.current
    var noBrowser by remember { mutableStateOf(false) }
    val openFocus = remember { FocusRequester() }
    Dialog(
        onDismissRequest = { if (!version.isMandatory) onDismiss() },
        properties = DialogProperties(
            dismissOnBackPress = !version.isMandatory,
            dismissOnClickOutside = false,
            usePlatformDefaultWidth = false,
        ),
    ) {
        Column(
            modifier = Modifier
                .width(640.dp)
                .background(SurfaceDark, RoundedCornerShape(12.dp))
                .padding(32.dp),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Text(
                text = stringResource(
                    if (version.isMandatory) R.string.tv_update_required else R.string.tv_update_title,
                    version.versionName,
                ),
                fontSize = 24.sp,
                fontWeight = FontWeight.Bold,
                color = TextPrimary,
            )
            Text(text = stringResource(R.string.tv_update_body), fontSize = 16.sp, color = TextSecondary)
            Text(text = version.downloadUrl, fontSize = 16.sp, color = TextPrimary)
            if (noBrowser) {
                Text(text = stringResource(R.string.tv_update_no_browser), fontSize = 16.sp, color = TextSecondary)
            }
            Row(horizontalArrangement = Arrangement.spacedBy(16.dp), modifier = Modifier.padding(top = 12.dp)) {
                Button(
                    onClick = {
                        try {
                            context.startActivity(Intent(Intent.ACTION_VIEW, Uri.parse(version.downloadUrl)))
                        } catch (_: ActivityNotFoundException) {
                            noBrowser = true
                        }
                    },
                    colors = tvButtonColors(primary = true),
                    modifier = Modifier.focusRequester(openFocus),
                ) { Text(stringResource(R.string.tv_update_open)) }
                if (!version.isMandatory) {
                    Button(onClick = onDismiss, colors = tvButtonColors(primary = false)) {
                        Text(stringResource(R.string.tv_update_later))
                    }
                }
            }
        }
    }
    LaunchedEffect(Unit) { openFocus.requestFocus() }
}

@Composable
private fun SectionTitle(@StringRes text: Int) {
    Text(
        text = stringResource(text),
        fontSize = 18.sp,
        fontWeight = FontWeight.SemiBold,
        color = TextSecondary,
        modifier = Modifier.padding(top = 24.dp),
    )
}

@Composable
private fun Info(text: String) {
    Text(text = text, fontSize = 16.sp, color = TextPrimary)
}

@OptIn(ExperimentalTvMaterial3Api::class)
@Composable
private fun SettingsItem(
    headline: String,
    onClick: () -> Unit,
    supporting: String? = null,
    selected: Boolean = false,
) {
    ListItem(
        selected = selected,
        onClick = onClick,
        headlineContent = { Text(headline) },
        supportingContent = supporting?.let { { Text(it) } },
        colors = ListItemDefaults.colors(
            contentColor = TextPrimary,
            focusedContainerColor = NetflixWhite,
            focusedContentColor = NetflixBlack,
            selectedContainerColor = NetflixGray,
            selectedContentColor = TextPrimary,
            focusedSelectedContainerColor = NetflixWhite,
            focusedSelectedContentColor = NetflixBlack,
        ),
    )
}
