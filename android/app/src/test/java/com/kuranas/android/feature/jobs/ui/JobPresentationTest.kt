package com.kuranas.android.feature.jobs.ui

import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.util.TimeZone

class JobPresentationTest {

    private val originalTimeZone = TimeZone.getDefault()

    @Before
    fun setUp() {
        TimeZone.setDefault(TimeZone.getTimeZone("America/Sao_Paulo"))
    }

    @After
    fun tearDown() {
        TimeZone.setDefault(originalTimeZone)
    }

    @Test
    fun `server timestamps are shown in the device time zone`() {
        assertEquals("01/06/2026 09:30", formatJobDate("2026-06-01T12:30:00Z"))
    }

    @Test
    fun `an unparseable timestamp is shown as received`() {
        assertEquals("ontem", formatJobDate("ontem"))
    }

    @Test
    fun `only queued and running jobs are in progress`() {
        assertTrue(isJobInProgress(JOB_STATUS_QUEUED))
        assertTrue(isJobInProgress(JOB_STATUS_RUNNING))
        assertFalse(isJobInProgress(JOB_STATUS_PARTIAL_FAIL))
        assertFalse(isJobInProgress(JOB_STATUS_COMPLETED))
    }
}
