package com.kuranas.android.feature.diary.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.PagedListLoader
import com.kuranas.android.feature.diary.data.DiaryRepository
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import com.kuranas.android.feature.diary.data.DiarySummaryDto
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import java.time.LocalDate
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
    val isCreating: Boolean = false,
    val createError: String? = null,
    val editingEntry: DiaryEntryDto? = null,
    val isSavingEdit: Boolean = false,
    val editError: String? = null,
    val runningActivity: DiaryEntryDto? = null,
    val isStopping: Boolean = false,
    val repeatingActivityId: Int? = null,
    val actionErrorMessage: String? = null,
    val activityPendingDeletion: DiaryEntryDto? = null,
    val selectedDay: LocalDate = LocalDate.now(),
    val isSelectedDayToday: Boolean = true,
    val summary: DiarySummaryDto? = null,
    val isLoadingSummary: Boolean = false,
    val summaryError: String? = null,
)

@HiltViewModel
class DiaryViewModel @Inject constructor(private val repository: DiaryRepository) : ViewModel() {

    private val activitiesLoader = PagedListLoader<DiaryEntryDto>(viewModelScope) { it.id }
    private val interaction = MutableStateFlow(DiaryInteraction())
    private val summaryState = MutableStateFlow(DaySummaryState())
    private var summaryJob: Job? = null

