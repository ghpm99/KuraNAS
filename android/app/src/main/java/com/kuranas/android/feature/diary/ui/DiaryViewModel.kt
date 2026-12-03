package com.kuranas.android.feature.diary.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.FIRST_PAGE
import com.kuranas.android.feature.diary.data.DiaryRepository
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

data class DiaryUiState(
    val isLoading: Boolean = true,
    val entries: List<DiaryEntryDto> = emptyList(),
    val error: String? = null,
    val showCreateDialog: Boolean = false,
    val editingEntry: DiaryEntryDto? = null,
)

@HiltViewModel
class DiaryViewModel @Inject constructor(private val repository: DiaryRepository) : ViewModel() {

    private val _state = MutableStateFlow(DiaryUiState())
    val state: StateFlow<DiaryUiState> = _state.asStateFlow()

    init { load() }

    fun load() {
        viewModelScope.launch {
            _state.update { it.copy(isLoading = true, error = null) }
            when (val result = repository.getActivities(page = FIRST_PAGE)) {
                is AppResult.Success -> _state.update { it.copy(isLoading = false, entries = result.data.items) }
                is AppResult.Error -> _state.update { it.copy(isLoading = false, error = result.message) }
            }
        }
    }

    fun createEntry(title: String, content: String) {
        viewModelScope.launch {
            repository.createActivity(name = title, description = content)
            _state.update { it.copy(showCreateDialog = false) }
            load()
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
            _state.update { it.copy(editingEntry = null) }
            load()
        }
    }

    fun toggleCreateDialog(show: Boolean) { _state.update { it.copy(showCreateDialog = show) } }
    fun setEditingEntry(entry: DiaryEntryDto?) { _state.update { it.copy(editingEntry = entry) } }
}
