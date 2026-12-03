package com.kuranas.android.feature.jobs.ui

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Block
import androidx.compose.material.icons.filled.CheckCircle
import androidx.compose.material.icons.filled.Error
import androidx.compose.material.icons.filled.Pending
import androidx.compose.material.icons.filled.Schedule
import androidx.compose.material.icons.filled.Warning
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import com.kuranas.android.ui.theme.StatusAlert
import com.kuranas.android.ui.theme.StatusNegative
import com.kuranas.android.ui.theme.StatusPositive

@Composable
internal fun jobStatusText(status: String): String {
    val labelRes = jobStatusLabelRes(status) ?: return status
    return stringResource(labelRes)
}

internal fun jobStatusIcon(status: String): ImageVector = when (status) {
    JOB_STATUS_COMPLETED -> Icons.Default.CheckCircle
    JOB_STATUS_FAILED -> Icons.Default.Error
    JOB_STATUS_PARTIAL_FAIL -> Icons.Default.Warning
    JOB_STATUS_CANCELED, JOB_STATUS_SKIPPED -> Icons.Default.Block
    JOB_STATUS_QUEUED -> Icons.Default.Schedule
    else -> Icons.Default.Pending
}

@Composable
internal fun jobStatusColor(status: String): Color = when (status) {
    JOB_STATUS_COMPLETED -> StatusPositive
    JOB_STATUS_FAILED -> StatusNegative
    JOB_STATUS_CANCELED, JOB_STATUS_SKIPPED -> MaterialTheme.colorScheme.onSurfaceVariant
    else -> StatusAlert
}
