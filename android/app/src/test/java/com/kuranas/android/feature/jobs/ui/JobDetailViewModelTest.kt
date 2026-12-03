package com.kuranas.android.feature.jobs.ui

import androidx.lifecycle.SavedStateHandle
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.feature.jobs.data.JobStepDto
import com.kuranas.android.feature.jobs.data.JobsRepository
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class JobDetailViewModelTest {

    private val repository = mockk<JobsRepository>()
    private val runningScan = JobDto(id = 7, typeLabel = "Varredura", status = "running")
    private val completedScan = JobDto(id = 7, typeLabel = "Varredura", status = "completed")
    private val failedStep = JobStepDto(
        id = 1,
        type = "scan_files",
        typeLabel = "Ler arquivos",
        status = "failed",
        attempts = 3,
        maxAttempts = 3,
        lastError = "disco indisponível",
    )

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun stubJob(job: JobDto, vararg steps: JobStepDto) {
        coEvery { repository.getJob(7) } returns AppResult.Success(job)
        coEvery { repository.getJobSteps(7) } returns AppResult.Success(steps.toList())
    }

    private fun createViewModel() = JobDetailViewModel(SavedStateHandle(mapOf("id" to 7)), repository)

    @Test
    fun `loads job and steps by the id from the saved state`() {
        stubJob(runningScan, failedStep)

        val viewModel = createViewModel()

        assertFalse(viewModel.state.value.isLoading)
        assertEquals(7, viewModel.state.value.job?.id)
        assertEquals(listOf(1), viewModel.state.value.steps.map { it.id })
    }

    @Test
    fun `server error on load is exposed verbatim`() {
        coEvery { repository.getJob(7) } returns AppResult.Error("Tarefa não encontrada")

        val viewModel = createViewModel()

        assertEquals("Tarefa não encontrada", viewModel.state.value.error)
        assertFalse(viewModel.state.value.isLoading)
        assertNull(viewModel.state.value.job)
    }

    @Test
    fun `failed step exposes its label and last error`() {
        stubJob(completedScan, failedStep)

        val step = createViewModel().state.value.steps.single()

        assertEquals("Ler arquivos", step.title)
        assertEquals("disco indisponível", step.error)
    }

    @Test
    fun `step title falls back to the raw type when the label is empty`() {
        stubJob(completedScan, failedStep.copy(typeLabel = ""))

        assertEquals("scan_files", createViewModel().state.value.steps.single().title)
    }

    @Test
    fun `cancel success reloads the job`() {
        stubJob(runningScan)
        val viewModel = createViewModel()
        coEvery { repository.cancelJob(7) } returns AppResult.Success(Unit)
        stubJob(JobDto(id = 7, status = "canceled"))

        viewModel.cancelJob()

        assertEquals("canceled", viewModel.state.value.job?.status)
        assertFalse(viewModel.state.value.isCanceling)
        assertNull(viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `cancel error shows the server message and does not duplicate the request`() {
        stubJob(runningScan)
        val viewModel = createViewModel()
        val cancelAnswer = CompletableDeferred<AppResult<Unit>>()
        coEvery { repository.cancelJob(7) } coAnswers { cancelAnswer.await() }

        viewModel.cancelJob()
        viewModel.cancelJob()
        assertEquals(true, viewModel.state.value.isCanceling)
        cancelAnswer.complete(AppResult.Error("Não foi possível cancelar"))

        coVerify(exactly = 1) { repository.cancelJob(7) }
        assertEquals("Não foi possível cancelar", viewModel.state.value.actionErrorMessage)
        assertFalse(viewModel.state.value.isCanceling)
        viewModel.dismissActionError()
        assertNull(viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `polling refreshes while in progress and stops when the job finishes without returning to loading`() = runTest {
        stubJob(runningScan)
        val viewModel = createViewModel()
        stubJob(completedScan, failedStep)

        backgroundScope.launch { viewModel.pollWhileInProgress() }
        advanceTimeBy(5_001)

        assertEquals("completed", viewModel.state.value.job?.status)
        assertEquals(1, viewModel.state.value.steps.size)
        assertFalse(viewModel.state.value.isLoading)
        advanceTimeBy(15_000)
        coVerify(exactly = 2) { repository.getJob(7) }
    }

    @Test
    fun `polling error keeps the content already shown`() = runTest {
        stubJob(runningScan, failedStep)
        val viewModel = createViewModel()
        coEvery { repository.getJob(7) } returns AppResult.Error("sem conexão")

        backgroundScope.launch { viewModel.pollWhileInProgress() }
        advanceTimeBy(5_001)

        assertNotNull(viewModel.state.value.job)
        assertNull(viewModel.state.value.error)
        assertFalse(viewModel.state.value.isLoading)
        assertEquals(1, viewModel.state.value.steps.size)
    }
}
