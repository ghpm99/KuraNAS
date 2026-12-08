package com.kuranas.android.feature.settings.ui

import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import com.kuranas.android.R
import com.kuranas.android.feature.settings.data.AboutDto
import java.time.Duration
import java.time.Instant
import java.time.LocalDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException

data class ServerUptime(val days: Long, val hours: Long, val minutes: Long) {
    val isLessThanOneMinute: Boolean get() = days == 0L && hours == 0L && minutes == 0L
}

private val legacyStartupFormatter = DateTimeFormatter.ofPattern("yyyy-MM-dd HH:mm:ss")

fun resolveStartupInstant(about: AboutDto, legacyZone: ZoneId = ZoneId.systemDefault()): Instant? =
    parseIsoInstant(about.startupTime) ?: parseLegacyInstant(about.legacyStartupTime, legacyZone)

fun computeServerUptime(startup: Instant, now: Instant): ServerUptime {
    val elapsed = Duration.between(startup, now).coerceAtLeast(Duration.ZERO)
    return ServerUptime(
        days = elapsed.toDays(),
        hours = elapsed.toHoursPart().toLong(),
        minutes = elapsed.toMinutesPart().toLong(),
    )
}

fun resolveServerUptime(about: AboutDto, now: Instant = Instant.now()): ServerUptime? =
    resolveStartupInstant(about)?.let { startup -> computeServerUptime(startup, now) }

@Composable
fun formatUptime(uptime: ServerUptime): String {
    if (uptime.isLessThanOneMinute) return stringResource(R.string.settings_uptime_less_than_minute)
    val parts = buildList {
        if (uptime.days > 0) add(stringResource(R.string.settings_uptime_days, uptime.days))
        add(stringResource(R.string.settings_uptime_hours, uptime.hours))
        add(stringResource(R.string.settings_uptime_minutes, uptime.minutes))
    }
    return parts.joinToString(" ")
}

private fun parseIsoInstant(text: String): Instant? =
    try {
        Instant.from(DateTimeFormatter.ISO_OFFSET_DATE_TIME.parse(text))
    } catch (_: DateTimeParseException) {
        null
    }

private fun parseLegacyInstant(text: String, zone: ZoneId): Instant? =
    try {
        LocalDateTime.parse(text, legacyStartupFormatter).atZone(zone).toInstant()
    } catch (_: DateTimeParseException) {
        null
    }

private fun Duration.coerceAtLeast(minimum: Duration): Duration = if (this < minimum) minimum else this
