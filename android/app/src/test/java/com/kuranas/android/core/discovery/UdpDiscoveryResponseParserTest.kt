package com.kuranas.android.core.discovery

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class UdpDiscoveryResponseParserTest {

    @Test
    fun `valid response uses source address and response port`() {
        val server = UdpDiscoveryResponseParser.parse(
            """{"service":"kuranas","port":8123,"api":"/api/v1"}""",
            "192.168.0.10",
        )
        assertEquals("http://192.168.0.10:8123", server?.url)
    }

    @Test
    fun `other service is ignored`() {
        assertNull(UdpDiscoveryResponseParser.parse("""{"service":"other","port":8000}""", "192.168.0.10"))
    }

    @Test
    fun `invalid json is ignored`() {
        assertNull(UdpDiscoveryResponseParser.parse("not json", "192.168.0.10"))
    }

    @Test
    fun `missing port is ignored`() {
        assertNull(UdpDiscoveryResponseParser.parse("""{"service":"kuranas"}""", "192.168.0.10"))
    }

    @Test
    fun `name from response is used when present`() {
        val server = UdpDiscoveryResponseParser.parse(
            """{"service":"kuranas","port":8000,"api":"/api/v1","name":"meu-nas"}""",
            "192.168.0.10",
        )
        assertEquals("meu-nas", server?.name)
        assertEquals("192.168.0.10", server?.host)
    }

    @Test
    fun `blank name falls back to source address`() {
        val server = UdpDiscoveryResponseParser.parse(
            """{"service":"kuranas","port":8000,"name":"   "}""",
            "192.168.0.10",
        )
        assertEquals("192.168.0.10", server?.name)
    }

    @Test
    fun `old response shape without name falls back to source address`() {
        val server = UdpDiscoveryResponseParser.parse(
            """{"service":"kuranas","port":8000,"api":"/api/v1"}""",
            "192.168.0.10",
        )
        assertEquals("192.168.0.10", server?.name)
    }
}
