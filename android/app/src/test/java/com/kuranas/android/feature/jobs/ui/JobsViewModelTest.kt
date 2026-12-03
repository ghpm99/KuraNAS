package com.kuranas.android.feature.jobs.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.feature.jobs.data.JobsRepository
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import kotlinx.coroutines.launch
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class JobsViewModelTest {

    private val repository = mockk<JobsRepository>()
    private val runningScan = JobDto(id = 1, typeLabel = "Varredura", status = "running")
    private val completedThumbnails = JobDto(id = 2, typeLabel = "Miniaturas", status = "completed")
    private val queuedBackup = JobDto(id = 3, typeLabel = "Backup", status = "queued")

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun stubPage(page: Int, hasNext: Boolean, vararg jobs: JobDto) {
        coEvery { repository.getJobs(page) } returns AppResult.Success(ListPage(jobs.toList(), hasNext))
    }

    private fun JobsViewModel.listedIds() = state.value.jobs.map { it.id }

    @Test
    fun `loads the first page on creation`() {
        stubPage(1, false, runningScan, completedThumbnails)

        val viewModel = JobsViewModel(repository)

        assertFalse(viewModel.state.value.isLoading)
        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertFalse(viewModel.state.value.hasMore)
    }

    @Test
    fun `loadMore appends the second page and stops when there is no next page`() {
        stubPage(1, true, runningScan)
        stubPage(2, false, completedThumbnails)
        val viewModel = JobsViewModel(repository)
        assertTrue(viewModel.state.value.hasMore)

        viewModel.loadMore()
        viewModel.loadMore()

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertFalse(viewModel.state.value.hasMore)
        coVerify(exactly = 1) { repository.getJobs(2) }
        coVerify(exactly = 0) { repository.getJobs(3) }
    }

    @Test
    fun `successful cancel replaces the job in place`() {
        stubPage(1, false, runningScan, completedThumbnails)
        coEvery { repository.cancelJob(1) } returns AppResult.Success(Unit)
        coEvery { repository.getJob(1) } returns AppResult.Success(runningScan.copy(status = "canceled"))
        val viewModel = JobsViewModel(repository)

        viewModel.cancelJob(1)

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertEquals("canceled", viewModel.state.value.jobs.first().status)
        assertTrue(viewModel.state.value.cancelingJobIds.isEmpty())
    }

    @Test
    fun `failed cancel exposes the server message and keeps the job`() {
        stubPage(1, false, runningScan)
        coEvery { repository.cancelJob(1) } returns AppResult.Error("não foi possível cancelar")
        val viewModel = JobsViewModel(repository)

        viewModel.cancelJob(1)

        assertEquals("não foi possível cancelar", viewModel.state.value.actionErrorMessage)
        assertEquals("running", viewModel.state.value.jobs.single().status)
        assertTrue(viewModel.state.value.cancelingJobIds.isEmpty())
        viewModel.dismissActionError()
        assertEquals(null, viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `second cancel while the first is pending sends only one request`() {
        stubPage(1, false, runningScan)
        val pendingCancel = CompletableDeferred<AppResult<Unit>>()
        coEvery { repository.cancelJob(1) } coAnswers { pendingCancel.await() }
        coEvery { repository.getJob(1) } returns AppResult.Success(runningScan.copy(cancelRequested = true))
        val viewModel = JobsViewModel(repository)

        viewModel.cancelJob(1)
        viewModel.cancelJob(1)
        assertEquals(setOf(1), viewModel.state.value.cancelingJobIds)
        pendingCancel.complete(AppResult.Success(Unit))

        coVerify(exactly = 1) { repository.cancelJob(1) }
        assertTrue(viewModel.state.value.jobs.single().cancelRequested)
    }

    @Test
    fun `polling replaces only in-progress jobs and keeps later pages`() = runTest {
        stubPage(1, true, runningScan, completedThumbnails)
        stubPage(2, false, queuedBackup)
        coEvery { repository.getJob(1) } returns AppResult.Success(runningScan.copy(status = "completed"))
        coEvery { repository.getJob(3) } returns AppResult.Success(queuedBackup.copy(status = "running"))
        val viewModel = JobsViewModel(repository)
        viewModel.loadMore()

        backgroundScope.launch { viewModel.pollInProgressJobs() }
        advanceTimeBy(5_001)

        assertEquals(listOf(1, 2, 3), viewModel.listedIds())
        assertEquals(listOf("completed", "completed", "running"), viewModel.state.value.jobs.map { it.status })
        coVerify(exactly = 0) { repository.getJob(2) }
        coVerify(exactly = 1) { repository.getJobs(1) }
    }
}
