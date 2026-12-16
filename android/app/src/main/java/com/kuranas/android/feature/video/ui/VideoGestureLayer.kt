package com.kuranas.android.feature.video.ui

import androidx.compose.foundation.gestures.detectTapGestures
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.input.pointer.pointerInput

@Composable
fun VideoGestureLayer(
    onTap: () -> Unit,
    onSeekRequested: (deltaMs: Long) -> Unit,
    modifier: Modifier = Modifier,
) {
    Box(
        modifier = modifier.fillMaxSize().pointerInput(Unit) {
            detectTapGestures(
                onTap = { onTap() },
                onDoubleTap = { tapOffset -> onSeekRequested(doubleTapSeekDeltaMs(tapOffset.x, size.width.toFloat())) },
            )
        },
    )
}
