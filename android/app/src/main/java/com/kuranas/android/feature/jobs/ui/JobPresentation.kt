package com.kuranas.android.feature.jobs.ui

import androidx.annotation.StringRes
import com.kuranas.android.R
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter

private val JOB_DATE_FORMATTER = DateTimeFormatter.ofPattern("dd/MM/yyyy HH:mm")

internal const val JOB_STATUS_QUEUED = "queued"
internal const val JOB_STATUS_RUNNING = "running"
internal const val JOB_STATUS_COMPLETED = "completed"
internal const val JOB_STATUS_PARTIAL_FAIL = "partial_fail"
internal const val JOB_STATUS_FAILED = "failed"
internal const val JOB_STATUS_CANCELED = "canceled"
internal const val JOB_STATUS_SKIPPED = "skipped"

internal fun formatJobDate(rawTimestamp: String): String =
    runCatching { OffsetDateTime.parse(rawTimestamp).atZoneSameInstant(ZoneId.systemDefault()).format(JOB_DATE_FORMATTER) }.getOrDefault(rawTimestamp)

internal fun isJobInProgress(status: String): Boolean = status == JOB_STATUS_QUEUED || status == JOB_STATUS_RUNNING

@StringRes
internal fun jobStatusLabelRes(status: String): Int? = when (status) {
    JOB_STATUS_QUEUED -> R.string.job_status_queued
    JOB_STATUS_RUNNING -> R.string.job_status_running
    JOB_STATUS_COMPLETED -> R.string.job_status_completed
    JOB_STATUS_PARTIAL_FAIL -> R.string.job_status_partial_fail
    JOB_STATUS_FAILED -> R.string.job_status_failed
    JOB_STATUS_CANCELED -> R.string.job_status_canceled
    JOB_STATUS_SKIPPED -> R.string.job_status_skipped
    else -> null
}
