package com.kuranas.android.feature.jobs.ui

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.WindowInsets
import androidx.compose.foundation.layout.WindowInsetsSides
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.only
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBars
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.Cancel
import androidx.compose.material.icons.filled.Refresh
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import com.kuranas.android.R
import com.kuranas.android.core.paging.LoadMoreOnNearEnd
import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.components.EmptyView
import com.kuranas.android.core.ui.components.ErrorView
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.PagedListFooter
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.ui.theme.StatusNegative

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun JobsScreen(onNavigateBack: () -> Unit, onOpenJob: (Int) -> Unit, viewModel: JobsViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val listState = rememberLazyListState()
    LoadMoreOnNearEnd(listState, state.jobs.size, state.hasMore, viewModel::loadMore)
    ReconnectionRefresh(viewModel::refresh)

    val lifecycleOwner = LocalLifecycleOwner.current
    LaunchedEffect(lifecycleOwner, viewModel) {
        lifecycleOwner.repeatOnLifecycle(Lifecycle.State.RESUMED) { viewModel.pollInProgressJobs() }
    }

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
        Column(modifier = Modifier.fillMaxSize().padding(innerPadding).padding(horizontal = 16.dp)) {
            KNHeader(
                title = stringResource(R.string.jobs_title),
                leadingIcon = Icons.AutoMirrored.Filled.ArrowBack,
                onLeadingClick = onNavigateBack,
                trailingIcon = Icons.Default.Refresh,
                onTrailingClick = viewModel::refresh,
            )
            PullToRefreshBox(
                isRefreshing = state.isRefreshing,
                onRefresh = viewModel::refresh,
                modifier = Modifier.fillMaxSize(),
            ) {
                val errorMessage = state.error
                when {
                    state.isLoading -> LoadingView()
                    errorMessage != null -> ErrorView(message = errorMessage, onRetry = viewModel::load)
                    state.jobs.isEmpty() -> EmptyView(stringResource(R.string.jobs_empty))
                    else -> LazyColumn(
                        state = listState,
                        contentPadding = PaddingValues(bottom = 24.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        items(state.jobs, key = { it.id }) { job ->
                            JobCard(
                                job = job,
                                isCanceling = job.id in state.cancelingJobIds,
                                onCancel = { viewModel.cancelJob(job.id) },
                                onClick = { onOpenJob(job.id) },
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
}

@Composable
private fun JobCard(job: JobDto, isCanceling: Boolean, onCancel: () -> Unit, onClick: () -> Unit) {
    val canCancel = isJobInProgress(job.status) && !job.cancelRequested
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 16.dp)
            .clickable(onClick = onClick)
            .padding(16.dp),
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween,
        ) {
            Row(
                modifier = Modifier.weight(1f),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                Icon(
                    imageVector = jobStatusIcon(job.status),
                    contentDescription = null,
                    modifier = Modifier.size(18.dp),
                    tint = jobStatusColor(job.status),
                )
                Text(job.title, style = MaterialTheme.typography.bodyMedium)
            }
            if (canCancel) {
                IconButton(onClick = onCancel, enabled = !isCanceling, modifier = Modifier.size(32.dp)) {
                    Icon(
                        Icons.Default.Cancel,
                        contentDescription = stringResource(R.string.action_cancel),
                        modifier = Modifier.size(18.dp),
                        tint = StatusNegative,
                    )
                }
            }
        }
        if (job.targetLabel.isNotBlank()) {
            Text(job.targetLabel, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(top = 2.dp))
        }
        Text(
            text = jobStatusText(job.status),
            style = MaterialTheme.typography.bodySmall,
            color = jobStatusColor(job.status),
            modifier = Modifier.padding(top = 4.dp),
        )
        if (job.status == JOB_STATUS_RUNNING) {
            Spacer(Modifier.height(8.dp))
            LinearProgressIndicator(progress = { job.progress }, modifier = Modifier.fillMaxWidth())
            Text(stringResource(R.string.job_progress_percent, (job.progress * 100).toInt()), style = MaterialTheme.typography.bodySmall)
        }
        job.error?.let { serverErrorMessage ->
            Spacer(Modifier.height(4.dp))
            Text(serverErrorMessage, style = MaterialTheme.typography.bodySmall, color = StatusNegative)
        }
        Text(
            text = stringResource(R.string.job_created_at, formatJobDate(job.createdAt)),
            style = MaterialTheme.typography.bodySmall,
            modifier = Modifier.padding(top = 4.dp),
        )
        job.endedAt?.let { endedAt ->
            Text(stringResource(R.string.job_ended_at, formatJobDate(endedAt)), style = MaterialTheme.typography.bodySmall)
        }
    }
}
