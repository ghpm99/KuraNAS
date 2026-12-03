package com.kuranas.android.feature.jobs.ui

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.feature.jobs.data.JobStepDto
import com.kuranas.android.feature.jobs.data.JobsRepository
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import javax.inject.Inject

private const val JOB_ID_ARGUMENT = "id"
private const val DETAIL_POLL_INTERVAL_MILLIS = 5_000L

data class JobDetailUiState(
    val isLoading: Boolean = true,
    val job: JobDto? = null,
    val steps: List<JobStepDto> = emptyList(),
    val error: String? = null,
    val isCanceling: Boolean = false,
    val actionErrorMessage: String? = null,
)

@HiltViewModel
class JobDetailViewModel @Inject constructor(
    savedStateHandle: SavedStateHandle,
    private val repository: JobsRepository,
) : ViewModel() {

    private val jobId: Int = savedStateHandle[JOB_ID_ARGUMENT] ?: 0
    private val mutableState = MutableStateFlow(JobDetailUiState())
    val state: StateFlow<JobDetailUiState> = mutableState

    init {
        load()
    }

    fun load() {
        mutableState.update { it.copy(isLoading = true, error = null) }
        viewModelScope.launch {
            when (val jobWithStepsAnswer = fetchJobWithSteps()) {
                is AppResult.Success -> showFetched(jobWithStepsAnswer.data)
                is AppResult.Error -> mutableState.update { it.copy(isLoading = false, error = jobWithStepsAnswer.message) }
            }
        }
    }

    fun refresh() {
        viewModelScope.launch { refreshSilently() }
    }

    fun dismissActionError() {
        mutableState.update { it.copy(actionErrorMessage = null) }
    }

    fun cancelJob() {
        if (mutableState.value.isCanceling) return
        mutableState.update { it.copy(isCanceling = true) }
        viewModelScope.launch {
            val failureMessage = sendCancelAndReload()
            mutableState.update {
                it.copy(isCanceling = false, actionErrorMessage = failureMessage ?: it.actionErrorMessage)
            }
        }
    }

    suspend fun pollWhileInProgress() {
        while (true) {
            delay(DETAIL_POLL_INTERVAL_MILLIS)
            val currentJob = mutableState.value.job
            if (currentJob != null && isJobInProgress(currentJob.status)) refreshSilently()
        }
    }

    private suspend fun refreshSilently() {
        val fetched = fetchJobWithSteps()
        if (fetched is AppResult.Success) showFetched(fetched.data)
        if (fetched is AppResult.Error && mutableState.value.job == null) {
            mutableState.update { it.copy(isLoading = false, error = fetched.message) }
        }
    }

    private suspend fun sendCancelAndReload(): String? {
        val cancelAnswer = repository.cancelJob(jobId)
        if (cancelAnswer is AppResult.Error) return cancelAnswer.message
        return when (val fetched = fetchJobWithSteps()) {
            is AppResult.Success -> {
                showFetched(fetched.data)
                null
            }
            is AppResult.Error -> fetched.message
        }
    }

    private fun showFetched(jobWithSteps: JobWithSteps) {
        mutableState.update {
            it.copy(isLoading = false, error = null, job = jobWithSteps.job, steps = jobWithSteps.steps)
        }
    }

    private suspend fun fetchJobWithSteps(): AppResult<JobWithSteps> {
        val fetchedJob = when (val jobAnswer = repository.getJob(jobId)) {
            is AppResult.Success -> jobAnswer.data
            is AppResult.Error -> return jobAnswer
        }
        val fetchedSteps = when (val stepsAnswer = repository.getJobSteps(jobId)) {
            is AppResult.Success -> stepsAnswer.data
            is AppResult.Error -> return stepsAnswer
        }
        return AppResult.Success(JobWithSteps(fetchedJob, fetchedSteps))
    }
}

private data class JobWithSteps(val job: JobDto, val steps: List<JobStepDto>)
