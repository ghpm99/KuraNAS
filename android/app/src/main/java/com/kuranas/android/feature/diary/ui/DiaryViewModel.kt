package com.kuranas.android.feature.diary.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.paging.PagedListLoader
import com.kuranas.android.feature.diary.data.DiaryRepository
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class DiaryUiState(
    val isLoading: Boolean = true,
    val isRefreshing: Boolean = false,
    val entries: List<DiaryEntryDto> = emptyList(),
    val isLoadingMore: Boolean = false,
    val hasMore: Boolean = false,
    val loadMoreError: String? = null,
    val error: String? = null,
    val showCreateDialog: Boolean = false,
    val editingEntry: DiaryEntryDto? = null,
)

@HiltViewModel
class DiaryViewModel @Inject constructor(private val repository: DiaryRepository) : ViewModel() {

    private val activitiesLoader = PagedListLoader<DiaryEntryDto>(viewModelScope) { it.id }
    private val dialogs = MutableStateFlow(DiaryDialogs())

    val state: StateFlow<DiaryUiState> = combine(activitiesLoader.state, dialogs) { activities, currentDialogs ->
        DiaryUiState(
            isLoading = activities.isLoading,
            isRefreshing = activities.isRefreshing,
            entries = activities.items,
            isLoadingMore = activities.isLoadingMore,
            hasMore = activities.hasMore,
            loadMoreError = activities.loadMoreError,
            error = activities.error,
            showCreateDialog = currentDialogs.showCreateDialog,
            editingEntry = currentDialogs.editingEntry,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, DiaryUiState())

    fun loadActivities() = activitiesLoader.load { page -> repository.getActivities(page) }

    fun refresh() = activitiesLoader.refresh()

    fun loadMore() = activitiesLoader.loadMore()

    fun retryLoadMore() = activitiesLoader.retryLoadMore()

    fun createEntry(title: String, content: String) {
        viewModelScope.launch {
            repository.createActivity(name = title, description = content)
            dialogs.update { it.copy(showCreateDialog = false) }
            refresh()
        }
    }

    fun updateEntry(entry: DiaryEntryDto, name: String, description: String) {
        viewModelScope.launch {
            repository.editActivity(
                id = entry.id,
                name = name,
                description = description,
                startTime = entry.startTime,
                endedAt = entry.endedAt,
            )
            dialogs.update { it.copy(editingEntry = null) }
            refresh()
        }
    }

    fun toggleCreateDialog(show: Boolean) { dialogs.update { it.copy(showCreateDialog = show) } }
    fun setEditingEntry(entry: DiaryEntryDto?) { dialogs.update { it.copy(editingEntry = entry) } }
}

private data class DiaryDialogs(
    val showCreateDialog: Boolean = false,
    val editingEntry: DiaryEntryDto? = null,
)
