package com.velox.app.data.api

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import com.velox.app.domain.model.DiscoveredServer
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.async
import kotlinx.coroutines.awaitAll
import kotlinx.coroutines.withContext
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.contentOrNull
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
import okhttp3.OkHttpClient
import okhttp3.Request
import java.net.Inet4Address
import java.nio.ByteBuffer
import java.util.concurrent.TimeUnit
import javax.inject.Inject
import javax.inject.Singleton

/** The ports a Velox server usually listens on: the app's default, Docker's, and the binary's. */
private val SCAN_PORTS = listOf(8098, 8096, 8080)
private const val PARALLEL_PROBES = 128
private const val CONNECT_TIMEOUT_MS = 500L
private const val READ_TIMEOUT_MS = 1_000L
private const val MAX_HEALTH_BODY_BYTES = 4_096L

/**
 * Finds Velox servers on the local network for the sign-in screens. It asks every
 * address of the Wi-Fi and Ethernet subnets for `/api/health` on [SCAN_PORTS].
 * The desktop app runs the same scan (`desktop/src-tauri/src/lan_scan.rs`).
 */
@Singleton
class LanServerScanner @Inject constructor(
    @ApplicationContext private val context: Context,
) {

    // Its own client: no auth header, and no logging of hundreds of failed probes.
    private val client = OkHttpClient.Builder()
        .connectTimeout(CONNECT_TIMEOUT_MS, TimeUnit.MILLISECONDS)
        .readTimeout(READ_TIMEOUT_MS, TimeUnit.MILLISECONDS)
        .retryOnConnectionFailure(false)
        .build()

    private val probeDispatcher = Dispatchers.IO.limitedParallelism(PARALLEL_PROBES)

    /** The servers found, in address order. Takes a few seconds. */
    suspend fun scan(): List<DiscoveredServer> = withContext(probeDispatcher) {
        val hosts = localSubnets().flatMap { (address, prefix) -> subnetHosts(address, prefix) }.distinct()
        hosts.flatMap { host -> SCAN_PORTS.map { port -> async { probe(host, port) } } }
            .awaitAll()
            .filterNotNull()
    }

    private fun probe(host: String, port: Int): DiscoveredServer? {
        val url = "http://$host:$port"
        val request = Request.Builder().url("$url/api/health").build()
        return runCatching {
            client.newCall(request).execute().use { response ->
                if (response.isSuccessful) veloxServer(url, response.peekBody(MAX_HEALTH_BODY_BYTES).string()) else null
            }
        }.getOrNull()
    }

    // Every network, not just the active one: with a VPN on, the active network is the VPN's.
    // Mobile data is left out, as its private addresses are the carrier's.
    @Suppress("DEPRECATION")
    private fun localSubnets(): List<Pair<Inet4Address, Int>> {
        val connectivity = context.getSystemService(ConnectivityManager::class.java) ?: return emptyList()
        return connectivity.allNetworks
            .filter { network ->
                val capabilities = connectivity.getNetworkCapabilities(network)
                capabilities != null &&
                    (
                        capabilities.hasTransport(NetworkCapabilities.TRANSPORT_WIFI) ||
                            capabilities.hasTransport(NetworkCapabilities.TRANSPORT_ETHERNET)
                        )
            }
            .mapNotNull { connectivity.getLinkProperties(it) }
            .flatMap { it.linkAddresses }
            .mapNotNull { link ->
                val address = link.address as? Inet4Address
                if (address != null && address.isSiteLocalAddress) address to link.prefixLength else null
            }
    }
}

/**
 * The host addresses of the subnet [address]/[prefix]. A subnet bigger than a /24
 * is cut down to the /24 around [address], so a scan asks at most 254 hosts.
 */
internal fun subnetHosts(address: Inet4Address, prefix: Int): List<String> {
    val bits = maxOf(prefix, 24)
    if (bits > 30) return emptyList()
    val network = ByteBuffer.wrap(address.address).int and (-1 shl (32 - bits))
    return (1 until (1 shl (32 - bits)) - 1).map { offset ->
        val ip = network + offset
        "${ip ushr 24 and 255}.${ip ushr 16 and 255}.${ip ushr 8 and 255}.${ip and 255}"
    }
}

/**
 * The server at [url] if [body], its `/api/health` answer, comes from Velox:
 * `{"status":"ok","product":"velox","version":"…"}`, or just `{"status":"ok"}`
 * from servers older than 0.2.1.
 */
internal fun veloxServer(url: String, body: String): DiscoveredServer? = runCatching {
    val json = Json.parseToJsonElement(body).jsonObject
    if (json["status"]?.jsonPrimitive?.contentOrNull != "ok") return@runCatching null
    when {
        json["product"]?.jsonPrimitive?.contentOrNull == "velox" ->
            DiscoveredServer(url, json["version"]?.jsonPrimitive?.contentOrNull)
        json.size == 1 -> DiscoveredServer(url, null)
        else -> null
    }
}.getOrNull()
