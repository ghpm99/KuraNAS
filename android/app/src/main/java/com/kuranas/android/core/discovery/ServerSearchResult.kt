package com.kuranas.android.core.discovery

/** Servidor KuraNAS encontrado na rede e o que o `/health` dele respondeu a este aparelho. */
sealed interface ServerSearchResult {
    val server: DiscoveredServer

    data class Confirmed(override val server: DiscoveredServer) : ServerSearchResult

    /** O servidor é KuraNAS mas recusou este aparelho; [deviceIp] é o IP que ele viu, quando informado. */
    data class AccessDenied(override val server: DiscoveredServer, val deviceIp: String?) : ServerSearchResult
}
