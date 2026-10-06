package com.velox.app.presentation.ui.screens.auth

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixWhite

/**
 * What to do about a forgotten password, shown under "Forgot password?" on the
 * phone and TV sign-in screens: an admin sets a new one, and an admin who
 * forgot theirs runs the reset-password command on the server.
 */
@Composable
fun ForgotPasswordHelp(username: String, modifier: Modifier = Modifier) {
    Surface(
        modifier = modifier.fillMaxWidth(),
        color = NetflixDark,
        shape = RoundedCornerShape(8.dp),
    ) {
        Column(
            modifier = Modifier.padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(stringResource(R.string.login_forgot_ask_admin), color = NetflixLightGray, fontSize = 14.sp)
            Text(stringResource(R.string.login_forgot_is_admin), color = NetflixLightGray, fontSize = 14.sp)
            Text(
                text = "docker exec velox /app/velox reset-password ${username.trim().ifEmpty { "<username>" }}",
                color = NetflixWhite,
                fontSize = 13.sp,
                fontFamily = FontFamily.Monospace,
                modifier = Modifier
                    .fillMaxWidth()
                    .background(NetflixBlack, RoundedCornerShape(4.dp))
                    .padding(horizontal = 12.dp, vertical = 8.dp),
            )
        }
    }
}
