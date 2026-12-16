package com.kuranas.android.feature.video.ui

import org.junit.Assert.assertEquals
import org.junit.Test

class ConvertedStreamTimelineTest {
    private val timeline = ConvertedStreamTimeline(offsetMs = 60_000, videoDurationMs = 100_000)

    @Test
    fun absolutePositionAddsTheStreamOffset() {
        assertEquals(75_000L, timeline.toAbsolutePositionMs(15_000))
    }

    @Test
    fun absolutePositionNeverPassesTheVideoDuration() {
        assertEquals(100_000L, timeline.toAbsolutePositionMs(90_000))
    }

    @Test
    fun negativeStreamPositionCountsAsZero() {
        assertEquals(60_000L, timeline.toAbsolutePositionMs(-5_000))
    }

    @Test
    fun targetsAreClampedBetweenZeroAndDuration() {
        assertEquals(0L, timeline.clampToVideo(-1))
        assertEquals(100_000L, timeline.clampToVideo(500_000))
        assertEquals(42_000L, timeline.clampToVideo(42_000))
    }

    @Test
    fun unknownDurationOnlyClampsAtZero() {
        val unbounded = ConvertedStreamTimeline(offsetMs = 10_000, videoDurationMs = null)
        assertEquals(510_000L, unbounded.toAbsolutePositionMs(500_000))
        assertEquals(0L, unbounded.clampToVideo(-9))
    }
}
