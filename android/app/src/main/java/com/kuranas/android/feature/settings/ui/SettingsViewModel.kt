package com.kuranas.android.feature.settings.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.server.ChangeServerAction
import com.kuranas.android.core.server.ServerStore
import com.kuranas.android.feature.files.data.UploadDestination
import com.kuranas.android.feature.files.data.UploadDestinationStore
import com.kuranas.android.feature.settings.data.AboutDto
import com.kuranas.android.feature.settings.data.ConfigApi
import com.kuranas.android.feature.settings.data.ServerSettingsDto
import com.kuranas.android.feature.settings.data.UpdateStatusDto
import dagger.Module
import dagger.Provides
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

data class SettingsUiState(
    val isLoading: Boolean = true,
    val about: AboutDto? = null,
    val isServerReachable: Boolean = false,
    val settings: ServerSettingsDto? = null,
    val updateStatus: UpdateStatusDto? = null,
    val currentServerUrl: String = "",
    val directUploadDestination: UploadDestination? = null,
    val error: String? = null,
)

@HiltViewModel
class SettingsViewModel @Inject constructor(
    private val api: ConfigApi,
    private val serverStore: ServerStore,
    private val changeServerAction: ChangeServerAction,
    private val uploadDestinationStore: UploadDestinationStore,
) : ViewModel() {

    private val _state = MutableStateFlow(SettingsUiState())
    val state: StateFlow<SettingsUiState> = _state.asStateFlow()
    private var loadJob: Job? = null

    init {
        load()
        observeDirectUploadDestination()
    }

    private fun observeDirectUploadDestination() {
        viewModelScope.launch {
            uploadDestinationStore.alwaysSendDestination.collect { destination ->
                _state.update { it.copy(directUploadDestination = destination) }
            }
        }
    }

    fun stopDirectUpload() {
        viewModelScope.launch { uploadDestinationStore.clearAlwaysSendDestination() }
    }

    fun load() = reload(showsLoading = true)

    fun refresh() = reload(showsLoading = false)

    private fun reload(showsLoading: Boolean) {
        loadJob?.cancel()
        loadJob = viewModelScope.launch {
            if (showsLoading) _state.update { it.copy(isLoading = true) }
            val about = safeApiCall { api.getAbout() }
            val settings = safeApiCall { api.getSettings() }
            val updateStatus = safeApiCall { api.getUpdateStatus() }
            val serverUrl = serverStore.serverUrl.first()
            _state.update {
                it.copy(
                    isLoading = false,
                    about = (about as? AppResult.Success)?.data,
                    isServerReachable = about is AppResult.Success,
                    settings = (settings as? AppResult.Success)?.data,
                    updateStatus = (updateStatus as? AppResult.Success)?.data,
                    currentServerUrl = serverUrl ?: "",
                    error = (about as? AppResult.Error)?.message,
                )
            }
        }
    }

    fun changeServer() {
        viewModelScope.launch { changeServerAction.changeServer() }
    }
}

@Module
@dagger.hilt.InstallIn(SingletonComponent::class)
object ConfigModule {
    @Provides
    @Singleton
    fun provideConfigApi(retrofit: Retrofit): ConfigApi = retrofit.create(ConfigApi::class.java)
}
