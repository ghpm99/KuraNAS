package com.kuranas.android.feature.video.ui

const val DOUBLE_TAP_SEEK_MS = 10_000L

fun doubleTapSeekDeltaMs(tapX: Float, viewWidth: Float): Long =
    if (tapX < viewWidth / 2) -DOUBLE_TAP_SEEK_MS else DOUBLE_TAP_SEEK_MS

/**
 * Posição final de um salto relativo: nunca abaixo de zero e, quando a duração é conhecida
 * (positiva), nunca acima dela.
 */
fun clampSeekPositionMs(currentMs: Long, deltaMs: Long, durationMs: Long): Long {
    val targetMs = (currentMs + deltaMs).coerceAtLeast(0L)
    if (durationMs <= 0L) return targetMs
    return targetMs.coerceAtMost(durationMs)
}
