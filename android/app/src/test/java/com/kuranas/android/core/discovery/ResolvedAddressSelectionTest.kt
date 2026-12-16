package com.kuranas.android.core.discovery

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import java.net.InetAddress

class ResolvedAddressSelectionTest {

    private val ipv4Address = InetAddress.getByAddress(byteArrayOf(192.toByte(), 168.toByte(), 0, 10))
    private val ipv6Address = InetAddress.getByName("fd00::1")

    @Test
    fun `sem enderecos devolve null`() {
        assertNull(ResolvedAddressSelection.hostOf(emptyList()))
    }

    @Test
    fun `prefere IPv4 mesmo quando o IPv6 vem primeiro`() {
        assertEquals("192.168.0.10", ResolvedAddressSelection.hostOf(listOf(ipv6Address, ipv4Address)))
    }

    @Test
    fun `so com IPv6 usa o IPv6`() {
        assertEquals("fd00:0:0:0:0:0:0:1", ResolvedAddressSelection.hostOf(listOf(ipv6Address)))
    }
}
