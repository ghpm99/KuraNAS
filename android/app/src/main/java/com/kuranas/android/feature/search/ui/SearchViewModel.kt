package com.kuranas.android.feature.search.ui

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.feature.search.data.SearchApi
import com.kuranas.android.feature.search.data.SearchResultsDto
import dagger.Module
import dagger.Provides
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

data class SearchUiState(
    val query: String = "",
    val isLoading: Boolean = false,
    val results: SearchResultsDto? = null,
    val error: String? = null,
)

@HiltViewModel
class SearchViewModel @Inject constructor(
    private val api: SearchApi,
    private val savedStateHandle: SavedStateHandle,
) : ViewModel() {

    private val _state = MutableStateFlow(SearchUiState(query = savedStateHandle[QUERY_KEY] ?: ""))
    val state: StateFlow<SearchUiState> = _state.asStateFlow()
    private var searchJob: Job? = null

    init {
        refresh()
    }

    fun onQueryChange(query: String) {
        savedStateHandle[QUERY_KEY] = query
        _state.update { it.copy(query = query) }
        searchJob?.cancel()
        if (query.isBlank()) {
            _state.update { it.copy(results = null, isLoading = false) }
            return
        }
        searchJob = viewModelScope.launch {
            delay(SEARCH_DEBOUNCE_MILLIS)
            _state.update { it.copy(isLoading = true) }
            runSearch(query)
        }
    }

    fun refresh() {
        val currentQuery = _state.value.query
        if (currentQuery.isBlank()) return
        searchJob?.cancel()
        searchJob = viewModelScope.launch { runSearch(currentQuery) }
    }

    private suspend fun runSearch(query: String) {
        when (val outcome = safeApiCall { api.searchGlobal(query) }) {
            is AppResult.Success -> _state.update { it.copy(isLoading = false, results = outcome.data, error = null) }
            is AppResult.Error -> _state.update { it.copy(isLoading = false, error = outcome.message) }
        }
    }

    private companion object {
        const val SEARCH_DEBOUNCE_MILLIS = 400L
        const val QUERY_KEY = "search_query"
    }
}

@Module
@dagger.hilt.InstallIn(SingletonComponent::class)
object SearchModule {
    @Provides
    @Singleton
    fun provideSearchApi(retrofit: Retrofit): SearchApi = retrofit.create(SearchApi::class.java)
}
