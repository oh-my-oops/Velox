package com.velox.app.presentation.ui.screens.auth

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.OutlinedButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.tooling.preview.Preview
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.velox.app.R
import com.velox.app.domain.model.DiscoveredServer
import com.velox.app.presentation.ui.components.LucideIcons
import com.velox.app.presentation.viewmodel.LanScanState
import com.velox.app.ui.theme.NetflixBlack
import com.velox.app.ui.theme.NetflixDark
import com.velox.app.ui.theme.NetflixGray
import com.velox.app.ui.theme.NetflixLightGray
import com.velox.app.ui.theme.NetflixRed
import com.velox.app.ui.theme.NetflixWhite
import com.velox.app.ui.theme.VeloxTheme

/** "Scan local network" on the phone's server step, and the servers it found. */
@Composable
internal fun LanScanSection(
    scan: LanScanState,
    onScan: () -> Unit,
    onPickServer: (String) -> Unit,
) {
    OutlinedButton(
        onClick = onScan,
        enabled = !scan.isScanning,
        modifier = Modifier
            .fillMaxWidth()
            .height(48.dp),
        border = BorderStroke(1.dp, NetflixGray),
        colors = ButtonDefaults.outlinedButtonColors(
            contentColor = NetflixWhite,
            disabledContentColor = NetflixLightGray,
        ),
    ) {
        if (scan.isScanning) {
            CircularProgressIndicator(modifier = Modifier.size(18.dp), strokeWidth = 2.dp, color = NetflixLightGray)
        } else {
            Icon(imageVector = LucideIcons.Search, contentDescription = null, modifier = Modifier.size(18.dp))
        }
        Spacer(modifier = Modifier.width(8.dp))
        Text(
            text = stringResource(if (scan.isScanning) R.string.login_scanning_network else R.string.login_scan_network),
            fontSize = 15.sp,
        )
    }

    if (scan.hasScanned && scan.servers.isEmpty()) {
        Spacer(modifier = Modifier.height(12.dp))
        Text(
            text = stringResource(R.string.login_scan_none),
            color = NetflixLightGray,
            fontSize = 13.sp,
            textAlign = TextAlign.Center,
        )
    }

    scan.servers.forEach { server ->
        Spacer(modifier = Modifier.height(8.dp))
        Surface(
            onClick = { onPickServer(server.url) },
            shape = RoundedCornerShape(8.dp),
            color = NetflixDark,
            modifier = Modifier.fillMaxWidth(),
        ) {
            Row(
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Icon(
                    imageVector = LucideIcons.Cloud,
                    contentDescription = null,
                    tint = NetflixRed,
                    modifier = Modifier.size(20.dp),
                )
                Spacer(modifier = Modifier.width(12.dp))
                Column(modifier = Modifier.weight(1f)) {
                    Text(
                        text = listOfNotNull("Velox", server.version).joinToString(" "),
                        color = NetflixWhite,
                        fontSize = 15.sp,
                        fontWeight = FontWeight.SemiBold,
                    )
                    Text(text = server.url.removePrefix("http://"), color = NetflixLightGray, fontSize = 13.sp)
                }
                Icon(imageVector = LucideIcons.ChevronRight, contentDescription = null, tint = NetflixLightGray)
            }
        }
    }
}

@Preview(showBackground = true, backgroundColor = 0xFF000000)
@Composable
private fun LanScanSectionPreview() {
    VeloxTheme {
        Surface(color = NetflixBlack) {
            Column(modifier = Modifier.padding(24.dp)) {
                LanScanSection(
                    scan = LanScanState(
                        servers = listOf(
                            DiscoveredServer("http://192.168.98.98:8098", "0.2.1"),
                            DiscoveredServer("http://192.168.98.20:8096", null),
                        ),
                        hasScanned = true,
                    ),
                    onScan = {},
                    onPickServer = {},
                )
            }
        }
    }
}
