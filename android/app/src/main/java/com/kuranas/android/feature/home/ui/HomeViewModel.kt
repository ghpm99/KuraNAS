package com.kuranas.android.feature.home.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.home.data.ContinueWatchingEntry
import com.kuranas.android.feature.home.data.HomeRepository
import com.kuranas.android.feature.home.data.RecentFileDto
import com.kuranas.android.feature.home.data.StorageSummary
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.joinAll
import kotlinx.coroutines.launch
import javax.inject.Inject

sealed class HomeBlockState<out T> {
    object Loading : HomeBlockState<Nothing>()
    data class Failed(val message: String) : HomeBlockState<Nothing>()
    data class Loaded<T>(val content: T) : HomeBlockState<T>()
}

data class HomeUiState(
    val continueWatching: HomeBlockState<List<ContinueWatchingEntry>> = HomeBlockState.Loading,
    val storage: HomeBlockState<StorageSummary> = HomeBlockState.Loading,
    val recentFiles: HomeBlockState<List<RecentFileDto>> = HomeBlockState.Loading,
)

private fun <T> HomeBlockState<T>.startingReload(): HomeBlockState<T> =
    if (this is HomeBlockState.Loaded) this else HomeBlockState.Loading

private fun <T> HomeBlockState<T>.afterReload(result: AppResult<T>): HomeBlockState<T> =
    when (result) {
        is AppResult.Success -> HomeBlockState.Loaded(result.data)
        is AppResult.Error -> if (this is HomeBlockState.Loaded) this else HomeBlockState.Failed(result.message)
    }

@HiltViewModel
class HomeViewModel @Inject constructor(private val repository: HomeRepository) : ViewModel() {

    private val _state = MutableStateFlow(HomeUiState())
    val state: StateFlow<HomeUiState> = _state.asStateFlow()

    private val _isRefreshing = MutableStateFlow(false)
    val isRefreshing: StateFlow<Boolean> = _isRefreshing.asStateFlow()

    init {
        loadContinueWatching()
        loadStorage()
        loadRecentFiles()
    }

    fun refresh() {
        viewModelScope.launch {
            _isRefreshing.value = true
            joinAll(loadContinueWatching(), loadStorage(), loadRecentFiles())
            _isRefreshing.value = false
        }
    }

    fun retryContinueWatching() {
        loadContinueWatching()
    }

    fun retryStorage() {
        loadStorage()
    }

    fun retryRecentFiles() {
        loadRecentFiles()
    }

    private fun loadContinueWatching(): Job = viewModelScope.launch {
        _state.update { it.copy(continueWatching = it.continueWatching.startingReload()) }
        val result = repository.getContinueWatching()
        _state.update { it.copy(continueWatching = it.continueWatching.afterReload(result)) }
    }

    private fun loadStorage(): Job = viewModelScope.launch {
        _state.update { it.copy(storage = it.storage.startingReload()) }
        val result = repository.getStorageSummary()
        _state.update { it.copy(storage = it.storage.afterReload(result)) }
    }

    private fun loadRecentFiles(): Job = viewModelScope.launch {
        _state.update { it.copy(recentFiles = it.recentFiles.startingReload()) }
        val result = repository.getRecentFiles()
        _state.update { it.copy(recentFiles = it.recentFiles.afterReload(result)) }
    }
}
