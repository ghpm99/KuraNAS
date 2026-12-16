package com.kuranas.android.feature.video.ui

import androidx.media3.common.PlaybackException
import com.kuranas.android.feature.video.data.VideoStreamKind
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class VideoStreamFallbackSequenceTest {
    private val decodingFailed = PlaybackException.ERROR_CODE_DECODING_FAILED
    private val badHttpStatus = PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS
    private val connectionFailed = PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED

    @Test
    fun startsOnDirectStream() {
        assertEquals(VideoStreamKind.Direct, VideoStreamFallbackSequence().currentKind)
    }

    @Test
    fun formatFailureGoesFromDirectToRemuxThenTranscodeThenStops() {
        val sequence = VideoStreamFallbackSequence()
        assertEquals(VideoStreamKind.Remux, sequence.advanceAfterFailure(decodingFailed))
        assertEquals(VideoStreamKind.Transcode, sequence.advanceAfterFailure(decodingFailed))
        assertNull(sequence.advanceAfterFailure(decodingFailed))
        assertEquals(VideoStreamKind.Transcode, sequence.currentKind)
    }

    @Test
    fun remuxRejectedByServerFallsBackToTranscode() {
        val sequence = VideoStreamFallbackSequence()
        sequence.advanceAfterFailure(decodingFailed)
        assertEquals(VideoStreamKind.Transcode, sequence.advanceAfterFailure(badHttpStatus))
    }

    @Test
    fun directStreamIgnoresNonFormatFailures() {
        val sequence = VideoStreamFallbackSequence()
        assertNull(sequence.advanceAfterFailure(connectionFailed))
        assertNull(sequence.advanceAfterFailure(badHttpStatus))
        assertEquals(VideoStreamKind.Direct, sequence.currentKind)
    }

    @Test
    fun connectionFailureOnRemuxDoesNotAdvance() {
        val sequence = VideoStreamFallbackSequence()
        sequence.advanceAfterFailure(decodingFailed)
        assertNull(sequence.advanceAfterFailure(connectionFailed))
        assertEquals(VideoStreamKind.Remux, sequence.currentKind)
    }

    @Test
    fun resetReturnsToDirect() {
        val sequence = VideoStreamFallbackSequence()
        sequence.advanceAfterFailure(decodingFailed)
        sequence.reset()
        assertEquals(VideoStreamKind.Direct, sequence.currentKind)
    }
}
