package com.kuranas.android.feature.notifications.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.feature.notifications.data.NotificationsApi
import com.kuranas.android.feature.notifications.data.UnreadCountChangeSignal
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import javax.inject.Inject

const val UNREAD_COUNT_POLL_INTERVAL_MILLIS = 30_000L

@HiltViewModel
class NotificationsIndicatorViewModel @Inject constructor(
    private val api: NotificationsApi,
    unreadCountChangeSignal: UnreadCountChangeSignal,
) : ViewModel() {

    private val _unreadCount = MutableStateFlow(0)
    val unreadCount: StateFlow<Int> = _unreadCount.asStateFlow()

    init {
        refresh()
        viewModelScope.launch {
            unreadCountChangeSignal.unreadCountChanges.collect { refresh() }
        }
    }

    fun refresh() {
        viewModelScope.launch { fetchUnreadCount() }
    }

    /** Fetches the unread count now and every [UNREAD_COUNT_POLL_INTERVAL_MILLIS] until the caller's scope is cancelled. */
    suspend fun pollUnreadCount() {
        while (true) {
            fetchUnreadCount()
            delay(UNREAD_COUNT_POLL_INTERVAL_MILLIS)
        }
    }

    private suspend fun fetchUnreadCount() {
        val outcome = safeApiCall { api.getUnreadCount() }
        if (outcome is AppResult.Success) _unreadCount.value = outcome.data.count
    }
}
