package com.kuranas.android.core.discovery

import java.net.Inet4Address
import java.net.InetAddress

/**
 * Escolhe o endereço a usar de um serviço resolvido: o primeiro IPv4, que é o que a rede doméstica
 * costuma rotear, ou o primeiro endereço disponível quando só há IPv6. Devolve null sem endereços.
 */
object ResolvedAddressSelection {
    fun hostOf(addresses: List<InetAddress>): String? {
        val chosenAddress = addresses.firstOrNull { it is Inet4Address } ?: addresses.firstOrNull()
        return chosenAddress?.hostAddress
    }
}
