package com.kuranas.android.core.discovery

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.util.Log
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.channels.awaitClose
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.callbackFlow
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class NsdDiscovery @Inject constructor(@ApplicationContext private val context: Context) {

    private val nsdManager = context.getSystemService(Context.NSD_SERVICE) as NsdManager
    private val serviceResolver = NsdServiceResolver(context, nsdManager)
    private val serviceType = "_kuranas._tcp."

    fun discover(): Flow<DiscoveredServer> = callbackFlow {
        val resolvedServers = mutableSetOf<String>()

        val discoveryListener = object : NsdManager.DiscoveryListener {
            override fun onStartDiscoveryFailed(serviceType: String, errorCode: Int) {
                Log.w("NsdDiscovery", "Start failed: $errorCode")
            }
            override fun onStopDiscoveryFailed(serviceType: String, errorCode: Int) {
                Log.w("NsdDiscovery", "Stop failed: $errorCode")
            }
            override fun onDiscoveryStarted(serviceType: String) {
                Log.d("NsdDiscovery", "Discovery started")
            }
            override fun onDiscoveryStopped(serviceType: String) {
                Log.d("NsdDiscovery", "Discovery stopped")
            }
            override fun onServiceLost(serviceInfo: NsdServiceInfo) {}
            override fun onServiceFound(serviceInfo: NsdServiceInfo) {
                if (resolvedServers.contains(serviceInfo.serviceName)) return
                serviceResolver.resolve(serviceInfo) { server ->
                    resolvedServers.add(server.name)
                    trySend(server)
                }
            }
        }

        try {
            nsdManager.discoverServices(serviceType, NsdManager.PROTOCOL_DNS_SD, discoveryListener)
        } catch (e: Exception) {
            Log.e("NsdDiscovery", "Failed to start discovery", e)
        }

        awaitClose {
            serviceResolver.close()
            try { nsdManager.stopServiceDiscovery(discoveryListener) } catch (_: Exception) {}
        }
    }
}
