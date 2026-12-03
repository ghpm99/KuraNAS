package com.kuranas.android.feature.notifications.data

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.paging.FIRST_PAGE
import com.kuranas.android.core.paging.ListPage
import javax.inject.Inject

class NotificationsRepository @Inject constructor(private val api: NotificationsApi) {

    private var nextCursor: NotificationCursorDto? = null

    /**
     * Cursor-based page of notifications. [page] equal to [FIRST_PAGE] drops the stored cursor;
     * later pages continue from the cursor returned by the previous response, so items that
     * leave the list meanwhile are neither skipped nor repeated. Calls must be serialized.
     */
    suspend fun getNotifications(filter: NotificationFilter, page: Int): AppResult<ListPage<NotificationDto>> {
        if (page == FIRST_PAGE) nextCursor = null
        val cursor = nextCursor
        return safeApiCall {
            val response = api.listNotifications(
                page = if (cursor == null) FIRST_PAGE else null,
                pageSize = NOTIFICATIONS_PAGE_SIZE,
                beforeCreatedAt = cursor?.createdAt,
                beforeId = cursor?.id,
                isRead = filter.isRead,
                type = filter.type,
            )
            nextCursor = response.nextCursor
            ListPage(response.items, response.pagination.hasNext)
        }
    }

    suspend fun markAsRead(notificationId: Int): AppResult<Unit> = safeApiCall { api.markAsRead(notificationId) }

    suspend fun markAllAsRead(): AppResult<Unit> = safeApiCall { api.markAllAsRead() }

    private companion object {
        const val NOTIFICATIONS_PAGE_SIZE = 20
    }
}
