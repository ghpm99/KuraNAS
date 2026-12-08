package com.kuranas.android.feature.settings.ui

import com.kuranas.android.feature.settings.data.AboutDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.time.Instant
import java.time.ZoneOffset

class ServerUptimeTest {

    @Test
    fun `instante de inicio prefere startup_time valido`() {
        val about = AboutDto(startupTime = "2026-12-01T10:00:00-03:00", legacyStartupTime = "2020-01-01 00:00:00")

        assertEquals(Instant.parse("2026-12-01T13:00:00Z"), resolveStartupInstant(about, ZoneOffset.UTC))
    }

    @Test
    fun `instante de inicio cai no legado quando startup_time falta`() {
        val about = AboutDto(startupTime = "", legacyStartupTime = "2026-12-01 10:00:00")

        assertEquals(Instant.parse("2026-12-01T10:00:00Z"), resolveStartupInstant(about, ZoneOffset.UTC))
    }

    @Test
    fun `instante de inicio e nulo quando nenhum formato e valido`() {
        val about = AboutDto(startupTime = "ontem", legacyStartupTime = "")

        assertNull(resolveStartupInstant(about, ZoneOffset.UTC))
    }

    @Test
    fun `duracao separa dias horas e minutos`() {
        val startup = Instant.parse("2026-12-01T10:00:00Z")
        val now = startup.plusSeconds((3 * 86400 + 4 * 3600 + 12 * 60 + 30).toLong())

        assertEquals(ServerUptime(3, 4, 12), computeServerUptime(startup, now))
    }

    @Test
    fun `duracao menor que um minuto e identificada`() {
        val startup = Instant.parse("2026-12-01T10:00:00Z")

        assertTrue(computeServerUptime(startup, startup.plusSeconds(59)).isLessThanOneMinute)
    }
}
