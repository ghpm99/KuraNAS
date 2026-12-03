package com.kuranas.android.feature.diary.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import com.kuranas.android.feature.diary.data.DiaryRepository
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.CompletableDeferred
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class DiaryViewModelTest {

    private val repository = mockk<DiaryRepository>()
    private val reading = DiaryEntryDto(id = 1, name = "Leitura", startTime = "2026-12-01T10:00:00Z")
    private val running = DiaryEntryDto(id = 2, name = "Corrida", startTime = "2026-12-01T11:00:00Z")

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun DiaryViewModel.listedIds() = state.value.entries.map { it.id }

    private fun firstPage(vararg entries: DiaryEntryDto, hasNext: Boolean = false) {
        coEvery { repository.getActivities(1) } returns AppResult.Success(ListPage(entries.toList(), hasNext))
    }

    @Test
    fun `lists the first page of activities`() {
        firstPage(reading, running, hasNext = true)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertFalse(viewModel.state.value.isLoading)
        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertTrue(viewModel.state.value.hasMore)
    }

    @Test
    fun `load more asks for page two and appends it`() {
        firstPage(reading, hasNext = true)
        coEvery { repository.getActivities(2) } returns AppResult.Success(ListPage(listOf(running), hasNext = false))
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.loadMore()

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertFalse(viewModel.state.value.hasMore)
        coVerify(exactly = 1) { repository.getActivities(2) }
    }

    @Test
    fun `load more does nothing without a next page`() {
        firstPage(reading, hasNext = false)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.loadMore()

        assertEquals(listOf(1), viewModel.listedIds())
        coVerify(exactly = 0) { repository.getActivities(2) }
    }

    @Test
    fun `a failed first page shows the server message`() {
        coEvery { repository.getActivities(1) } returns AppResult.Error("diário indisponível")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertEquals("diário indisponível", viewModel.state.value.error)
        assertTrue(viewModel.state.value.entries.isEmpty())
    }

    @Test
    fun `a failed next page keeps the items and retry appends the same page`() {
        firstPage(reading, hasNext = true)
        coEvery { repository.getActivities(2) } returns AppResult.Error("sem rede")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.loadMore()

        assertEquals(listOf(1), viewModel.listedIds())
        assertEquals("sem rede", viewModel.state.value.loadMoreError)

        coEvery { repository.getActivities(2) } returns AppResult.Success(ListPage(listOf(running), hasNext = false))
        viewModel.retryLoadMore()

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertNull(viewModel.state.value.loadMoreError)
        coVerify(exactly = 2) { repository.getActivities(2) }
    }

    @Test
    fun `creating an activity reloads from the first page`() {
        firstPage(reading, hasNext = true)
        coEvery { repository.getActivities(2) } returns AppResult.Success(ListPage(listOf(running), hasNext = false))
        coEvery { repository.createActivity("Nova", "texto") } returns AppResult.Success(running)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.loadMore() }

        firstPage(running, reading, hasNext = false)
        viewModel.createEntry("Nova", "texto")

        assertEquals(listOf(2, 1), viewModel.listedIds())
        coVerify(exactly = 2) { repository.getActivities(1) }
    }

    @Test
    fun `editing an activity reloads from the first page`() {
        firstPage(reading, hasNext = false)
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } returns AppResult.Success(reading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        firstPage(reading.copy(name = "Leitura noturna"), hasNext = false)
        viewModel.updateEntry(reading, "Leitura noturna", "")

        assertEquals("Leitura noturna", viewModel.state.value.entries.single().name)
        assertNull(viewModel.state.value.editingEntry)
        coVerify(exactly = 2) { repository.getActivities(1) }
    }

    @Test
    fun `a successful creation closes the dialog and reloads the first page`() {
        firstPage(reading)
        coEvery { repository.createActivity("Nova", "texto") } returns AppResult.Success(running)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.toggleCreateDialog(true) }

        viewModel.createEntry("Nova", "texto")

        assertFalse(viewModel.state.value.showCreateDialog)
        assertFalse(viewModel.state.value.isCreating)
        assertNull(viewModel.state.value.createError)
        coVerify(exactly = 2) { repository.getActivities(1) }
    }

    @Test
    fun `a failed creation keeps the dialog open with the server message and does not reload`() {
        firstPage(reading)
        coEvery { repository.createActivity("Nova", "texto") } returns AppResult.Error("nome já existe")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.toggleCreateDialog(true) }

        viewModel.createEntry("Nova", "texto")

        assertTrue(viewModel.state.value.showCreateDialog)
        assertFalse(viewModel.state.value.isCreating)
        assertEquals("nome já existe", viewModel.state.value.createError)
        coVerify(exactly = 1) { repository.getActivities(1) }
    }

    @Test
    fun `creating is true while the request is in flight`() {
        firstPage(reading)
        val pendingCreation = CompletableDeferred<AppResult<DiaryEntryDto>>()
        coEvery { repository.createActivity("Nova", "texto") } coAnswers { pendingCreation.await() }
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.toggleCreateDialog(true) }

        viewModel.createEntry("Nova", "texto")

        assertTrue(viewModel.state.value.isCreating)

        pendingCreation.complete(AppResult.Success(running))

        assertFalse(viewModel.state.value.isCreating)
    }

    @Test
    fun `reopening the dialog clears the creation error`() {
        firstPage(reading)
        coEvery { repository.createActivity(any(), any()) } returns AppResult.Error("nome já existe")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.toggleCreateDialog(true) }
        viewModel.createEntry("Nova", "texto")

        viewModel.toggleCreateDialog(false)
        viewModel.toggleCreateDialog(true)

        assertNull(viewModel.state.value.createError)
    }
}
