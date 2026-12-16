package com.kuranas.android.core.discovery

data class DiscoveredServer(val name: String, val host: String, val port: Int) {
    val url: String get() = "http://${urlAuthorityHost(host)}:$port"

    private companion object {
        fun urlAuthorityHost(host: String): String {
            val hostWithoutZone = host.substringBefore('%')
            val isIpv6Literal = hostWithoutZone.contains(':')
            val isAlreadyBracketed = hostWithoutZone.startsWith("[")
            return if (isIpv6Literal && !isAlreadyBracketed) "[$hostWithoutZone]" else hostWithoutZone
        }
    }
}
