package com.kuranas.android.feature.video.data

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/** Espelha video.SubtitleDto de `GET /video/subtitles/:id`. */
@Serializable
data class VideoSubtitleDto(
    val id: Int = 0,
    val source: String = "",
    val key: String = "",
    @SerialName("stream_index") val streamIndex: Int? = null,
    val label: String = "",
    val language: String = "",
    val format: String = "",
    @SerialName("is_forced") val isForced: Boolean = false,
    @SerialName("unavailable_reason") val unavailableReason: String = "",
)
