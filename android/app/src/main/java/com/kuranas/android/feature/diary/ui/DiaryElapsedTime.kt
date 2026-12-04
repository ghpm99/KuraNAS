package com.kuranas.android.feature.diary.ui

import java.time.Duration
import java.time.Instant
import java.time.OffsetDateTime
import java.time.format.DateTimeParseException

fun formatElapsedSince(startTime: String, now: Instant): String {
    val startedAt = try {
        OffsetDateTime.parse(startTime).toInstant()
    } catch (_: DateTimeParseException) {
        return formatDuration(0)
    }
    val elapsedSeconds = Duration.between(startedAt, now).seconds.coerceAtLeast(0)
    return formatDuration(elapsedSeconds)
}

fun formatDuration(totalSeconds: Long): String {
    val hours = totalSeconds / 3600
    val minutes = (totalSeconds % 3600) / 60
    val seconds = totalSeconds % 60
    if (hours == 0L) return "%d:%02d".format(minutes, seconds)
    return "%d:%02d:%02d".format(hours, minutes, seconds)
}
