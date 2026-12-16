package com.kuranas.android.feature.video.ui

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class VideoFullscreenPolicyTest {
    @Test
    fun landscapeEntersFullscreen() {
        assertTrue(isFullscreenActive(isLandscape = true, hasExitedFullscreen = false))
    }

    @Test
    fun portraitIsNeverFullscreen() {
        assertFalse(isFullscreenActive(isLandscape = false, hasExitedFullscreen = false))
    }

    @Test
    fun exitingFullscreenKeepsItOffWhileStillLandscape() {
        assertFalse(isFullscreenActive(isLandscape = true, hasExitedFullscreen = true))
    }
}
