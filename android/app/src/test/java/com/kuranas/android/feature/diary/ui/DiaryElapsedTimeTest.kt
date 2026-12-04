package com.kuranas.android.feature.diary.ui

import java.time.Instant
import org.junit.Assert.assertEquals
import org.junit.Test

class DiaryElapsedTimeTest {

    private val startTime = "2026-12-03T19:44:59.419117-03:00"
    private val startInstant = Instant.parse("2026-12-03T22:44:59.419117Z")

    @Test
    fun `under one hour shows minutes and seconds`() {
        assertEquals("1:05", formatElapsedSince(startTime, startInstant.plusSeconds(65)))
    }

    @Test
    fun `one hour or more shows hours`() {
        assertEquals("1:01:01", formatElapsedSince(startTime, startInstant.plusSeconds(3661)))
    }

    @Test
    fun `start in the future clamps to zero`() {
        assertEquals("0:00", formatElapsedSince(startTime, startInstant.minusSeconds(30)))
    }

    @Test
    fun `unparseable start shows zero`() {
        assertEquals("0:00", formatElapsedSince("garbage", startInstant))
    }

    @Test
    fun `duration formatter shows minutes and seconds under one hour`() {
        assertEquals("2:05", formatDuration(125))
    }

    @Test
    fun `duration formatter shows hours from one hour on`() {
        assertEquals("1:01:01", formatDuration(3661))
    }
}
