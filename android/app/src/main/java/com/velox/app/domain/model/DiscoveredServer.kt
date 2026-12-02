package com.velox.app.domain.model

/**
 * A Velox server found by the local network scan on the sign-in screen.
 *
 * @property url Base address, without `/api` (`http://192.168.1.10:8098`).
 * @property version Server version, or null for servers older than 0.2.1, whose
 *   health check doesn't say it.
 */
data class DiscoveredServer(val url: String, val version: String?)
