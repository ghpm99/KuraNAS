package com.kuranas.android.feature.video.ui

import androidx.media3.common.C
import androidx.media3.common.Player
import io.mockk.every
import io.mockk.mockk
import io.mockk.verify
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class AbsoluteTimePlayerTest {
    private val wrapped = mockk<Player>(relaxed = true) {
        every { currentPosition } returns 5_000L
        every { duration } returns 20_000L
        every { isCommandAvailable(any()) } returns false
        every { seekBackIncrement } returns 10_000L
        every { seekForwardIncrement } returns 10_000L
    }
    private val requestedSeeks = mutableListOf<Long>()
    private var timeline: ConvertedStreamTimeline? = null
    private val player = AbsoluteTimePlayer(wrapped, { timeline }, { requestedSeeks += it })

    @Test
    fun withoutConvertedStreamEverythingGoesToTheWrappedPlayer() {
        player.seekTo(7_000)

        verify { wrapped.seekTo(7_000) }
        assertEquals(5_000L, player.currentPosition)
        assertEquals(20_000L, player.duration)
        assertTrue(requestedSeeks.isEmpty())
    }

    @Test
    fun convertedStreamReportsAbsolutePositionAndFullDuration() {
        timeline = ConvertedStreamTimeline(offsetMs = 60_000, videoDurationMs = 100_000)

        assertEquals(65_000L, player.currentPosition)
        assertEquals(100_000L, player.duration)
        assertEquals(100_000L, player.contentDuration)
    }

    @Test
    fun convertedStreamWithUnknownDurationReportsUnset() {
        timeline = ConvertedStreamTimeline(offsetMs = 0, videoDurationMs = null)

        assertEquals(C.TIME_UNSET, player.duration)
    }

    @Test
    fun convertedStreamSeekIsRequestedAsClampedAbsoluteTargetInsteadOfSeekingThePlayer() {
        timeline = ConvertedStreamTimeline(offsetMs = 60_000, videoDurationMs = 100_000)

        player.seekTo(30_000)
        player.seekTo(0, 900_000)

        assertEquals(listOf(30_000L, 100_000L), requestedSeeks)
        verify(exactly = 0) { wrapped.seekTo(any<Long>()) }
    }

    @Test
    fun convertedStreamSeekBackAndForwardAreRelativeToTheAbsolutePosition() {
        timeline = ConvertedStreamTimeline(offsetMs = 60_000, videoDurationMs = 100_000)

        player.seekBack()
        player.seekForward()

        assertEquals(listOf(55_000L, 75_000L), requestedSeeks)
    }

    @Test
    fun convertedStreamAdvertisesSeekCommands() {
        timeline = ConvertedStreamTimeline(offsetMs = 0, videoDurationMs = 100_000)

        assertTrue(player.isCommandAvailable(Player.COMMAND_SEEK_IN_CURRENT_MEDIA_ITEM))
        assertTrue(player.isCurrentMediaItemSeekable)
    }
}
