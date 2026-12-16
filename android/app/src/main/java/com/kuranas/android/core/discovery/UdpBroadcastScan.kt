package com.kuranas.android.core.discovery

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.flow.flowOn
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import java.net.SocketTimeoutException

internal class UdpBroadcastScan(
    private val acquireMulticastLock: () -> Unit,
    private val releaseMulticastLock: () -> Unit,
    private val targetAddress: InetAddress,
    private val targetPort: Int,
    private val listenMillis: Long,
    private val probeIntervalMillis: Long = DEFAULT_PROBE_INTERVAL_MILLIS,
    private val currentTimeMillis: () -> Long = System::currentTimeMillis,
) {

    fun discover(): Flow<DiscoveredServer> = flow {
        acquireMulticastLock()
        try {
            DatagramSocket().use { socket ->
                socket.broadcast = true
                probeUntilDeadline(socket) { emit(it) }
            }
        } finally {
            releaseMulticastLock()
        }
    }.flowOn(Dispatchers.IO)

    private fun sendProbe(socket: DatagramSocket) {
        val probe = PROBE_MESSAGE.toByteArray(Charsets.UTF_8)
        socket.send(DatagramPacket(probe, probe.size, targetAddress, targetPort))
    }

    private suspend fun probeUntilDeadline(socket: DatagramSocket, onServer: suspend (DiscoveredServer) -> Unit) {
        val seenUrls = mutableSetOf<String>()
        val deadline = currentTimeMillis() + listenMillis
        while (currentTimeMillis() < deadline) {
            sendProbe(socket)
            val nextProbeAt = minOf(currentTimeMillis() + probeIntervalMillis, deadline)
            collectResponsesUntil(socket, nextProbeAt, seenUrls, onServer)
        }
    }

    private suspend fun collectResponsesUntil(
        socket: DatagramSocket,
        until: Long,
        seenUrls: MutableSet<String>,
        onServer: suspend (DiscoveredServer) -> Unit,
    ) {
        val buffer = ByteArray(RESPONSE_BUFFER_SIZE)
        while (true) {
            val remainingMillis = until - currentTimeMillis()
            if (remainingMillis <= 0) return
            socket.soTimeout = remainingMillis.toInt()
            val packet = DatagramPacket(buffer, buffer.size)
            try {
                socket.receive(packet)
            } catch (_: SocketTimeoutException) {
                return
            }
            val payload = String(packet.data, 0, packet.length, Charsets.UTF_8)
            val server = UdpDiscoveryResponseParser.parse(payload, packet.address.hostAddress ?: continue)
            if (server != null && seenUrls.add(server.url)) onServer(server)
        }
    }

    companion object {
        const val PROBE_MESSAGE = "KURANAS_DISCOVER"
        const val DEFAULT_PROBE_INTERVAL_MILLIS = 2000L
        private const val RESPONSE_BUFFER_SIZE = 1024
    }
}
