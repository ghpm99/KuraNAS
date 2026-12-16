package com.kuranas.android.core.discovery

import android.content.Context
import android.net.nsd.NsdManager
import android.net.nsd.NsdServiceInfo
import android.os.Build
import android.util.Log
import java.util.concurrent.ConcurrentHashMap

/**
 * Resolve serviços NSD encontrados em [DiscoveredServer]. Usa `registerServiceInfoCallback` na API 34+
 * e `resolveService` na API 33. [close] cancela as resoluções ainda pendentes.
 */
class NsdServiceResolver(private val context: Context, private val nsdManager: NsdManager) {

    private val pendingCallbacks = ConcurrentHashMap<String, NsdManager.ServiceInfoCallback>()

    fun resolve(serviceInfo: NsdServiceInfo, onResolved: (DiscoveredServer) -> Unit) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.UPSIDE_DOWN_CAKE) {
            resolveWithServiceInfoCallback(serviceInfo, onResolved)
            return
        }
        resolveWithLegacyListener(serviceInfo, onResolved)
    }

    fun close() {
        if (Build.VERSION.SDK_INT < Build.VERSION_CODES.UPSIDE_DOWN_CAKE) return
        pendingCallbacks.keys.toList().forEach(::unregisterPendingCallback)
    }

    private fun resolveWithServiceInfoCallback(serviceInfo: NsdServiceInfo, onResolved: (DiscoveredServer) -> Unit) {
        val serviceName = serviceInfo.serviceName
        if (pendingCallbacks.containsKey(serviceName)) return
        val callback = object : NsdManager.ServiceInfoCallback {
            override fun onServiceInfoCallbackRegistrationFailed(errorCode: Int) {
                Log.w(TAG, "Resolve failed for $serviceName: $errorCode")
                pendingCallbacks.remove(serviceName)
            }

            override fun onServiceUpdated(updatedInfo: NsdServiceInfo) {
                val host = ResolvedAddressSelection.hostOf(updatedInfo.hostAddresses) ?: return
                unregisterPendingCallback(serviceName)
                onResolved(DiscoveredServer(updatedInfo.serviceName, host, updatedInfo.port))
            }

            override fun onServiceLost() {
                unregisterPendingCallback(serviceName)
            }

            override fun onServiceInfoCallbackUnregistered() {}
        }
        pendingCallbacks[serviceName] = callback
        nsdManager.registerServiceInfoCallback(serviceInfo, context.mainExecutor, callback)
    }

    private fun unregisterPendingCallback(serviceName: String) {
        val callback = pendingCallbacks.remove(serviceName) ?: return
        try {
            nsdManager.unregisterServiceInfoCallback(callback)
        } catch (_: IllegalArgumentException) {
        }
    }

    @Suppress("DEPRECATION")
    private fun resolveWithLegacyListener(serviceInfo: NsdServiceInfo, onResolved: (DiscoveredServer) -> Unit) {
        nsdManager.resolveService(serviceInfo, object : NsdManager.ResolveListener {
            override fun onResolveFailed(failedInfo: NsdServiceInfo, errorCode: Int) {
                Log.w(TAG, "Resolve failed for ${failedInfo.serviceName}: $errorCode")
            }

            override fun onServiceResolved(resolvedInfo: NsdServiceInfo) {
                val host = resolvedInfo.host?.hostAddress ?: return
                onResolved(DiscoveredServer(resolvedInfo.serviceName, host, resolvedInfo.port))
            }
        })
    }

    private companion object {
        const val TAG = "NsdDiscovery"
    }
}
