package com.kuranas.android.core.discovery

import kotlinx.coroutines.flow.toList
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.net.DatagramPacket
import java.net.DatagramSocket
import java.net.InetAddress
import kotlin.concurrent.thread

class UdpBroadcastScanTest {

    private val loopback = InetAddress.getByName("127.0.0.1")
    private val scanCompletionCeilingMillis = 10_000L

    private fun startFakeServer(responsePayloads: List<String>): Pair<DatagramSocket, Thread> {
        val serverSocket = DatagramSocket(0, loopback)
        val worker = thread {
            val buffer = ByteArray(64)
            val probe = DatagramPacket(buffer, buffer.size)
            serverSocket.receive(probe)
            responsePayloads.forEach { payload ->
                val bytes = payload.toByteArray()
                serverSocket.send(DatagramPacket(bytes, bytes.size, probe.address, probe.port))
            }
        }
        return serverSocket to worker
    }

    @Test
    fun `emits deduplicated servers, ends after listen window and releases lock`() = runBlocking {
        val validResponse = """{"service":"kuranas","port":8000,"api":"/api/v1"}"""
        val (serverSocket, worker) = startFakeServer(listOf(validResponse, validResponse, """{"service":"x","port":1}"""))
        val lockEvents = mutableListOf<String>()

        val scan = UdpBroadcastScan(
            acquireMulticastLock = { lockEvents.add("acquire") },
            releaseMulticastLock = { lockEvents.add("release") },
            targetAddress = loopback,
            targetPort = serverSocket.localPort,
            listenMillis = 600,
        )
        val startedAt = System.currentTimeMillis()
        val servers = scan.discover().toList()
        val elapsedMillis = System.currentTimeMillis() - startedAt
        worker.join()
        serverSocket.close()

        assertEquals(listOf("http://127.0.0.1:8000"), servers.map { it.url })
        assertEquals(listOf("acquire", "release"), lockEvents)
        assertTrue("elapsed=$elapsedMillis", elapsedMillis in 500 until scanCompletionCeilingMillis)
    }

    private fun startRepeatingFakeServer(
        respondFromProbeNumber: Int,
        responsePayload: String,
        responsesPerProbe: Int,
        probesReceived: MutableList<String>,
    ): Pair<DatagramSocket, Thread> {
        val serverSocket = DatagramSocket(0, loopback)
        serverSocket.soTimeout = 1500
        val worker = thread {
            val buffer = ByteArray(64)
            try {
                while (true) {
                    val probe = DatagramPacket(buffer, buffer.size)
                    serverSocket.receive(probe)
                    synchronized(probesReceived) { probesReceived.add(String(probe.data, 0, probe.length)) }
                    if (probesReceived.size < respondFromProbeNumber) continue
                    repeat(responsesPerProbe) {
                        val bytes = responsePayload.toByteArray()
                        serverSocket.send(DatagramPacket(bytes, bytes.size, probe.address, probe.port))
                    }
                }
            } catch (_: java.io.IOException) {
            }
        }
        return serverSocket to worker
    }

    @Test
    fun `resends probe every interval and finds responder that only answers the second probe`() = runBlocking {
        val probesReceived = mutableListOf<String>()
        val (serverSocket, worker) = startRepeatingFakeServer(
            respondFromProbeNumber = 2,
            responsePayload = """{"service":"kuranas","port":8000,"api":"/api/v1"}""",
            responsesPerProbe = 2,
            probesReceived = probesReceived,
        )

        val scan = UdpBroadcastScan(
            acquireMulticastLock = {},
            releaseMulticastLock = {},
            targetAddress = loopback,
            targetPort = serverSocket.localPort,
            listenMillis = 900,
            probeIntervalMillis = 200,
        )
        val servers = scan.discover().toList()
        serverSocket.close()
        worker.join()

        assertEquals(listOf("http://127.0.0.1:8000"), servers.map { it.url })
        assertTrue("probes=${probesReceived.size}", probesReceived.size >= 3)
        assertTrue(probesReceived.all { it == UdpBroadcastScan.PROBE_MESSAGE })
    }
}
