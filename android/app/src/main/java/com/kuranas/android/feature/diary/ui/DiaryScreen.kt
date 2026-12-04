package com.kuranas.android.feature.diary.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.Delete
import androidx.compose.material.icons.filled.Edit
import androidx.compose.material.icons.filled.Replay
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.Button
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.R
import com.kuranas.android.core.paging.LoadMoreOnNearEnd
import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.components.EmptyView
import com.kuranas.android.core.ui.components.ErrorView
import com.kuranas.android.core.ui.components.PagedListFooter
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.diary.data.DiaryEntryDto
import kotlinx.coroutines.delay
import java.time.Instant
import java.time.OffsetDateTime

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun DiaryScreen(onNavigateBack: () -> Unit, viewModel: DiaryViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val listState = rememberLazyListState()
    LoadMoreOnNearEnd(listState, state.entries.size, state.hasMore, viewModel::loadMore)

    LaunchedEffect(Unit) { viewModel.loadActivities() }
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
        floatingActionButton = {
            FloatingActionButton(
                onClick = { viewModel.toggleCreateDialog(true) },
                containerColor = MaterialTheme.colorScheme.primary,
            ) { Icon(Icons.Default.Add, contentDescription = stringResource(R.string.diary_new_activity)) }
        },
    ) { padding ->
        Column(modifier = Modifier.fillMaxSize().padding(padding).padding(horizontal = 16.dp)) {
            KNHeader(title = stringResource(R.string.nav_diary), leadingIcon = Icons.AutoMirrored.Filled.ArrowBack, onLeadingClick = onNavigateBack)
            state.runningActivity?.let { runningActivity ->
                RunningActivityCard(
                    activity = runningActivity,
                    isStopping = state.isStopping,
                    onStop = viewModel::stopRunningActivity,
                )
                Spacer(Modifier.height(8.dp))
            }
            PullToRefreshBox(
                isRefreshing = state.isRefreshing,
                onRefresh = viewModel::refresh,
                modifier = Modifier.fillMaxSize(),
            ) {
                val errorMessage = state.error
                when {
                    state.isLoading -> LoadingView()
                    errorMessage != null -> ErrorView(message = errorMessage, onRetry = viewModel::loadActivities)
                    state.entries.isEmpty() -> EmptyView(message = stringResource(R.string.diary_empty_state))
                    else -> LazyColumn(
                        state = listState,
                        contentPadding = PaddingValues(bottom = 80.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        item {
                            DiarySummaryCard(
                                selectedDay = state.selectedDay,
                                isSelectedDayToday = state.isSelectedDayToday,
                                summary = state.summary,
                                isLoading = state.isLoadingSummary,
                                errorMessage = state.summaryError,
                                onPreviousDay = viewModel::selectPreviousDay,
                                onNextDay = viewModel::selectNextDay,
                                onToday = viewModel::selectToday,
                                onRetry = viewModel::loadSummary,
                            )
                        }
                        items(state.entries, key = { it.id }) { entry ->
                            DiaryEntryCard(
                                entry = entry,
                                isRepeating = state.repeatingActivityId == entry.id,
                                onEdit = { viewModel.setEditingEntry(entry) },
                                onRepeat = { viewModel.repeatActivity(entry) },
                                onDelete = { viewModel.requestDeletion(entry) },
                            )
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
    }

    if (state.showCreateDialog) {
        var name by remember { mutableStateOf("") }
        var description by remember { mutableStateOf("") }
        AlertDialog(
            onDismissRequest = { viewModel.toggleCreateDialog(false) },
            title = { Text(stringResource(R.string.diary_new_activity)) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(value = name, onValueChange = { name = it }, label = { Text(stringResource(R.string.diary_name_label)) }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(value = description, onValueChange = { description = it }, label = { Text(stringResource(R.string.diary_description_label)) }, minLines = 4, modifier = Modifier.fillMaxWidth())
                    state.createError?.let { message ->
                        Text(message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { viewModel.createEntry(name, description) }, enabled = !state.isCreating) { Text(stringResource(R.string.action_create)) }
            },
            dismissButton = { TextButton(onClick = { viewModel.toggleCreateDialog(false) }) { Text(stringResource(R.string.action_cancel)) } },
        )
    }

    state.activityPendingDeletion?.let { entry ->
        DiaryDeletionDialog(entry = entry, onConfirm = viewModel::confirmDeletion, onDismiss = viewModel::cancelDeletion)
    }

    state.editingEntry?.let { entry ->
        var editedName by remember(entry.id) { mutableStateOf(entry.name) }
        var editedDescription by remember(entry.id) { mutableStateOf(entry.description) }
        val itemOffset = remember(entry.id) { itemOffsetOf(entry.startTime) }
        var editedStart by remember(entry.id) { mutableStateOf(diaryEditableTimeFrom(entry.startTime, OffsetDateTime.now(itemOffset))) }
        var editedEnd by remember(entry.id) {
            mutableStateOf(
                entry.endedAt?.let { diaryEditableTimeFrom(it, OffsetDateTime.now(itemOffset)) }
                    ?: diaryEditableTimeStartingNow(OffsetDateTime.now(itemOffset), itemOffset),
            )
        }
        var isRunning by remember(entry.id) { mutableStateOf(entry.endedAt == null) }
        AlertDialog(
            onDismissRequest = { viewModel.setEditingEntry(null) },
            title = { Text(stringResource(R.string.diary_edit_activity)) },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    OutlinedTextField(value = editedName, onValueChange = { editedName = it }, label = { Text(stringResource(R.string.diary_name_label)) }, singleLine = true, modifier = Modifier.fillMaxWidth())
                    OutlinedTextField(value = editedDescription, onValueChange = { editedDescription = it }, label = { Text(stringResource(R.string.diary_description_label)) }, minLines = 4, modifier = Modifier.fillMaxWidth())
                    DiaryTimePickerField(label = stringResource(R.string.diary_start_label), time = editedStart, onTimeChange = { editedStart = it })
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween, modifier = Modifier.fillMaxWidth()) {
                        Text(stringResource(R.string.diary_running_toggle))
                        Switch(
                            checked = isRunning,
                            onCheckedChange = { shouldRun ->
                                isRunning = shouldRun
                                if (!shouldRun && entry.endedAt == null) editedEnd = diaryEditableTimeStartingNow(OffsetDateTime.now(itemOffset), itemOffset)
                            },
                        )
                    }
                    if (!isRunning) {
                        DiaryTimePickerField(label = stringResource(R.string.diary_end_label), time = editedEnd, onTimeChange = { editedEnd = it })
                    }
                    state.editError?.let { message ->
                        Text(message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall)
                    }
                }
            },
            confirmButton = {
                TextButton(onClick = { viewModel.updateEntry(
                        entry,
                        editedName,
                        editedDescription,
                        editedStart.toRequestValue(itemOffset),
                        resolveEndedAtRequestValue(isRunning, editedEnd, itemOffset),
                    )
                }, enabled = !state.isSavingEdit) { Text(stringResource(R.string.action_save)) }
            },
            dismissButton = { TextButton(onClick = { viewModel.setEditingEntry(null) }) { Text(stringResource(R.string.action_cancel)) } },
        )
    }
}

@Composable
private fun DiaryDeletionDialog(entry: DiaryEntryDto, onConfirm: () -> Unit, onDismiss: () -> Unit) {
    AlertDialog(
        onDismissRequest = onDismiss,
        title = { Text(stringResource(R.string.diary_delete_confirm_title)) },
        text = { Text(stringResource(R.string.diary_delete_confirm_message, entry.name)) },
        confirmButton = {
            TextButton(onClick = onConfirm) {
                Text(stringResource(R.string.diary_delete_confirm_action), color = MaterialTheme.colorScheme.error)
            }
        },
        dismissButton = { TextButton(onClick = onDismiss) { Text(stringResource(R.string.action_cancel)) } },
    )
}

@Composable
private fun DiaryEntryCard(entry: DiaryEntryDto, isRepeating: Boolean, onEdit: () -> Unit, onRepeat: () -> Unit, onDelete: () -> Unit) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 16.dp)
            .clickable(onClick = onEdit)
            .padding(16.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Text(entry.name, style = MaterialTheme.typography.titleMedium, modifier = Modifier.weight(1f))
            IconButton(onClick = onRepeat, enabled = !isRepeating) {
                Icon(Icons.Filled.Replay, contentDescription = stringResource(R.string.diary_repeat_activity))
            }
            IconButton(onClick = onDelete) {
                Icon(Icons.Filled.Delete, contentDescription = stringResource(R.string.diary_delete_activity))
            }
        }
        Spacer(Modifier.height(4.dp))
        Text(entry.description, style = MaterialTheme.typography.bodyMedium, maxLines = 3)
        Spacer(Modifier.height(8.dp))
        Text(entry.startTime, style = MaterialTheme.typography.bodySmall)
    }
}

@Composable
private fun RunningActivityCard(activity: DiaryEntryDto, isStopping: Boolean, onStop: () -> Unit) {
    val currentInstant by produceState(Instant.now(), activity.id) {
        while (true) {
            value = Instant.now()
            delay(1000)
        }
    }
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 16.dp)
            .padding(16.dp),
    ) {
        Text(stringResource(R.string.diary_running_label), style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.primary)
        Spacer(Modifier.height(4.dp))
        Text(activity.name, style = MaterialTheme.typography.titleMedium)
        if (activity.description.isNotBlank()) {
            Text(activity.description, style = MaterialTheme.typography.bodyMedium, maxLines = 3)
        }
        Spacer(Modifier.height(8.dp))
        Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Text(formatElapsedSince(activity.startTime, currentInstant), style = MaterialTheme.typography.headlineSmall)
            Button(onClick = onStop, enabled = !isStopping) { Text(stringResource(R.string.diary_stop_activity)) }
        }
    }
}
