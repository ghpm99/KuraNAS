package com.kuranas.android.feature.notifications.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.feature.notifications.data.NotificationDto
import com.kuranas.android.feature.notifications.data.NotificationFilter
import com.kuranas.android.feature.notifications.data.NotificationsRepository
import com.kuranas.android.feature.notifications.data.UnreadCountChangeSignal
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import io.mockk.verify
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class NotificationsViewModelTest {

    private val repository = mockk<NotificationsRepository>()
    private val unreadCountChangeSignal = mockk<UnreadCountChangeSignal>(relaxed = true)
    private val first = NotificationDto(id = 1, title = "a")
    private val second = NotificationDto(id = 2, title = "b")
    private val third = NotificationDto(id = 3, title = "c")

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        coEvery { repository.markAsRead(any()) } returns AppResult.Success(Unit)
        coEvery { repository.markAllAsRead() } returns AppResult.Success(Unit)
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun page(vararg notifications: NotificationDto, hasNext: Boolean = false) =
        AppResult.Success(ListPage(notifications.toList(), hasNext))

    private fun NotificationsViewModel.listedIds() = state.value.notifications.map { it.id }

    @Test
    fun `first page is requested for the all filter`() {
        coEvery { repository.getNotifications(NotificationFilter.ALL, 1) } returns page(first, second)

        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        assertFalse(viewModel.state.value.isLoading)
        assertEquals(listOf(1, 2), viewModel.listedIds())
    }

    @Test
    fun `loading more asks the next page and appends it`() {
        coEvery { repository.getNotifications(NotificationFilter.ALL, 1) } returns page(first, hasNext = true)
        coEvery { repository.getNotifications(NotificationFilter.ALL, 2) } returns page(second)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.loadMore()

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertFalse(viewModel.state.value.hasMore)
    }

    @Test
    fun `no further page is requested once has_next is false`() {
        coEvery { repository.getNotifications(NotificationFilter.ALL, 1) } returns page(first)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.loadMore()

        coVerify(exactly = 1) { repository.getNotifications(any(), any()) }
    }

    @Test
    fun `selecting unread restarts from the first page with that filter`() {
        coEvery { repository.getNotifications(NotificationFilter.ALL, 1) } returns page(first, hasNext = true)
        coEvery { repository.getNotifications(NotificationFilter.UNREAD, 1) } returns page(second)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.selectFilter(NotificationFilter.UNREAD)

        assertEquals(NotificationFilter.UNREAD, viewModel.state.value.filter)
        assertEquals(listOf(2), viewModel.listedIds())
    }

    @Test
    fun `selecting a type filter requests that type`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.selectFilter(NotificationFilter.ERROR)

        coVerify { repository.getNotifications(NotificationFilter.ERROR, 1) }
    }

    @Test
    fun `marking as read on the unread tab removes the item`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)
        viewModel.selectFilter(NotificationFilter.UNREAD)

        viewModel.markAsRead(1)

        assertEquals(listOf(2), viewModel.listedIds())
    }

    @Test
    fun `marking as read on another tab keeps the item flagged as read`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAsRead(1)

        assertEquals(listOf(1, 2), viewModel.listedIds())
        assertEquals(listOf(true, false), viewModel.state.value.notifications.map { it.isRead })
    }

    @Test
    fun `marking all as read on the unread tab reloads the list`() {
        coEvery { repository.getNotifications(NotificationFilter.ALL, 1) } returns page(first)
        coEvery { repository.getNotifications(NotificationFilter.UNREAD, 1) } returnsMany listOf(page(second, third), page())
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)
        viewModel.selectFilter(NotificationFilter.UNREAD)

        viewModel.markAllAsRead()

        assertTrue(viewModel.state.value.notifications.isEmpty())
    }

    @Test
    fun `a failed first page shows the server message`() {
        coEvery { repository.getNotifications(any(), 1) } returns AppResult.Error("indisponível")

        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        assertEquals("indisponível", viewModel.state.value.error)
    }

    @Test
    fun `a failed mark as read on the unread tab puts the item back and shows the server message`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second, third)
        coEvery { repository.markAsRead(2) } returns AppResult.Error("falhou ao marcar")
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)
        viewModel.selectFilter(NotificationFilter.UNREAD)

        viewModel.markAsRead(2)

        assertEquals(listOf(1, 2, 3), viewModel.listedIds())
        assertEquals("falhou ao marcar", viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `a failed mark as read on another tab reverts the read flag and shows the server message`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second)
        coEvery { repository.markAsRead(1) } returns AppResult.Error("falhou ao marcar")
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAsRead(1)

        assertEquals(listOf(false, false), viewModel.state.value.notifications.map { it.isRead })
        assertEquals("falhou ao marcar", viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `a failed mark all as read reverts every item and shows the server message`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second)
        coEvery { repository.markAllAsRead() } returns AppResult.Error("falhou ao marcar todas")
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAllAsRead()

        assertEquals(listOf(false, false), viewModel.state.value.notifications.map { it.isRead })
        assertFalse(viewModel.state.value.isMarkingAllAsRead)
        assertEquals("falhou ao marcar todas", viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `marking all as read flags every item while the request is accepted`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first, second)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAllAsRead()

        assertEquals(listOf(true, true), viewModel.state.value.notifications.map { it.isRead })
        coVerify(exactly = 1) { repository.markAllAsRead() }
    }

    @Test
    fun `dismissing the action error clears it`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first)
        coEvery { repository.markAsRead(1) } returns AppResult.Error("falhou ao marcar")
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)
        viewModel.markAsRead(1)

        viewModel.dismissActionError()

        assertEquals(null, viewModel.state.value.actionErrorMessage)
    }

    @Test
    fun `an accepted mark as read asks the unread badge to refresh`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAsRead(1)

        verify(exactly = 1) { unreadCountChangeSignal.notifyUnreadCountChanged() }
    }

    @Test
    fun `an accepted mark all as read asks the unread badge to refresh`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first)
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAllAsRead()

        verify(exactly = 1) { unreadCountChangeSignal.notifyUnreadCountChanged() }
    }

    @Test
    fun `a rejected mark as read leaves the unread badge alone`() {
        coEvery { repository.getNotifications(any(), 1) } returns page(first)
        coEvery { repository.markAsRead(1) } returns AppResult.Error("falhou ao marcar")
        val viewModel = NotificationsViewModel(repository, unreadCountChangeSignal)

        viewModel.markAsRead(1)

        verify(exactly = 0) { unreadCountChangeSignal.notifyUnreadCountChanged() }
    }
}
