package com.kuranas.android.feature.music.playback

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class StreamFallbackPolicyTest {

    private val policy = StreamFallbackPolicy()

    @Test
    fun `first failure retries on the converted stream`() {
        assertEquals(FallbackDecision.RETRY_CONVERTED, policy.onPlaybackError(7))
        assertTrue(policy.isConvertedAttempt(7))
    }

    @Test
    fun `failure on the converted stream shows the error`() {
        policy.onPlaybackError(7)
        assertEquals(FallbackDecision.SHOW_ERROR, policy.onPlaybackError(7))
    }

    @Test
    fun `converted stream is never retried twice for the same track`() {
        policy.onPlaybackError(7)
        policy.onPlaybackError(7)
        assertEquals(FallbackDecision.SHOW_ERROR, policy.onPlaybackError(7))
    }

    @Test
    fun `success stops the fallback and resets the track`() {
        policy.onPlaybackError(7)
        policy.onPlaybackSucceeded(7)
        assertFalse(policy.isConvertedAttempt(7))
        assertEquals(FallbackDecision.RETRY_CONVERTED, policy.onPlaybackError(7))
    }

    @Test
    fun `tracks are independent`() {
        policy.onPlaybackError(7)
        assertEquals(FallbackDecision.RETRY_CONVERTED, policy.onPlaybackError(8))
        assertFalse(policy.isConvertedAttempt(9))
    }
}
