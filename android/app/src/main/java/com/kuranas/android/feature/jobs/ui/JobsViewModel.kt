package com.kuranas.android.feature.jobs.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.PagedListLoader
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.feature.jobs.data.JobsRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

private const val IN_PROGRESS_POLL_INTERVAL_MILLIS = 5_000L

data class JobsUiState(
    val isLoading: Boolean = true,
    val isRefreshing: Boolean = false,
    val jobs: List<JobDto> = emptyList(),
    val isLoadingMore: Boolean = false,
    val hasMore: Boolean = false,
    val loadMoreError: String? = null,
    val error: String? = null,
    val actionErrorMessage: String? = null,
    val cancelingJobIds: Set<Int> = emptySet(),
)

@HiltViewModel
class JobsViewModel @Inject constructor(private val repository: JobsRepository) : ViewModel() {

    private val jobsLoader = PagedListLoader<JobDto>(viewModelScope) { it.id }
    private val interaction = MutableStateFlow(JobsInteraction())

    val state: StateFlow<JobsUiState> = combine(jobsLoader.state, interaction) { jobsPage, currentInteraction ->
        JobsUiState(
            isLoading = jobsPage.isLoading,
            isRefreshing = jobsPage.isRefreshing,
            jobs = jobsPage.items,
            isLoadingMore = jobsPage.isLoadingMore,
            hasMore = jobsPage.hasMore,
            loadMoreError = jobsPage.loadMoreError,
            error = jobsPage.error,
            actionErrorMessage = currentInteraction.actionErrorMessage,
            cancelingJobIds = currentInteraction.cancelingJobIds,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, JobsUiState())

    init {
        load()
    }

    fun load() = jobsLoader.load(repository::getJobs)

    fun refresh() = jobsLoader.refresh()

    fun loadMore() = jobsLoader.loadMore()

    fun retryLoadMore() = jobsLoader.retryLoadMore()

    fun dismissActionError() {
        interaction.update { it.copy(actionErrorMessage = null) }
    }

    fun cancelJob(jobId: Int) {
        if (jobId in interaction.value.cancelingJobIds) return
        interaction.update { it.copy(cancelingJobIds = it.cancelingJobIds + jobId) }
        viewModelScope.launch {
            val failureMessage = sendCancelAndReloadJob(jobId)
            interaction.update {
                it.copy(
                    cancelingJobIds = it.cancelingJobIds - jobId,
                    actionErrorMessage = failureMessage ?: it.actionErrorMessage,
                )
            }
        }
    }

    suspend fun pollInProgressJobs() {
        while (true) {
            delay(IN_PROGRESS_POLL_INTERVAL_MILLIS)
            refreshInProgressJobs()
        }
    }

    suspend fun refreshInProgressJobs() {
        val inProgressJobIds = jobsLoader.state.value.items.filter { isJobInProgress(it.status) }.map { it.id }
        inProgressJobIds.forEach { jobId ->
            val fetchedJob = repository.getJob(jobId)
            if (fetchedJob is AppResult.Success) jobsLoader.replaceItem(fetchedJob.data)
        }
    }

    private suspend fun sendCancelAndReloadJob(jobId: Int): String? {
        val cancelAnswer = repository.cancelJob(jobId)
        if (cancelAnswer is AppResult.Error) return cancelAnswer.message
        return when (val fetchedJob = repository.getJob(jobId)) {
            is AppResult.Success -> {
                jobsLoader.replaceItem(fetchedJob.data)
                null
            }
            is AppResult.Error -> fetchedJob.message
        }
    }
}

private data class JobsInteraction(
    val actionErrorMessage: String? = null,
    val cancelingJobIds: Set<Int> = emptySet(),
)
