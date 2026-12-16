package com.kuranas.android.core.server

import android.content.Context
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject

/** Informa se o aparelho tem uma rede padrão com acesso à internet ou à rede local ativa. */
class NetworkAvailability @Inject constructor(@ApplicationContext private val context: Context) {

    fun hasActiveNetwork(): Boolean {
        val connectivityManager = context.getSystemService(ConnectivityManager::class.java) ?: return false
        val activeNetwork = connectivityManager.activeNetwork ?: return false
        return connectivityManager.getNetworkCapabilities(activeNetwork) != null
    }
}
