package com.kuranas.android.feature.search.ui

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.core.paging.PagedListLoader
import com.kuranas.android.core.paging.PagedListState
import com.kuranas.android.core.paging.toListPage
import com.kuranas.android.feature.search.data.SearchFileDto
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

enum class SearchGroup(val kinds: List<String>) {
    FILES(listOf("document", "image", "archive", "other")),
    MUSIC(listOf("audio")),
    VIDEOS(listOf("video")),
}

data class SearchUiState(
    val query: String = "",
    val isLoading: Boolean = false,
    val results: SearchResultsDto? = null,
    val error: String? = null,
    val expandedGroups: Map<SearchGroup, PagedListState<SearchFileDto>> = emptyMap(),
)

@HiltViewModel
class SearchViewModel @Inject constructor(
    private val api: SearchApi,
    private val savedStateHandle: SavedStateHandle,
) : ViewModel() {

    private val _state = MutableStateFlow(SearchUiState(query = savedStateHandle[QUERY_KEY] ?: ""))
    val state: StateFlow<SearchUiState> = _state.asStateFlow()
    private var searchJob: Job? = null
    private val groupLoaders = SearchGroup.entries.associateWith { PagedListLoader<SearchFileDto>(viewModelScope) { it.id } }

    init {
        groupLoaders.forEach { (group, loader) -> observeGroup(group, loader) }
        refresh()
    }

    private fun observeGroup(group: SearchGroup, loader: PagedListLoader<SearchFileDto>) {
        viewModelScope.launch {
            loader.state.collect { groupState ->
                _state.update { current ->
                    if (group !in current.expandedGroups) current
                    else current.copy(expandedGroups = current.expandedGroups + (group to groupState))
                }
            }
        }
    }

    fun expandGroup(group: SearchGroup) {
        val query = _state.value.query
        if (query.isBlank() || group in _state.value.expandedGroups) return
        val loader = groupLoaders.getValue(group)
        loader.load { page -> fetchGroupPage(query, group, page) }
        _state.update { it.copy(expandedGroups = it.expandedGroups + (group to loader.state.value)) }
    }

    fun loadMore(group: SearchGroup) {
        groupLoaders.getValue(group).loadMore()
    }

    fun retryGroup(group: SearchGroup) {
        groupLoaders.getValue(group).refresh()
    }

    fun retryLoadMore(group: SearchGroup) {
        groupLoaders.getValue(group).retryLoadMore()
    }

    private suspend fun fetchGroupPage(query: String, group: SearchGroup, page: Int): AppResult<ListPage<SearchFileDto>> =
        when (val outcome = safeApiCall { api.searchFilesByKind(query, group.kinds, page, GROUP_PAGE_SIZE) }) {
            is AppResult.Success -> AppResult.Success(outcome.data.toListPage())
            is AppResult.Error -> outcome
        }

    fun onQueryChange(query: String) {
        savedStateHandle[QUERY_KEY] = query
        _state.update { it.copy(query = query, expandedGroups = emptyMap()) }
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
        _state.value.expandedGroups.keys.forEach { groupLoaders.getValue(it).refresh() }
    }

    private suspend fun runSearch(query: String) {
        when (val outcome = safeApiCall { api.searchGlobal(query) }) {
            is AppResult.Success -> _state.update { it.copy(isLoading = false, results = outcome.data, error = null) }
            is AppResult.Error -> _state.update { it.copy(isLoading = false, error = outcome.message) }
        }
    }

    private companion object {
        const val SEARCH_DEBOUNCE_MILLIS = 400L
        const val GROUP_PAGE_SIZE = 30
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
