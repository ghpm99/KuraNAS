package com.kuranas.android.core.ui.components

import androidx.compose.runtime.Composable
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import com.kuranas.android.R
import java.time.Duration
import java.time.Instant
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle
import java.util.Locale

private const val MAX_RELATIVE_DAYS = 7L

sealed interface MomentLabel {
    data object Unknown : MomentLabel
    data object JustNow : MomentLabel
    data class MinutesAgo(val minutes: Int) : MomentLabel
    data class HoursAgo(val hours: Int) : MomentLabel
    data object Yesterday : MomentLabel
    data class DaysAgo(val days: Int) : MomentLabel
    data class Absolute(val date: String) : MomentLabel
}

fun momentLabelOf(rawTimestamp: String, now: Instant, locale: Locale, zone: ZoneId): MomentLabel {
    val moment = runCatching { OffsetDateTime.parse(rawTimestamp).toInstant() }.getOrNull() ?: return MomentLabel.Unknown
    val elapsed = Duration.between(moment, now).let { if (it.isNegative) Duration.ZERO else it }
    return when {
        elapsed.toMinutes() < 1 -> MomentLabel.JustNow
        elapsed.toHours() < 1 -> MomentLabel.MinutesAgo(elapsed.toMinutes().toInt())
        elapsed.toDays() < 1 -> MomentLabel.HoursAgo(elapsed.toHours().toInt())
        elapsed.toDays() == 1L -> MomentLabel.Yesterday
        elapsed <= Duration.ofDays(MAX_RELATIVE_DAYS) -> MomentLabel.DaysAgo(elapsed.toDays().toInt())
        else -> MomentLabel.Absolute(
            DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM).withLocale(locale).format(moment.atZone(zone)),
        )
    }
}

@Composable
fun relativeMomentText(rawTimestamp: String): String {
    val locale = LocalConfiguration.current.locales[0]
    return when (val label = momentLabelOf(rawTimestamp, Instant.now(), locale, ZoneId.systemDefault())) {
        MomentLabel.Unknown -> ""
        MomentLabel.JustNow -> stringResource(R.string.moment_just_now)
        is MomentLabel.MinutesAgo -> pluralStringResource(R.plurals.moment_minutes_ago, label.minutes, label.minutes)
        is MomentLabel.HoursAgo -> pluralStringResource(R.plurals.moment_hours_ago, label.hours, label.hours)
        MomentLabel.Yesterday -> stringResource(R.string.moment_yesterday)
        is MomentLabel.DaysAgo -> pluralStringResource(R.plurals.moment_days_ago, label.days, label.days)
        is MomentLabel.Absolute -> label.date
    }
}
