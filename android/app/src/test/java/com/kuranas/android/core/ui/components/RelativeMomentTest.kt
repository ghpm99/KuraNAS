package com.kuranas.android.core.ui.components

import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Instant
import java.time.ZoneId
import java.util.Locale

class RelativeMomentTest {

    private val now = Instant.parse("2026-12-15T12:00:00Z")
    private val saoPaulo = ZoneId.of("America/Sao_Paulo")
    private val brazil = Locale.forLanguageTag("pt-BR")

    private fun labelOf(rawTimestamp: String, locale: Locale = brazil) = momentLabelOf(rawTimestamp, now, locale, saoPaulo)

    @Test
    fun `under a minute, and a moment in the future, read as just now`() {
        assertEquals(MomentLabel.JustNow, labelOf("2026-12-15T11:59:30Z"))
        assertEquals(MomentLabel.JustNow, labelOf("2026-12-15T12:05:00Z"))
    }

    @Test
    fun `minutes and hours are counted down to the whole unit`() {
        assertEquals(MomentLabel.MinutesAgo(59), labelOf("2026-12-15T11:00:30Z"))
        assertEquals(MomentLabel.HoursAgo(2), labelOf("2026-12-15T09:30:00-00:00"))
        assertEquals(MomentLabel.HoursAgo(3), labelOf("2026-12-15T06:00:00-03:00"))
    }

    @Test
    fun `one day reads as yesterday and up to seven days as days ago`() {
        assertEquals(MomentLabel.Yesterday, labelOf("2026-12-14T10:00:00Z"))
        assertEquals(MomentLabel.DaysAgo(3), labelOf("2026-12-12T12:00:00Z"))
        assertEquals(MomentLabel.DaysAgo(7), labelOf("2026-12-08T12:00:00Z"))
    }

    @Test
    fun `after seven days the date is absolute in the device locale and zone`() {
        assertEquals(MomentLabel.Absolute("5 de mar. de 2024"), labelOf("2024-03-05T10:00:00Z"))
        assertEquals(MomentLabel.Absolute("Mar 5, 2024"), labelOf("2024-03-05T10:00:00Z", Locale.US))
        assertEquals(MomentLabel.Absolute("31 de dez. de 2023"), labelOf("2024-01-01T01:00:00Z"))
    }

    @Test
    fun `an empty or malformed timestamp is unknown`() {
        assertEquals(MomentLabel.Unknown, labelOf(""))
        assertEquals(MomentLabel.Unknown, labelOf("ontem"))
    }
}
