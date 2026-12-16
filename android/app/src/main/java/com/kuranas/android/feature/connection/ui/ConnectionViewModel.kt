package com.kuranas.android.feature.connection.ui

import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.R
import com.kuranas.android.core.discovery.DiscoveredServer
import com.kuranas.android.core.discovery.ServerSearch
import com.kuranas.android.core.discovery.ServerSearchResult
import com.kuranas.android.core.server.ManualServerAddress
import com.kuranas.android.core.server.ReconnectionOutcome
import com.kuranas.android.core.server.ServerCheckResult
import com.kuranas.android.core.server.ServerHealthChecker
import com.kuranas.android.core.server.ServerReconnection
import com.kuranas.android.core.server.ServerSelectionEvents
import com.kuranas.android.core.server.ServerState
import com.kuranas.android.core.server.ServerStore
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class RememberedServer(val name: String?, val address: String)

data class ConnectionUiState(
    val rememberedServer: RememberedServer? = null,
    val isRetryingRememberedServer: Boolean = false,
    val isDiscovering: Boolean = false,
    val discovered: List<DiscoveredServer> = emptyList(),
    val accessDenied: List<ServerSearchResult.AccessDenied> = emptyList(),
    val hasSearchFinishedEmpty: Boolean = false,
    val manualUrl: String = "",
    val isCheckingManualAddress: Boolean = false,
    val error: String? = null,
)

@HiltViewModel
class ConnectionViewModel @Inject constructor(
    private val serverSearch: ServerSearch,
    private val serverStore: ServerStore,
    private val serverHealthChecker: ServerHealthChecker,
    private val serverReconnection: ServerReconnection,
    private val serverSelectionEvents: ServerSelectionEvents,
    @ApplicationContext private val context: Context,
) : ViewModel() {

    private val _state = MutableStateFlow(ConnectionUiState())
    val state: StateFlow<ConnectionUiState> = _state.asStateFlow()

    private var discoveryJob: Job? = null

    init {
        loadRememberedServer()
        startDiscovery()
    }

    private fun loadRememberedServer() {
        viewModelScope.launch {
            val remembered = rememberedServerOf(serverStore.serverState.first())
            _state.update { it.copy(rememberedServer = remembered) }
        }
    }

    private fun rememberedServerOf(serverState: ServerState): RememberedServer? = when (serverState) {
        is ServerState.Found -> RememberedServer(serverState.name, serverState.url)
        is ServerState.Manual -> RememberedServer(null, serverState.url)
        else -> null
    }

    fun retryRememberedServer() {
        if (_state.value.rememberedServer == null || _state.value.isRetryingRememberedServer) return
        _state.update { it.copy(isRetryingRememberedServer = true, error = null) }
        viewModelScope.launch {
            try {
                when (val outcome = serverReconnection.ensureReachable()) {
                    ReconnectionOutcome.Reachable, ReconnectionOutcome.Relocated -> serverSelectionEvents.notifyServerSelected()
                    is ReconnectionOutcome.AccessDenied -> showAccessDenied(outcome.denial.deviceIp)
                    ReconnectionOutcome.NoServer, ReconnectionOutcome.Unreachable -> showError(R.string.connection_no_response)
                }
            } finally {
                _state.update { it.copy(isRetryingRememberedServer = false) }
            }
        }
    }

    fun startDiscovery() {
        discoveryJob?.cancel()
        _state.update {
            it.copy(isDiscovering = true, discovered = emptyList(), accessDenied = emptyList(), hasSearchFinishedEmpty = false, error = null)
        }
        discoveryJob = viewModelScope.launch {
            try {
                serverSearch.searchResults().collect(::addSearchResult)
                finishDiscovery()
            } catch (cancellation: CancellationException) {
                throw cancellation
            } catch (_: Exception) {
                _state.update { it.copy(error = context.getString(R.string.connection_discovery_failed)) }
                finishDiscovery()
            }
        }
    }

    private fun addSearchResult(result: ServerSearchResult) {
        _state.update {
            when (result) {
                is ServerSearchResult.Confirmed -> it.copy(discovered = it.discovered + result.server)
                is ServerSearchResult.AccessDenied -> it.copy(accessDenied = it.accessDenied + result)
            }
        }
    }

    private fun finishDiscovery() {
        _state.update {
            it.copy(isDiscovering = false, hasSearchFinishedEmpty = it.discovered.isEmpty() && it.accessDenied.isEmpty())
        }
    }

    fun onManualUrlChange(url: String) {
        _state.update { it.copy(manualUrl = url, error = null) }
    }

    fun connectToDiscovered(server: DiscoveredServer) {
        viewModelScope.launch {
            serverStore.saveDiscovered(server.url, server.name)
            serverSelectionEvents.notifyServerSelected()
        }
    }

    fun connectManual() {
        val normalizedUrl = ManualServerAddress.normalize(_state.value.manualUrl)
        if (normalizedUrl == null) {
            showError(R.string.connection_invalid_address)
            return
        }
        _state.update { it.copy(isCheckingManualAddress = true, error = null) }
        viewModelScope.launch {
            try {
                when (val result = serverHealthChecker.check(normalizedUrl)) {
                    ServerCheckResult.Confirmed -> {
                        serverStore.saveManual(normalizedUrl)
                        serverSelectionEvents.notifyServerSelected()
                    }
                    ServerCheckResult.NoResponse -> showError(R.string.connection_no_response)
                    ServerCheckResult.NotKuraNas -> showError(R.string.connection_not_kuranas)
                    is ServerCheckResult.AccessDenied -> showAccessDenied(result.denial.deviceIp)
                }
            } finally {
                _state.update { it.copy(isCheckingManualAddress = false) }
            }
        }
    }

    private fun showAccessDenied(deviceIp: String?) {
        val message = deviceIp?.let { context.getString(R.string.connection_access_denied_with_ip, it) }
            ?: context.getString(R.string.connection_access_denied)
        _state.update { it.copy(error = message) }
    }

    private fun showError(messageResId: Int) {
        _state.update { it.copy(error = context.getString(messageResId)) }
    }
}
