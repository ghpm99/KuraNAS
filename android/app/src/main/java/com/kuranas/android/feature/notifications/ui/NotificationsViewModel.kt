package com.kuranas.android.feature.notifications.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.PagedListLoader
import com.kuranas.android.feature.notifications.data.NotificationDto
import com.kuranas.android.feature.notifications.data.NotificationFilter
import com.kuranas.android.feature.notifications.data.NotificationsApi
import com.kuranas.android.feature.notifications.data.NotificationsRepository
import com.kuranas.android.feature.notifications.data.UnreadCountChangeSignal
import dagger.Module
import dagger.Provides
import dagger.hilt.android.lifecycle.HiltViewModel
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

data class NotificationsUiState(
    val isLoading: Boolean = true,
    val notifications: List<NotificationDto> = emptyList(),
    val isLoadingMore: Boolean = false,
    val hasMore: Boolean = false,
    val loadMoreError: String? = null,
    val error: String? = null,
    val filter: NotificationFilter = NotificationFilter.ALL,
    val isMarkingAllAsRead: Boolean = false,
    val actionErrorMessage: String? = null,
)

@HiltViewModel
class NotificationsViewModel @Inject constructor(
    private val repository: NotificationsRepository,
    private val unreadCountChangeSignal: UnreadCountChangeSignal,
) : ViewModel() {

    private val notificationsLoader = PagedListLoader<NotificationDto>(viewModelScope) { it.id }
    private val interaction = MutableStateFlow(NotificationsInteraction())

    val state: StateFlow<NotificationsUiState> = combine(notificationsLoader.state, interaction) { loaded, current ->
        NotificationsUiState(
            isLoading = loaded.isLoading,
            notifications = loaded.items.map { if (current.isRead(it)) it.copy(isRead = true) else it },
            isLoadingMore = loaded.isLoadingMore,
            hasMore = loaded.hasMore,
            loadMoreError = loaded.loadMoreError,
            error = loaded.error,
            filter = current.filter,
            isMarkingAllAsRead = current.isMarkingAllAsRead,
            actionErrorMessage = current.actionErrorMessage,
        )
    }.stateIn(viewModelScope, SharingStarted.Eagerly, NotificationsUiState())

    init { selectFilter(NotificationFilter.ALL) }

    fun selectFilter(filter: NotificationFilter) {
        interaction.value = NotificationsInteraction(filter = filter)
        load()
    }

    fun load() {
        val filter = interaction.value.filter
        notificationsLoader.load { page -> repository.getNotifications(filter, page) }
    }

    fun refresh() = notificationsLoader.refresh()

    fun loadMore() = notificationsLoader.loadMore()

    fun retryLoadMore() = notificationsLoader.retryLoadMore()

    fun markAsRead(id: Int) {
        if (interaction.value.filter == NotificationFilter.UNREAD) {
            markAsReadRemovingFromList(id)
            return
        }
        markAsReadInPlace(id)
    }

    fun markAllAsRead() {
        if (interaction.value.isMarkingAllAsRead) return
        interaction.update { it.copy(isEverythingRead = true, isMarkingAllAsRead = true) }
        viewModelScope.launch {
            val serverAnswer = repository.markAllAsRead()
            if (serverAnswer is AppResult.Error) {
                interaction.update {
                    it.copy(isEverythingRead = false, isMarkingAllAsRead = false, actionErrorMessage = serverAnswer.message)
                }
                return@launch
            }
            interaction.update { it.copy(isMarkingAllAsRead = false) }
            unreadCountChangeSignal.notifyUnreadCountChanged()
            if (interaction.value.filter == NotificationFilter.UNREAD) load()
        }
    }

    fun dismissActionError() {
        interaction.update { it.copy(actionErrorMessage = null) }
    }

    private fun markAsReadRemovingFromList(id: Int) {
        val removedNotification = notificationsLoader.state.value.items.firstOrNull { it.id == id } ?: return
        val removedIndex = notificationsLoader.removeItem(id)
        viewModelScope.launch {
            val serverAnswer = repository.markAsRead(id)
            if (serverAnswer !is AppResult.Error) {
                unreadCountChangeSignal.notifyUnreadCountChanged()
                return@launch
            }
            notificationsLoader.reinsertItem(removedIndex, removedNotification)
            interaction.update { it.copy(actionErrorMessage = serverAnswer.message) }
        }
    }

    private fun markAsReadInPlace(id: Int) {
        if (id in interaction.value.readIds) return
        interaction.update { it.copy(readIds = it.readIds + id) }
        viewModelScope.launch {
            val serverAnswer = repository.markAsRead(id)
            if (serverAnswer !is AppResult.Error) {
                unreadCountChangeSignal.notifyUnreadCountChanged()
                return@launch
            }
            interaction.update { it.copy(readIds = it.readIds - id, actionErrorMessage = serverAnswer.message) }
        }
    }
}

private data class NotificationsInteraction(
    val filter: NotificationFilter = NotificationFilter.ALL,
    val readIds: Set<Int> = emptySet(),
    val isEverythingRead: Boolean = false,
    val isMarkingAllAsRead: Boolean = false,
    val actionErrorMessage: String? = null,
) {
    fun isRead(notification: NotificationDto) = isEverythingRead || notification.id in readIds
}

@Module
@dagger.hilt.InstallIn(SingletonComponent::class)
object NotificationsModule {
    @Provides
    @Singleton
    fun provideNotificationsApi(retrofit: Retrofit): NotificationsApi = retrofit.create(NotificationsApi::class.java)
}
