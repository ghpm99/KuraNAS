package com.kuranas.android.feature.notifications.data

import com.kuranas.android.core.network.PaginationDto
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.http.GET
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query

interface NotificationsApi {
    @GET("api/v1/notifications")
    suspend fun listNotifications(
        @Query("page") page: Int?,
        @Query("page_size") pageSize: Int,
        @Query("before_created_at") beforeCreatedAt: String?,
        @Query("before_id") beforeId: Int?,
        @Query("is_read") isRead: Boolean?,
        @Query("type") type: String?,
    ): NotificationsPageDto

    @GET("api/v1/notifications/unread-count")
    suspend fun getUnreadCount(): UnreadCountDto

    @PUT("api/v1/notifications/{id}/read")
    suspend fun markAsRead(@Path("id") id: Int)

    @PUT("api/v1/notifications/read-all")
    suspend fun markAllAsRead()
}

@Serializable
data class NotificationDto(
    val id: Int = 0,
    val title: String = "",
    val message: String = "",
    @SerialName("is_read") val isRead: Boolean = false,
    @SerialName("created_at") val createdAt: String = "",
    val type: String = "",
)

@Serializable
data class UnreadCountDto(@SerialName("unread_count") val count: Int = 0)

@Serializable
data class NotificationsPageDto(
    val items: List<NotificationDto> = emptyList(),
    val pagination: PaginationDto = PaginationDto(),
    @SerialName("next_cursor") val nextCursor: NotificationCursorDto? = null,
)

@Serializable
data class NotificationCursorDto(
    @SerialName("created_at") val createdAt: String = "",
    val id: Int = 0,
)
