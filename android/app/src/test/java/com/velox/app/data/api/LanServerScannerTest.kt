package com.velox.app.data.api

import com.velox.app.domain.model.DiscoveredServer
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.Inet4Address
import java.net.InetAddress

class LanServerScannerTest {

    private fun ip(text: String) = InetAddress.getByName(text) as Inet4Address

    @Test
    fun `subnetHosts lists a 24 without the network and broadcast addresses`() {
        val hosts = subnetHosts(ip("192.168.98.193"), 24)
        assertEquals(254, hosts.size)
        assertEquals("192.168.98.1", hosts.first())
        assertEquals("192.168.98.254", hosts.last())
    }

    @Test
    fun `subnetHosts cuts a bigger subnet down to the 24 around the address`() {
        val hosts = subnetHosts(ip("10.20.30.40"), 16)
        assertEquals(254, hosts.size)
        assertEquals("10.20.30.1", hosts.first())
        assertEquals("10.20.30.254", hosts.last())
    }

    @Test
    fun `subnetHosts keeps a smaller subnet`() {
        assertEquals(
            listOf("172.16.5.129", "172.16.5.130", "172.16.5.131", "172.16.5.132", "172.16.5.133", "172.16.5.134"),
            subnetHosts(ip("172.16.5.130"), 29),
        )
    }

    @Test
    fun `subnetHosts skips point-to-point addresses`() {
        assertTrue(subnetHosts(ip("10.0.0.7"), 31).isEmpty())
        assertTrue(subnetHosts(ip("10.0.0.7"), 32).isEmpty())
    }

    @Test
    fun `veloxServer reads a Velox health check`() {
        assertEquals(
            DiscoveredServer("http://192.168.98.98:8098", "0.2.1"),
            veloxServer("http://192.168.98.98:8098", """{"status":"ok","product":"velox","version":"0.2.1"}"""),
        )
    }

    @Test
    fun `veloxServer takes an older server's health check`() {
        assertEquals(DiscoveredServer("http://10.0.0.2:8098", null), veloxServer("http://10.0.0.2:8098", """{"status":"ok"}"""))
    }

    @Test
    fun `veloxServer ignores other servers`() {
        val url = "http://192.168.98.98:8096"
        assertNull(veloxServer(url, """{"status":"ok","product":"jellyfin"}"""))
        assertNull(veloxServer(url, """{"status":"ok","uptime":12}"""))
        assertNull(veloxServer(url, """{"status":"down","product":"velox"}"""))
        assertNull(veloxServer(url, """["status","ok"]"""))
        assertNull(veloxServer(url, "Healthy"))
        assertNull(veloxServer(url, ""))
    }
}
