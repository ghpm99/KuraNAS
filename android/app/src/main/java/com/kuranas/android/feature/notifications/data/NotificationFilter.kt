package com.kuranas.android.feature.notifications.data

enum class NotificationFilter(val isRead: Boolean?, val type: String?) {
    ALL(isRead = null, type = null),
    UNREAD(isRead = false, type = null),
    INFO(isRead = null, type = "info"),
    SUCCESS(isRead = null, type = "success"),
    WARNING(isRead = null, type = "warning"),
    ERROR(isRead = null, type = "error"),
}
