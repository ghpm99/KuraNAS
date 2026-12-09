package com.kuranas.android.feature.home.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class HomeStatusRulesTest {

    private fun health(status: String = "ok", errorsLast24h: Long = 0) =
        IndexingHealth(status = status, indexedFiles = 10, errorsLast24h = errorsLast24h, lastScanAt = null)

    private fun backup(
        isEnabled: Boolean = true,
        hasRun: Boolean = true,
        status: String = "completed",
        lastError: String? = null,
    ) = BackupSummary(isEnabled = isEnabled, hasRun = hasRun, status = status, lastError = lastError, endedAt = null)

    @Test
    fun `indexing is a problem when status is error`() {
        assertTrue(hasIndexingProblem(health(status = "error")))
    }

    @Test
    fun `indexing is a problem when there were errors in the last 24h`() {
        assertTrue(hasIndexingProblem(health(errorsLast24h = 1)))
    }

    @Test
    fun `indexing is not a problem when ok or scanning without errors`() {
        assertFalse(hasIndexingProblem(health(status = "ok")))
        assertFalse(hasIndexingProblem(health(status = "scanning")))
    }

    @Test
    fun `indexing status maps known values and defaults to ok`() {
        assertEquals(IndexingStatus.SCANNING, resolveIndexingStatus(health(status = "scanning")))
        assertEquals(IndexingStatus.ERROR, resolveIndexingStatus(health(status = "error")))
        assertEquals(IndexingStatus.OK, resolveIndexingStatus(health(status = "ok")))
        assertEquals(IndexingStatus.OK, resolveIndexingStatus(health(status = "")))
    }

    @Test
    fun `disabled backup is neutral even with a previous failure`() {
        assertEquals(HomeBackupState.DISABLED, resolveBackupState(backup(isEnabled = false, status = "failed", lastError = "x")))
    }

    @Test
    fun `backup that never ran`() {
        assertEquals(HomeBackupState.NEVER_RAN, resolveBackupState(backup(hasRun = false, status = "")))
    }

    @Test
    fun `queued and running backups are running`() {
        assertEquals(HomeBackupState.RUNNING, resolveBackupState(backup(status = "queued")))
        assertEquals(HomeBackupState.RUNNING, resolveBackupState(backup(status = "running")))
    }

    @Test
    fun `failed and partial failed backups are a problem`() {
        assertEquals(HomeBackupState.PROBLEM, resolveBackupState(backup(status = "failed")))
        assertEquals(HomeBackupState.PROBLEM, resolveBackupState(backup(status = "partial_fail")))
    }

    @Test
    fun `backup with last error is a problem even when completed`() {
        assertEquals(HomeBackupState.PROBLEM, resolveBackupState(backup(status = "completed", lastError = "disk full")))
    }

    @Test
    fun `completed and canceled backups are up to date`() {
        assertEquals(HomeBackupState.UP_TO_DATE, resolveBackupState(backup(status = "completed")))
        assertEquals(HomeBackupState.UP_TO_DATE, resolveBackupState(backup(status = "canceled")))
    }

    @Test
    fun `empty last error is not a problem`() {
        assertEquals(HomeBackupState.UP_TO_DATE, resolveBackupState(backup(lastError = "")))
    }
}
