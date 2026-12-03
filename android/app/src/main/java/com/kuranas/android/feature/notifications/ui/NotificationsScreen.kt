package com.kuranas.android.feature.notifications.ui

import com.kuranas.android.core.ui.ReconnectionRefresh
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.graphics.Color
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.DoneAll
import androidx.compose.material.icons.filled.Notifications
import androidx.compose.material.icons.filled.NotificationsNone
import androidx.compose.material3.FilterChip
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.R
import com.kuranas.android.core.paging.LoadMoreOnNearEnd
import com.kuranas.android.core.ui.components.EmptyView
import com.kuranas.android.core.ui.components.ErrorView
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.PagedListFooter
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.notifications.data.NotificationDto
import com.kuranas.android.feature.notifications.data.NotificationFilter

@Composable
fun NotificationsScreen(onNavigateBack: () -> Unit, viewModel: NotificationsViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val listState = rememberLazyListState()
    LoadMoreOnNearEnd(listState, state.notifications.size, state.hasMore, viewModel::loadMore)
    ReconnectionRefresh(viewModel::refresh)

    val snackbarHostState = remember { SnackbarHostState() }
    LaunchedEffect(state.actionErrorMessage) {
        val message = state.actionErrorMessage ?: return@LaunchedEffect
        snackbarHostState.showSnackbar(message)
        viewModel.dismissActionError()
    }

    Scaffold(
        snackbarHost = { SnackbarHost(snackbarHostState) },
        containerColor = Color.Transparent,
        contentWindowInsets = WindowInsets.systemBars.only(WindowInsetsSides.Horizontal + WindowInsetsSides.Bottom),
    ) { innerPadding ->
        NotificationsContent(state = state, listState = listState, viewModel = viewModel, onNavigateBack = onNavigateBack, modifier = Modifier.padding(innerPadding))
    }
}

@Composable
private fun NotificationsContent(
    state: NotificationsUiState,
    listState: LazyListState,
    viewModel: NotificationsViewModel,
    onNavigateBack: () -> Unit,
    modifier: Modifier = Modifier,
) {
    Column(modifier = modifier.fillMaxSize().padding(horizontal = 16.dp)) {
        KNHeader(
            title = stringResource(R.string.nav_notifications),
            leadingIcon = Icons.AutoMirrored.Filled.ArrowBack, onLeadingClick = onNavigateBack,
            trailingIcon = if (state.isMarkingAllAsRead) null else Icons.Default.DoneAll,
            onTrailingClick = viewModel::markAllAsRead,
        )
        FilterChips(selected = state.filter, onSelect = viewModel::selectFilter)
        when {
            state.isLoading -> LoadingView()
            state.error != null -> ErrorView(state.error!!, onRetry = viewModel::load)
            state.notifications.isEmpty() -> EmptyView(stringResource(R.string.notifications_empty), icon = Icons.Default.NotificationsNone)
            else -> LazyColumn(state = listState, contentPadding = PaddingValues(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                items(state.notifications, key = { it.id }) { notification ->
                    NotificationItem(notification = notification, onRead = { viewModel.markAsRead(notification.id) })
                }
                item {
                    PagedListFooter(
                        isLoadingMore = state.isLoadingMore,
                        loadMoreError = state.loadMoreError,
                        onRetry = viewModel::retryLoadMore,
                    )
                }
            }
        }
    }
}

@Composable
private fun FilterChips(selected: NotificationFilter, onSelect: (NotificationFilter) -> Unit) {
    LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.padding(bottom = 8.dp)) {
        items(NotificationFilter.entries) { filter ->
            FilterChip(
                selected = filter == selected,
                onClick = { onSelect(filter) },
                label = { Text(stringResource(filter.labelRes())) },
            )
        }
    }
}

private fun NotificationFilter.labelRes() = when (this) {
    NotificationFilter.ALL -> R.string.notifications_filter_all
    NotificationFilter.UNREAD -> R.string.notifications_filter_unread
    NotificationFilter.INFO -> R.string.notifications_filter_info
    NotificationFilter.SUCCESS -> R.string.notifications_filter_success
    NotificationFilter.WARNING -> R.string.notifications_filter_warning
    NotificationFilter.ERROR -> R.string.notifications_filter_error
}

@Composable
private fun NotificationItem(notification: NotificationDto, onRead: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .glass(if (notification.isRead) GlassLevel.Flat else GlassLevel.Light, radius = 12.dp)
            .clickable(onClick = onRead)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(
            imageVector = if (notification.isRead) Icons.Default.NotificationsNone else Icons.Default.Notifications,
            contentDescription = null,
            modifier = Modifier.size(20.dp),
            tint = if (notification.isRead) MaterialTheme.colorScheme.onSurfaceVariant else MaterialTheme.colorScheme.primary,
        )
        Column(modifier = Modifier.weight(1f)) {
            Text(notification.title, style = MaterialTheme.typography.bodyMedium)
            Text(notification.message, style = MaterialTheme.typography.bodySmall, maxLines = 2)
            Text(notification.createdAt, style = MaterialTheme.typography.bodySmall)
        }
    }
}
