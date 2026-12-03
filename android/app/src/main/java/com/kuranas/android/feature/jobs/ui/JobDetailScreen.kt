package com.kuranas.android.feature.jobs.ui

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
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Scaffold
import androidx.compose.material3.SnackbarHost
import androidx.compose.material3.SnackbarHostState
import androidx.compose.material3.Text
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
import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.components.ErrorView
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.jobs.data.JobDto
import com.kuranas.android.feature.jobs.data.JobStepDto
import com.kuranas.android.ui.theme.StatusNegative

private const val MIN_ATTEMPTS_TO_SHOW_COUNTER = 1

@Composable
fun JobDetailScreen(onNavigateBack: () -> Unit, viewModel: JobDetailViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    ReconnectionRefresh(viewModel::refresh)

    val lifecycleOwner = LocalLifecycleOwner.current
    LaunchedEffect(lifecycleOwner, viewModel) {
        lifecycleOwner.repeatOnLifecycle(Lifecycle.State.RESUMED) { viewModel.pollWhileInProgress() }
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
                title = stringResource(R.string.job_detail_title),
                leadingIcon = Icons.AutoMirrored.Filled.ArrowBack,
                onLeadingClick = onNavigateBack,
            )
            val loadedJob = state.job
            val errorMessage = state.error
            when {
                state.isLoading -> LoadingView()
                errorMessage != null -> ErrorView(message = errorMessage, onRetry = viewModel::load)
                loadedJob != null -> LazyColumn(
                    contentPadding = PaddingValues(bottom = 24.dp),
                    verticalArrangement = Arrangement.spacedBy(8.dp),
                ) {
                    item {
                        JobSummary(job = loadedJob, isCanceling = state.isCanceling, onCancel = viewModel::cancelJob)
                    }
                    if (state.steps.isEmpty()) {
                        item {
                            Text(
                                text = stringResource(R.string.job_detail_no_steps),
                                style = MaterialTheme.typography.bodyMedium,
                                modifier = Modifier.padding(vertical = 8.dp),
                            )
                        }
                    }
                    items(state.steps, key = { it.id }) { step -> JobStepCard(step) }
                }
            }
        }
    }
}

@Composable
private fun JobSummary(job: JobDto, isCanceling: Boolean, onCancel: () -> Unit) {
    val canCancel = isJobInProgress(job.status) && !job.cancelRequested
    Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Light, radius = 16.dp).padding(16.dp)) {
        Text(job.title, style = MaterialTheme.typography.titleMedium)
        if (job.targetLabel.isNotBlank()) {
            Text(job.targetLabel, style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(top = 2.dp))
        }
        Row(
            modifier = Modifier.padding(top = 4.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Icon(
                imageVector = jobStatusIcon(job.status),
                contentDescription = null,
                modifier = Modifier.size(18.dp),
                tint = jobStatusColor(job.status),
            )
            Text(jobStatusText(job.status), style = MaterialTheme.typography.bodySmall, color = jobStatusColor(job.status))
        }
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
        if (canCancel) {
            Button(
                onClick = onCancel,
                enabled = !isCanceling,
                colors = ButtonDefaults.buttonColors(containerColor = StatusNegative),
                modifier = Modifier.padding(top = 12.dp),
            ) {
                Text(stringResource(R.string.action_cancel))
            }
        }
    }
}

@Composable
private fun JobStepCard(step: JobStepDto) {
    Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Light, radius = 16.dp).padding(16.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(
                imageVector = jobStatusIcon(step.status),
                contentDescription = null,
                modifier = Modifier.size(18.dp),
                tint = jobStatusColor(step.status),
            )
            Text(step.title, style = MaterialTheme.typography.bodyMedium)
        }
        Text(
            text = jobStatusText(step.status),
            style = MaterialTheme.typography.bodySmall,
            color = jobStatusColor(step.status),
            modifier = Modifier.padding(top = 4.dp),
        )
        if (step.maxAttempts > MIN_ATTEMPTS_TO_SHOW_COUNTER) {
            Text(
                text = stringResource(R.string.job_step_attempts, step.attempts, step.maxAttempts),
                style = MaterialTheme.typography.bodySmall,
            )
        }
        step.startedAt?.let { startedAt ->
            Text(stringResource(R.string.job_step_started_at, formatJobDate(startedAt)), style = MaterialTheme.typography.bodySmall)
        }
        step.endedAt?.let { endedAt ->
            Text(stringResource(R.string.job_step_ended_at, formatJobDate(endedAt)), style = MaterialTheme.typography.bodySmall)
        }
        step.error?.let { serverErrorMessage ->
            Text(
                text = serverErrorMessage,
                style = MaterialTheme.typography.bodySmall,
                color = StatusNegative,
                modifier = Modifier.padding(top = 4.dp),
            )
        }
    }
}
