package com.kuranas.android.feature.video.ui

/**
 * Relação entre a posição dentro de um stream convertido (remux ou transcode), que começa em
 * [offsetMs] do vídeo original, e a posição absoluta do vídeo. [videoDurationMs] é a duração do
 * vídeo original, ou null quando não é conhecida.
 */
data class ConvertedStreamTimeline(val offsetMs: Long, val videoDurationMs: Long?) {
    fun toAbsolutePositionMs(streamPositionMs: Long): Long =
        clampToVideo(offsetMs + streamPositionMs.coerceAtLeast(0L))

    fun clampToVideo(absolutePositionMs: Long): Long {
        val nonNegativeMs = absolutePositionMs.coerceAtLeast(0L)
        val durationMs = videoDurationMs ?: return nonNegativeMs
        return nonNegativeMs.coerceAtMost(durationMs)
    }
}
