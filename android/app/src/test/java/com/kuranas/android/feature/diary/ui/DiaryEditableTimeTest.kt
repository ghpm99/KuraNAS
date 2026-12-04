package com.kuranas.android.feature.diary.ui

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.LocalDate
import java.time.LocalTime
import java.time.OffsetDateTime
import java.time.ZoneOffset

class DiaryEditableTimeTest {
    private val brazilOffset = ZoneOffset.ofHours(-3)
    private val serverIso = "2026-12-03T19:44:59.419117-03:00"
    private val now = OffsetDateTime.parse("2026-12-03T23:10:42.5Z")

    @Test
    fun `an unchanged time is sent exactly as the server delivered it`() {
        val time = diaryEditableTimeFrom(serverIso, now)

        assertEquals(serverIso, time.toRequestValue(brazilOffset))
    }

    @Test
    fun `a changed time keeps the item offset and zeroes the seconds`() {
        val time = diaryEditableTimeFrom(serverIso, now)
            .withDateAndTime(LocalDate.of(2026, 12, 4), LocalTime.of(8, 30))

        assertEquals("2026-12-04T08:30:00-03:00", time.toRequestValue(brazilOffset))
    }

    @Test
    fun `a time in another offset is converted to the item offset`() {
        val time = diaryEditableTimeStartingNow(now, ZoneOffset.UTC)

        assertEquals("2026-12-03T20:10:00-03:00", time.toRequestValue(brazilOffset))
    }

    @Test
    fun `a running activity sends no end`() {
        val endTime = diaryEditableTimeFrom(serverIso, now)

        assertNull(resolveEndedAtRequestValue(true, endTime, brazilOffset))
    }

    @Test
    fun `a stopped activity sends the end time`() {
        val endTime = diaryEditableTimeFrom(serverIso, now)

        assertEquals(serverIso, resolveEndedAtRequestValue(false, endTime, brazilOffset))
    }

    @Test
    fun `unticking running proposes now in the item offset`() {
        val proposed = diaryEditableTimeStartingNow(now, brazilOffset)

        assertTrue(proposed.isChanged)
        assertEquals(now.toInstant(), proposed.moment.toInstant())
        assertEquals(brazilOffset, proposed.moment.offset)
    }

    @Test
    fun `the item offset comes from the start time`() {
        assertEquals(brazilOffset, itemOffsetOf(serverIso))
    }

    @Test
    fun `an unparsable start falls back to utc and an unparsable time to now`() {
        assertEquals(ZoneOffset.UTC, itemOffsetOf("lixo"))
        assertEquals(now, diaryEditableTimeFrom("lixo", now).moment)
    }
}
