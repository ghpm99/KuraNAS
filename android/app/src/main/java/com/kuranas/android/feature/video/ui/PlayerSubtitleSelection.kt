package com.kuranas.android.feature.video.ui

import android.net.Uri
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.MimeTypes
import androidx.media3.common.Player
import androidx.media3.common.TrackSelectionOverride
import com.kuranas.android.feature.video.data.VideoSubtitleTrack

fun buildVideoMediaItem(streamUrl: String, subtitleTracks: List<VideoSubtitleTrack>): MediaItem =
    MediaItem.Builder()
        .setUri(streamUrl)
        .setSubtitleConfigurations(subtitleTracks.filter { it.isPlayable }.map(::toSubtitleConfiguration))
        .build()

private fun toSubtitleConfiguration(track: VideoSubtitleTrack): MediaItem.SubtitleConfiguration =
    MediaItem.SubtitleConfiguration.Builder(Uri.parse(track.vttUrl))
        .setId(track.key)
        .setMimeType(MimeTypes.TEXT_VTT)
        .setLanguage(track.language.ifBlank { null })
        .setLabel(track.label.ifBlank { null })
        .setSelectionFlags(0)
        .build()

fun Player.selectSubtitle(subtitleKey: String?) {
    val parameters = trackSelectionParameters.buildUpon().clearOverridesOfType(C.TRACK_TYPE_TEXT)
    val selectedGroup = subtitleKey?.let { key ->
        currentTracks.groups.firstOrNull { group ->
            group.type == C.TRACK_TYPE_TEXT && group.length > 0 && group.getTrackFormat(0).id == key
        }
    }
    if (selectedGroup == null) {
        trackSelectionParameters = parameters.setTrackTypeDisabled(C.TRACK_TYPE_TEXT, true).build()
        return
    }
    trackSelectionParameters = parameters
        .setTrackTypeDisabled(C.TRACK_TYPE_TEXT, false)
        .addOverride(TrackSelectionOverride(selectedGroup.mediaTrackGroup, 0))
        .build()
}
