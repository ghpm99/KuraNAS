package com.kuranas.android.feature.notifications.ui

import com.kuranas.android.feature.notifications.data.NotificationsApi
import com.kuranas.android.feature.notifications.data.UnreadCountChangeSignal
import com.kuranas.android.feature.notifications.data.UnreadCountDto
import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.launch
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Before
import org.junit.Test
import java.io.IOException

@OptIn(ExperimentalCoroutinesApi::class)
class NotificationsIndicatorViewModelTest {

    private val api = mockk<NotificationsApi>()
    private val unreadCountChangeSignal = UnreadCountChangeSignal()

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun createViewModel() = NotificationsIndicatorViewModel(api, unreadCountChangeSignal)

    private suspend fun NotificationsIndicatorViewModel.awaitUnreadCount(expected: Int) =
        unreadCount.first { it == expected }

    @Test
    fun `loads the unread count on start`() = runTest {
        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 5)

        assertEquals(5, createViewModel().awaitUnreadCount(5))
    }

    @Test
    fun `refresh picks up the new count`() = runTest {
        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 5)
        val viewModel = createViewModel()
        viewModel.awaitUnreadCount(5)

        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 2)
        viewModel.refresh()

        assertEquals(2, viewModel.awaitUnreadCount(2))
    }

    @Test
    fun `a failing request keeps the last count from the server`() = runTest {
        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 5)
        val viewModel = createViewModel()
        viewModel.awaitUnreadCount(5)
        val observedCounts = mutableListOf<Int>()
        backgroundScope.launch(UnconfinedTestDispatcher(testScheduler)) { viewModel.unreadCount.collect(observedCounts::add) }

        coEvery { api.getUnreadCount() } throws IOException("offline") andThen UnreadCountDto(count = 3)
        viewModel.refresh()
        viewModel.refresh()
        viewModel.awaitUnreadCount(3)

        assertFalse(0 in observedCounts)
    }

    @Test
    fun `a change made on this device refreshes the count right away`() = runTest {
        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 5)
        val viewModel = createViewModel()
        viewModel.awaitUnreadCount(5)

        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 4)
        unreadCountChangeSignal.notifyUnreadCountChanged()

        assertEquals(4, viewModel.awaitUnreadCount(4))
    }

    @Test
    fun `polling fetches the count again after the interval`() = runTest {
        coEvery { api.getUnreadCount() } returns UnreadCountDto(count = 5) andThen UnreadCountDto(count = 5) andThen UnreadCountDto(count = 7)
        val viewModel = createViewModel()
        viewModel.awaitUnreadCount(5)

        val pollingJob = backgroundScope.launch { viewModel.pollUnreadCount() }

        assertEquals(7, viewModel.awaitUnreadCount(7))
        pollingJob.cancel()
    }
}
