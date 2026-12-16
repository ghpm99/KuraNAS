package com.kuranas.android.feature.video.ui

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Subtitles
import androidx.compose.foundation.layout.Column
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.res.stringResource
import com.kuranas.android.R
import com.kuranas.android.feature.video.data.VideoSubtitleTrack

@Composable
fun VideoSubtitleMenu(
    tracks: List<VideoSubtitleTrack>,
    selectedKey: String?,
    onSelect: (String?) -> Unit,
) {
    var isExpanded by remember { mutableStateOf(false) }
    IconButton(onClick = { isExpanded = true }) {
        Icon(Icons.Filled.Subtitles, contentDescription = stringResource(R.string.video_player_subtitles))
    }
    DropdownMenu(expanded = isExpanded, onDismissRequest = { isExpanded = false }) {
        SubtitleMenuItem(
            text = stringResource(R.string.video_player_subtitles_off),
            isSelected = selectedKey == null,
            onClick = {
                isExpanded = false
                onSelect(null)
            },
        )
        val untitledLabel = stringResource(R.string.video_player_subtitle_untitled)
        tracks.forEach { track ->
            SubtitleMenuItem(
                text = track.label.ifBlank { track.language.ifBlank { untitledLabel } },
                supportingText = track.unavailableReason,
                isSelected = track.key == selectedKey,
                isEnabled = track.isPlayable,
                onClick = {
                    isExpanded = false
                    onSelect(track.key)
                },
            )
        }
    }
}

@Composable
private fun SubtitleMenuItem(
    text: String,
    isSelected: Boolean,
    onClick: () -> Unit,
    supportingText: String? = null,
    isEnabled: Boolean = true,
) {
    DropdownMenuItem(
        text = {
            Column {
                Text(text)
                supportingText?.let { Text(it, style = MaterialTheme.typography.bodySmall) }
            }
        },
        enabled = isEnabled,
        leadingIcon = { RadioButton(selected = isSelected, onClick = null) },
        onClick = onClick,
    )
}
