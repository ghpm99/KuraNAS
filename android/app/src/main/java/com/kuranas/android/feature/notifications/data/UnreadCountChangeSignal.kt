package com.kuranas.android.feature.notifications.data

import kotlinx.coroutines.flow.MutableSharedFlow
import kotlinx.coroutines.flow.SharedFlow
import kotlinx.coroutines.flow.asSharedFlow
import javax.inject.Inject
import javax.inject.Singleton

/**
 * App-wide signal that this device changed the read state of notifications on the server,
 * so the unread badge can be fetched again right away instead of waiting for the next poll.
 */
@Singleton
class UnreadCountChangeSignal @Inject constructor() {

    private val changes = MutableSharedFlow<Unit>(extraBufferCapacity = 1)

    val unreadCountChanges: SharedFlow<Unit> = changes.asSharedFlow()

    fun notifyUnreadCountChanged() {
        changes.tryEmit(Unit)
    }
}
