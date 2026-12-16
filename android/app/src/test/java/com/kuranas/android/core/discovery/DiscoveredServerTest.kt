package com.kuranas.android.core.discovery

import okhttp3.HttpUrl.Companion.toHttpUrl
import org.junit.Assert.assertEquals
import org.junit.Test

class DiscoveredServerTest {

    private fun urlOf(host: String) = DiscoveredServer("nas", host, 8000).url

    @Test
    fun `url de IPv4 nao leva colchetes`() {
        assertEquals("http://192.168.0.10:8000", urlOf("192.168.0.10"))
    }

    @Test
    fun `url de hostname nao leva colchetes`() {
        assertEquals("http://nas.local:8000", urlOf("nas.local"))
    }

    @Test
    fun `url de IPv6 leva colchetes`() {
        assertEquals("http://[fd00::1]:8000", urlOf("fd00::1"))
    }

    @Test
    fun `url de IPv6 ja entre colchetes nao duplica`() {
        assertEquals("http://[fd00::1]:8000", urlOf("[fd00::1]"))
    }

    @Test
    fun `url de IPv6 com zona descarta a zona e leva colchetes`() {
        assertEquals("http://[fe80::1]:8000", urlOf("fe80::1%wlan0"))
    }

    @Test
    fun `urls geradas sao aceitas pelo OkHttp`() {
        listOf("192.168.0.10", "nas.local", "fd00::1", "fe80::1%3").forEach { host ->
            urlOf(host).toHttpUrl()
        }
    }
}
