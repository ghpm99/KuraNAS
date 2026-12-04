package com.kuranas.android.feature.diary.ui

import java.time.LocalDate
import java.time.LocalTime
import java.time.OffsetDateTime
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeParseException
import java.time.format.FormatStyle
import java.time.temporal.ChronoUnit

data class DiaryEditableTime(
    val originalIso: String?,
    val moment: OffsetDateTime,
    val isChanged: Boolean,
)

fun diaryEditableTimeFrom(serverIso: String, fallbackNow: OffsetDateTime): DiaryEditableTime {
    val parsedMoment = try {
        OffsetDateTime.parse(serverIso)
    } catch (_: DateTimeParseException) {
        return DiaryEditableTime(originalIso = serverIso, moment = fallbackNow, isChanged = false)
    }
    return DiaryEditableTime(originalIso = serverIso, moment = parsedMoment, isChanged = false)
}

fun diaryEditableTimeStartingNow(now: OffsetDateTime, itemOffset: ZoneOffset): DiaryEditableTime =
    DiaryEditableTime(originalIso = null, moment = now.withOffsetSameInstant(itemOffset), isChanged = true)

fun DiaryEditableTime.withDateAndTime(date: LocalDate, time: LocalTime): DiaryEditableTime =
    copy(moment = OffsetDateTime.of(date, time, moment.offset), isChanged = true)

fun DiaryEditableTime.toRequestValue(itemOffset: ZoneOffset): String {
    if (!isChanged && originalIso != null) return originalIso
    return moment
        .withOffsetSameInstant(itemOffset)
        .truncatedTo(ChronoUnit.MINUTES)
        .format(DateTimeFormatter.ISO_OFFSET_DATE_TIME)
}

fun resolveEndedAtRequestValue(isRunning: Boolean, endTime: DiaryEditableTime, itemOffset: ZoneOffset): String? {
    if (isRunning) return null
    return endTime.toRequestValue(itemOffset)
}

fun itemOffsetOf(startTimeIso: String): ZoneOffset =
    try {
        OffsetDateTime.parse(startTimeIso).offset
    } catch (_: DateTimeParseException) {
        ZoneOffset.UTC
    }

fun formatDiaryMomentForDisplay(moment: OffsetDateTime): String =
    moment.format(DateTimeFormatter.ofLocalizedDateTime(FormatStyle.SHORT))
