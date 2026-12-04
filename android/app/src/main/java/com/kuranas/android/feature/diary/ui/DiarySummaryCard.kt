package com.kuranas.android.feature.diary.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowLeft
import androidx.compose.material.icons.automirrored.filled.KeyboardArrowRight
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.kuranas.android.R
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.diary.data.ActivityTimeSpentDto
import com.kuranas.android.feature.diary.data.DiarySummaryDto
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

@Composable
fun DiarySummaryCard(
    selectedDay: LocalDate,
    isSelectedDayToday: Boolean,
    summary: DiarySummaryDto?,
    isLoading: Boolean,
    errorMessage: String?,
    onPreviousDay: () -> Unit,
    onNextDay: () -> Unit,
    onToday: () -> Unit,
    onRetry: () -> Unit,
) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 16.dp)
            .padding(16.dp),
    ) {
        Text(stringResource(R.string.diary_summary_title), style = MaterialTheme.typography.labelMedium, color = MaterialTheme.colorScheme.primary)
        DaySelector(selectedDay, isSelectedDayToday, onPreviousDay, onNextDay, onToday)
        Spacer(Modifier.height(8.dp))
        when {
            errorMessage != null -> SummaryError(errorMessage, onRetry)
            isLoading && summary == null -> CircularProgressIndicator(modifier = Modifier.size(24.dp), strokeWidth = 2.dp)
            summary != null -> SummaryContent(summary)
        }
    }
}

@Composable
private fun DaySelector(selectedDay: LocalDate, isSelectedDayToday: Boolean, onPreviousDay: () -> Unit, onNextDay: () -> Unit, onToday: () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
        IconButton(onClick = onPreviousDay) {
            Icon(Icons.AutoMirrored.Filled.KeyboardArrowLeft, contentDescription = stringResource(R.string.diary_previous_day))
        }
        Text(
            DateTimeFormatter.ofLocalizedDate(FormatStyle.MEDIUM).format(selectedDay),
            style = MaterialTheme.typography.titleMedium,
            modifier = Modifier.weight(1f),
        )
        IconButton(onClick = onNextDay, enabled = !isSelectedDayToday) {
            Icon(Icons.AutoMirrored.Filled.KeyboardArrowRight, contentDescription = stringResource(R.string.diary_next_day))
        }
        if (!isSelectedDayToday) {
            TextButton(onClick = onToday) { Text(stringResource(R.string.diary_today)) }
        }
    }
}

@Composable
private fun SummaryError(message: String, onRetry: () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
        Text(message, color = MaterialTheme.colorScheme.error, style = MaterialTheme.typography.bodySmall, modifier = Modifier.weight(1f))
        TextButton(onClick = onRetry) { Text(stringResource(R.string.action_retry)) }
    }
}

@Composable
private fun SummaryContent(summary: DiarySummaryDto) {
    if (summary.totalActivities == 0) {
        Text(stringResource(R.string.diary_summary_empty), style = MaterialTheme.typography.bodyMedium)
        return
    }
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        SummaryLine(stringResource(R.string.diary_summary_total_activities), summary.totalActivities.toString())
        SummaryLine(stringResource(R.string.diary_summary_total_time), formatDuration(summary.totalTimeSpentSeconds.toLong()))
        summary.longestActivity?.let { longest ->
            SummaryLine(
                stringResource(R.string.diary_summary_longest),
                stringResource(R.string.diary_summary_longest_value, longest.name, formatDuration(longest.durationSeconds.toLong())),
            )
        }
        Spacer(Modifier.height(4.dp))
        summary.activities.forEach { activity -> ActivityTimeRow(activity) }
    }
}

@Composable
private fun SummaryLine(label: String, value: String) {
    Row(modifier = Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween) {
        Text(label, style = MaterialTheme.typography.bodyMedium)
        Text(value, style = MaterialTheme.typography.bodyMedium, color = MaterialTheme.colorScheme.primary)
    }
}

@Composable
private fun ActivityTimeRow(activity: ActivityTimeSpentDto) {
    Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
        Text(activity.name, style = MaterialTheme.typography.bodySmall, modifier = Modifier.weight(1f))
        if (activity.occurrences > 1) {
            Text(stringResource(R.string.diary_summary_occurrences, activity.occurrences), style = MaterialTheme.typography.bodySmall)
            Spacer(Modifier.size(8.dp))
        }
        Text(formatDuration(activity.durationSeconds.toLong()), style = MaterialTheme.typography.bodySmall)
    }
}
