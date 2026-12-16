package com.kuranas.android.feature.video.ui

import org.junit.Assert.assertEquals
import org.junit.Test

class VideoSeekGesturesTest {
    @Test
    fun tapOnLeftHalfSeeksBack() {
        assertEquals(-10_000L, doubleTapSeekDeltaMs(tapX = 100f, viewWidth = 1000f))
    }

    @Test
    fun tapOnRightHalfSeeksForward() {
        assertEquals(10_000L, doubleTapSeekDeltaMs(tapX = 600f, viewWidth = 1000f))
    }

    @Test
    fun seekBackNeverGoesBelowZero() {
        assertEquals(0L, clampSeekPositionMs(currentMs = 4_000, deltaMs = -10_000, durationMs = 60_000))
    }

    @Test
    fun seekForwardNeverPassesDuration() {
        assertEquals(60_000L, clampSeekPositionMs(currentMs = 55_000, deltaMs = 10_000, durationMs = 60_000))
    }

    @Test
    fun unknownDurationLeavesUpperBoundOpen() {
        assertEquals(65_000L, clampSeekPositionMs(currentMs = 55_000, deltaMs = 10_000, durationMs = Long.MIN_VALUE + 1))
    }

    @Test
    fun regularSeekIsCurrentPlusDelta() {
        assertEquals(30_000L, clampSeekPositionMs(currentMs = 20_000, deltaMs = 10_000, durationMs = 60_000))
    }
}
