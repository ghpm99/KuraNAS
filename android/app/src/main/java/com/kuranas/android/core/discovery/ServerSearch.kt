package com.kuranas.android.core.discovery

import com.kuranas.android.core.server.ServerCheckResult
import com.kuranas.android.core.server.ServerHealthChecker
import kotlinx.coroutines.coroutineScope
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.catch
import kotlinx.coroutines.flow.channelFlow
import kotlinx.coroutines.flow.filterIsInstance
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.util.concurrent.ConcurrentHashMap
import javax.inject.Inject
import javax.inject.Singleton

/**
 * Busca servidores KuraNAS na rede combinando mDNS e broadcast UDP.
 * Só emite candidatos que o `GET /api/v1/health` identifica como KuraNAS, confirmados ou
 * recusando este aparelho, uma vez por endereço.
 */
@Singleton
class ServerSearch internal constructor(
    private val candidateSources: List<() -> Flow<DiscoveredServer>>,
    private val confirmCandidate: suspend (String) -> ServerCheckResult,
    private val searchTimeoutMillis: Long,
) {

    @Inject
    constructor(
        nsdDiscovery: NsdDiscovery,
        udpDiscovery: UdpDiscovery,
        healthChecker: ServerHealthChecker,
    ) : this(
        candidateSources = listOf(nsdDiscovery::discover, udpDiscovery::discover),
        confirmCandidate = healthChecker::check,
        searchTimeoutMillis = SEARCH_TIMEOUT_MILLIS,
    )

    /** Emite só os servidores confirmados de [searchResults]. */
    fun search(): Flow<DiscoveredServer> =
        searchResults().filterIsInstance<ServerSearchResult.Confirmed>().map { it.server }

    /**
     * Emite cada servidor confirmado ou que recusou este aparelho; sem resposta e não-KuraNAS
     * ficam de fora. O fluxo termina quando todas as fontes terminam ou após 10 segundos,
     * o que ocorrer primeiro. Falha de uma fonte não afeta as outras.
     */
    fun searchResults(): Flow<ServerSearchResult> = channelFlow {
        val seenUrls = ConcurrentHashMap.newKeySet<String>()
        withTimeoutOrNull(searchTimeoutMillis) {
            coroutineScope {
                candidateSources.forEach { openSource ->
                    launch {
                        openSource().catch { }.collect { candidate ->
                            if (!seenUrls.add(candidate.url)) return@collect
                            launch {
                                resultFor(candidate, confirmCandidate(candidate.url))?.let { send(it) }
                            }
                        }
                    }
                }
            }
        }
    }

    private fun resultFor(candidate: DiscoveredServer, verdict: ServerCheckResult): ServerSearchResult? =
        when (verdict) {
            ServerCheckResult.Confirmed -> ServerSearchResult.Confirmed(candidate)
            is ServerCheckResult.AccessDenied -> ServerSearchResult.AccessDenied(candidate, verdict.denial.deviceIp)
            ServerCheckResult.NoResponse, ServerCheckResult.NotKuraNas -> null
        }

    companion object {
        const val SEARCH_TIMEOUT_MILLIS = 10_000L
    }
}