    val state: StateFlow<DiaryUiState> = combine(activitiesLoader.state, interaction, summaryState) { activities, currentInteraction, daySummary ->
        DiaryUiState(
            isLoading = activities.isLoading,
            isRefreshing = activities.isRefreshing,
            entries = activities.items,
            isLoadingMore = activities.isLoadingMore,
            hasMore = activities.hasMore,
            loadMoreError = activities.loadMoreError,
            error = activities.error,
            showCreateDialog = currentInteraction.showCreateDialog,
            isCreating = currentInteraction.isCreating,
            createError = currentInteraction.createError,
            editingEntry = currentInteraction.editingEntry,
            isSavingEdit = currentInteraction.isSavingEdit,
            editError = currentInteraction.editError,
            runningActivity = activities.items.firstOrNull { it.isRunning },
            isStopping = currentInteraction.isStopping,
            repeatingActivityId = currentInteraction.repeatingActivityId,
            actionErrorMessage = currentInteraction.actionErrorMessage,
            activityPendingDeletion = currentInteraction.activityPendingDeletion,
            selectedDay = daySummary.selectedDay,
            isSelectedDayToday = daySummary.selectedDay == LocalDate.now(),
            summary = daySummary.summary,
            isLoadingSummary = daySummary.isLoading,
            summaryError = daySummary.error,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, DiaryUiState())

    fun loadActivities() {
        activitiesLoader.load { page -> repository.getActivities(page) }
        loadSummary()
    }

    fun refresh() {
        activitiesLoader.refresh()
        loadSummary()
    }

    fun loadSummary() {
        summaryJob?.cancel()
        val requestedDay = summaryState.value.selectedDay
        summaryState.update { it.copy(isLoading = true, error = null) }
        summaryJob = viewModelScope.launch {
            when (val loading = repository.getSummary(requestedDay.toString())) {
                is AppResult.Success -> summaryState.update { it.copy(summary = loading.data, isLoading = false) }
                is AppResult.Error -> summaryState.update { it.copy(summary = null, isLoading = false, error = loading.message) }
            }
        }
    }

    fun selectPreviousDay() = selectDay(summaryState.value.selectedDay.minusDays(1))

    fun selectNextDay() {
        val nextDay = summaryState.value.selectedDay.plusDays(1)
        if (nextDay.isAfter(LocalDate.now())) return
        selectDay(nextDay)
    }

    fun selectToday() = selectDay(LocalDate.now())

    private fun selectDay(day: LocalDate) {
        if (day == summaryState.value.selectedDay) return
        summaryState.update { it.copy(selectedDay = day, summary = null) }
        loadSummary()
    }

    fun loadMore() = activitiesLoader.loadMore()

    fun retryLoadMore() = activitiesLoader.retryLoadMore()

    fun createEntry(name: String, description: String) {
        if (interaction.value.isCreating) return
        interaction.update { it.copy(isCreating = true, createError = null) }
        viewModelScope.launch {
            when (val creation = repository.createActivity(name = name, description = description)) {
                is AppResult.Success -> {
                    interaction.update { it.copy(showCreateDialog = false, isCreating = false) }
                    refresh()
                }
                is AppResult.Error -> interaction.update { it.copy(isCreating = false, createError = creation.message) }
            }
        }
    }

    fun updateEntry(entry: DiaryEntryDto, name: String, description: String, startTime: String, endedAt: String?) {
        if (interaction.value.isSavingEdit) return
        interaction.update { it.copy(isSavingEdit = true, editError = null) }
        viewModelScope.launch {
            val edition = repository.editActivity(
                id = entry.id,
                name = name,
                description = description,
                startTime = startTime,
                endedAt = endedAt,
            )
            when (edition) {
                is AppResult.Success -> {
                    activitiesLoader.replaceItem(edition.data)
                    interaction.update { it.copy(editingEntry = null, isSavingEdit = false) }
                    loadSummary()
                }
                is AppResult.Error -> interaction.update { it.copy(isSavingEdit = false, editError = edition.message) }
            }
        }
    }

    fun stopRunningActivity() {
        if (interaction.value.isStopping) return
        interaction.update { it.copy(isStopping = true, actionErrorMessage = null) }
        viewModelScope.launch {
            when (val stopping = repository.stopRunningActivity()) {
                is AppResult.Success -> {
                    activitiesLoader.replaceItem(stopping.data)
                    interaction.update { it.copy(isStopping = false) }
                    loadSummary()
                }
                is AppResult.Error -> interaction.update { it.copy(isStopping = false, actionErrorMessage = stopping.message) }
            }
        }
    }

    fun repeatActivity(entry: DiaryEntryDto) {
        if (interaction.value.repeatingActivityId != null) return
        interaction.update { it.copy(repeatingActivityId = entry.id, actionErrorMessage = null) }
        viewModelScope.launch {
            when (val repetition = repository.repeatActivity(entry.id)) {
                is AppResult.Success -> {
                    interaction.update { it.copy(repeatingActivityId = null) }
                    refresh()
                }
                is AppResult.Error -> interaction.update { it.copy(repeatingActivityId = null, actionErrorMessage = repetition.message) }
            }
        }
    }

    fun requestDeletion(entry: DiaryEntryDto) {
        interaction.update { it.copy(activityPendingDeletion = entry) }
    }

    fun cancelDeletion() {
        interaction.update { it.copy(activityPendingDeletion = null) }
    }

    fun confirmDeletion() {
        val entry = interaction.value.activityPendingDeletion ?: return
        interaction.update { it.copy(activityPendingDeletion = null) }
        val removedIndex = activitiesLoader.removeItem(entry.id)
        if (removedIndex < 0) return
        viewModelScope.launch {
            val deletion = repository.deleteActivity(entry.id)
            if (deletion !is AppResult.Error) {
                loadSummary()
                return@launch
            }
            activitiesLoader.reinsertItem(removedIndex, entry)
            interaction.update { it.copy(actionErrorMessage = deletion.message) }
        }
    }

    fun dismissActionError() { interaction.update { it.copy(actionErrorMessage = null) } }

    fun toggleCreateDialog(show: Boolean) { interaction.update { it.copy(showCreateDialog = show, createError = null) } }
    fun setEditingEntry(entry: DiaryEntryDto?) { interaction.update { it.copy(editingEntry = entry, editError = null) } }
}

private data class DiaryInteraction(
    val showCreateDialog: Boolean = false,
    val isCreating: Boolean = false,
    val createError: String? = null,
    val editingEntry: DiaryEntryDto? = null,
    val isSavingEdit: Boolean = false,
    val editError: String? = null,
    val isStopping: Boolean = false,
    val repeatingActivityId: Int? = null,
    val actionErrorMessage: String? = null,
    val activityPendingDeletion: DiaryEntryDto? = null,
)

private data class DaySummaryState(
    val selectedDay: LocalDate = LocalDate.now(),
    val summary: DiarySummaryDto? = null,
    val isLoading: Boolean = false,
    val error: String? = null,
)
