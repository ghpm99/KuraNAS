package com.kuranas.android.feature.home.data

enum class HomeBackupState { DISABLED, NEVER_RAN, RUNNING, PROBLEM, UP_TO_DATE }

enum class IndexingStatus { OK, SCANNING, ERROR }

private val inFlightBackupStatuses = setOf("queued", "running")
private val failedBackupStatuses = setOf("failed", "partial_fail")

fun hasIndexingProblem(health: IndexingHealth): Boolean =
    health.status == "error" || health.errorsLast24h > 0

fun resolveIndexingStatus(health: IndexingHealth): IndexingStatus = when (health.status) {
    "scanning" -> IndexingStatus.SCANNING
    "error" -> IndexingStatus.ERROR
    else -> IndexingStatus.OK
}

fun resolveBackupState(backup: BackupSummary): HomeBackupState = when {
    !backup.isEnabled -> HomeBackupState.DISABLED
    backup.status in failedBackupStatuses || !backup.lastError.isNullOrEmpty() -> HomeBackupState.PROBLEM
    !backup.hasRun -> HomeBackupState.NEVER_RAN
    backup.status in inFlightBackupStatuses -> HomeBackupState.RUNNING
    else -> HomeBackupState.UP_TO_DATE
}
