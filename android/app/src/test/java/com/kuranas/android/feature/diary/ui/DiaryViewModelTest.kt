package com.kuranas.android.feature.diary.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import com.kuranas.android.feature.diary.data.DiaryRepository
import com.kuranas.android.feature.diary.data.DiarySummaryDto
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
import java.time.LocalDate

@OptIn(ExperimentalCoroutinesApi::class)
class DiaryViewModelTest {

    private val repository = mockk<DiaryRepository>()
    private val reading = DiaryEntryDto(id = 1, name = "Leitura", startTime = "2026-12-01T10:00:00Z")
    private val running = DiaryEntryDto(id = 2, name = "Corrida", startTime = "2026-12-01T11:00:00Z")

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        coEvery { repository.getSummary(any()) } returns AppResult.Success(DiarySummaryDto())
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
    fun `a successful edit swaps the item for the returned one without reloading`() {
        firstPage(reading, running)
        val edited = reading.copy(name = "Leitura noturna", description = "capítulo 3")
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } returns AppResult.Success(edited)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.setEditingEntry(reading) }

        viewModel.updateEntry(reading, "Leitura noturna", "capítulo 3", reading.startTime, reading.endedAt)

        assertEquals(edited, viewModel.state.value.entries.first { it.id == reading.id })
        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertNull(viewModel.state.value.editingEntry)
        assertNull(viewModel.state.value.editError)
        assertFalse(viewModel.state.value.isSavingEdit)
        coVerify(exactly = 1) { repository.getActivities(1) }
    }

    @Test
    fun `an edit sends the new name, description and the chosen start and end`() {
        firstPage(finishedReading)
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } returns AppResult.Success(finishedReading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.updateEntry(finishedReading, "Novo nome", "Nova descrição", "2026-12-04T08:30:00-03:00", null)

        coVerify {
            repository.editActivity(
                id = finishedReading.id,
                name = "Novo nome",
                description = "Nova descrição",
                startTime = "2026-12-04T08:30:00-03:00",
                endedAt = null,
            )
        }
    }

    @Test
    fun `a failed edit keeps the dialog open with the server message and leaves the list intact`() {
        firstPage(reading, running)
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } returns AppResult.Error("conflito com Corrida")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.setEditingEntry(reading) }

        viewModel.updateEntry(reading, "Outro", "texto", reading.startTime, reading.endedAt)

        assertEquals(reading, viewModel.state.value.editingEntry)
        assertEquals("conflito com Corrida", viewModel.state.value.editError)
        assertFalse(viewModel.state.value.isSavingEdit)
        assertEquals(listOf(reading, running), viewModel.state.value.entries)
        coVerify(exactly = 1) { repository.getActivities(1) }
    }

    @Test
    fun `saving an edit is true while the request is in flight`() {
        firstPage(reading)
        val pendingEdition = CompletableDeferred<AppResult<DiaryEntryDto>>()
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } coAnswers { pendingEdition.await() }
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.setEditingEntry(reading) }

        viewModel.updateEntry(reading, "Novo", "texto", reading.startTime, reading.endedAt)

        assertTrue(viewModel.state.value.isSavingEdit)

        pendingEdition.complete(AppResult.Success(reading.copy(name = "Novo")))

        assertFalse(viewModel.state.value.isSavingEdit)
    }

    @Test
    fun `reopening the edit dialog clears the edit error`() {
        firstPage(reading)
        coEvery { repository.editActivity(any(), any(), any(), any(), any()) } returns AppResult.Error("inválido")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities(); it.setEditingEntry(reading) }
        viewModel.updateEntry(reading, "", "", reading.startTime, reading.endedAt)

        viewModel.setEditingEntry(null)
        viewModel.setEditingEntry(reading)

        assertNull(viewModel.state.value.editError)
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

    private val finishedReading = reading.copy(endedAt = "2026-12-01T10:30:00Z")

    @Test
    fun `running activity is the first entry without ended_at`() {
        firstPage(finishedReading, running)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertEquals(running, viewModel.state.value.runningActivity)
    }

    @Test
    fun `running activity is null when every entry has ended`() {
        firstPage(finishedReading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertNull(viewModel.state.value.runningActivity)
    }

    @Test
    fun `stopping swaps the item for the returned one and clears the running activity`() {
        firstPage(finishedReading, running)
        val stopped = running.copy(endedAt = "2026-12-01T12:00:00Z", duration = 3600)
        coEvery { repository.stopRunningActivity() } returns AppResult.Success(stopped)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.stopRunningActivity()

        assertNull(viewModel.state.value.runningActivity)
        assertEquals(stopped, viewModel.state.value.entries.first { it.id == running.id })
        assertFalse(viewModel.state.value.isStopping)
    }

    @Test
    fun `stopping failure exposes the server message and keeps the running activity`() {
        firstPage(running)
        coEvery { repository.stopRunningActivity() } returns AppResult.Error("Nada em andamento")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.stopRunningActivity()

        assertEquals("Nada em andamento", viewModel.state.value.actionErrorMessage)
        assertEquals(running, viewModel.state.value.runningActivity)
        assertFalse(viewModel.state.value.isStopping)
    }

    @Test
    fun `is stopping while the request is in flight`() {
        firstPage(running)
        val pendingStop = CompletableDeferred<AppResult<DiaryEntryDto>>()
        coEvery { repository.stopRunningActivity() } coAnswers { pendingStop.await() }
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.stopRunningActivity()
        assertTrue(viewModel.state.value.isStopping)

        pendingStop.complete(AppResult.Success(running.copy(endedAt = "2026-12-01T12:00:00Z")))
        assertFalse(viewModel.state.value.isStopping)
    }

    @Test
    fun `dismiss action error clears the message`() {
        firstPage(running)
        coEvery { repository.stopRunningActivity() } returns AppResult.Error("Nada em andamento")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }
        viewModel.stopRunningActivity()

        viewModel.dismissActionError()

        assertNull(viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `repeating an activity calls the repeat endpoint and reloads the first page`() {
        firstPage(reading)
        coEvery { repository.repeatActivity(1) } returns AppResult.Success(running)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        firstPage(running, reading)
        viewModel.repeatActivity(reading)

        coVerify(exactly = 1) { repository.repeatActivity(1) }
        coVerify(exactly = 2) { repository.getActivities(1) }
        assertEquals(listOf(2, 1), viewModel.listedIds())
        assertNull(viewModel.state.value.repeatingActivityId)
    }

    @Test
    fun `repeating failure exposes the server message and does not reload`() {
        firstPage(reading)
        coEvery { repository.repeatActivity(1) } returns AppResult.Error("Falha ao repetir")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.repeatActivity(reading)

        assertEquals("Falha ao repetir", viewModel.state.value.actionErrorMessage)
        assertEquals(listOf(1), viewModel.listedIds())
        assertNull(viewModel.state.value.repeatingActivityId)
        coVerify(exactly = 1) { repository.getActivities(1) }
    }

    @Test
    fun `repeating id is set while the request is in flight and a second click is ignored`() {
        firstPage(reading)
        val pendingRepeat = CompletableDeferred<AppResult<DiaryEntryDto>>()
        coEvery { repository.repeatActivity(1) } coAnswers { pendingRepeat.await() }
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.repeatActivity(reading)
        viewModel.repeatActivity(reading)
        assertEquals(1, viewModel.state.value.repeatingActivityId)

        pendingRepeat.complete(AppResult.Success(running))
        assertNull(viewModel.state.value.repeatingActivityId)
        coVerify(exactly = 1) { repository.repeatActivity(1) }
    }

    @Test
    fun `requesting deletion opens the confirmation with the item`() {
        firstPage(reading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.requestDeletion(reading)

        assertEquals(reading, viewModel.state.value.activityPendingDeletion)
    }

    @Test
    fun `cancelling the deletion does not call the server and keeps the item`() {
        firstPage(reading)
        coEvery { repository.deleteActivity(1) } returns AppResult.Success(Unit)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.requestDeletion(reading)
        viewModel.cancelDeletion()

        assertNull(viewModel.state.value.activityPendingDeletion)
        assertEquals(listOf(1), viewModel.listedIds())
        coVerify(exactly = 0) { repository.deleteActivity(any()) }
    }

    @Test
    fun `confirming the deletion removes the item and deletes it on the server`() {
        val finishedMeeting = reading.copy(id = 3, name = "Reuniao")
        firstPage(reading, finishedMeeting)
        coEvery { repository.deleteActivity(1) } returns AppResult.Success(Unit)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.requestDeletion(reading)
        viewModel.confirmDeletion()

        assertNull(viewModel.state.value.activityPendingDeletion)
        assertEquals(listOf(3), viewModel.listedIds())
        coVerify(exactly = 1) { repository.deleteActivity(1) }
    }

    @Test
    fun `a failed deletion reinserts the item at the same index and exposes the server message`() {
        val finishedMeeting = reading.copy(id = 3, name = "Reuniao")
        firstPage(finishedMeeting, reading, running)
        coEvery { repository.deleteActivity(1) } returns AppResult.Error("Atividade nao encontrada")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.requestDeletion(reading)
        viewModel.confirmDeletion()

        assertEquals(listOf(3, 1, 2), viewModel.listedIds())
        assertEquals("Atividade nao encontrada", viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `deleting the running activity clears the running activity`() {
        val finishedReading = reading.copy(endedAt = "2026-12-01T10:30:00Z", duration = 1800)
        firstPage(finishedReading, running)
        coEvery { repository.deleteActivity(2) } returns AppResult.Success(Unit)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }
        assertEquals(running, viewModel.state.value.runningActivity)

        viewModel.requestDeletion(running)
        viewModel.confirmDeletion()

        assertNull(viewModel.state.value.runningActivity)
        assertEquals(listOf(1), viewModel.listedIds())
    }

    @Test
    fun `loads the summary of today with today's date`() {
        firstPage(reading)
        val today = LocalDate.now()
        coEvery { repository.getSummary(today.toString()) } returns AppResult.Success(DiarySummaryDto(date = today.toString(), totalActivities = 3))
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertEquals(today, viewModel.state.value.selectedDay)
        assertTrue(viewModel.state.value.isSelectedDayToday)
        assertEquals(3, viewModel.state.value.summary?.totalActivities)
        assertFalse(viewModel.state.value.isLoadingSummary)
    }

    @Test
    fun `previous day asks the summary of the day before`() {
        firstPage(reading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.selectPreviousDay()

        val yesterday = LocalDate.now().minusDays(1)
        assertEquals(yesterday, viewModel.state.value.selectedDay)
        assertFalse(viewModel.state.value.isSelectedDayToday)
        coVerify(exactly = 1) { repository.getSummary(yesterday.toString()) }
        coVerify(exactly = 1) { repository.getActivities(1) }
    }

    @Test
    fun `next day never goes past today`() {
        firstPage(reading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.selectNextDay()

        assertEquals(LocalDate.now(), viewModel.state.value.selectedDay)
        coVerify(exactly = 1) { repository.getSummary(any()) }
    }

    @Test
    fun `next day and today return from a past day`() {
        firstPage(reading)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }
        viewModel.selectPreviousDay()
        viewModel.selectPreviousDay()

        viewModel.selectNextDay()
        assertEquals(LocalDate.now().minusDays(1), viewModel.state.value.selectedDay)

        viewModel.selectToday()
        assertTrue(viewModel.state.value.isSelectedDayToday)
    }

    @Test
    fun `a summary failure exposes the server message without touching the list`() {
        firstPage(reading)
        coEvery { repository.getSummary(any()) } returns AppResult.Error("data inválida")
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        assertEquals("data inválida", viewModel.state.value.summaryError)
        assertNull(viewModel.state.value.error)
        assertEquals(listOf(1), viewModel.listedIds())
    }

    @Test
    fun `a successful mutation reloads the summary`() {
        firstPage(reading)
        coEvery { repository.createActivity("Nova", "texto") } returns AppResult.Success(running)
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.createEntry("Nova", "texto")

        coVerify(exactly = 2) { repository.getSummary(LocalDate.now().toString()) }
    }

    @Test
    fun `a late response of the old day does not overwrite the new day`() {
        firstPage(reading)
        val today = LocalDate.now()
        val pendingToday = CompletableDeferred<AppResult<DiarySummaryDto>>()
        coEvery { repository.getSummary(today.toString()) } coAnswers { pendingToday.await() }
        coEvery { repository.getSummary(today.minusDays(1).toString()) } returns AppResult.Success(DiarySummaryDto(totalActivities = 7))
        val viewModel = DiaryViewModel(repository).also { it.loadActivities() }

        viewModel.selectPreviousDay()
        pendingToday.complete(AppResult.Success(DiarySummaryDto(totalActivities = 1)))

        assertEquals(7, viewModel.state.value.summary?.totalActivities)
    }
}
