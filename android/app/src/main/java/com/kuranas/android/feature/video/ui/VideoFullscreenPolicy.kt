package com.kuranas.android.feature.video.ui

fun isFullscreenActive(isLandscape: Boolean, hasExitedFullscreen: Boolean): Boolean =
    isLandscape && !hasExitedFullscreen
