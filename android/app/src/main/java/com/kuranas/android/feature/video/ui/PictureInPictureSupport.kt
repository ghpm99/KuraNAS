package com.kuranas.android.feature.video.ui

import android.app.PictureInPictureParams
import android.util.Rational
import androidx.activity.ComponentActivity
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.platform.LocalContext
import androidx.core.app.PictureInPictureModeChangedInfo
import androidx.core.util.Consumer

private const val PICTURE_IN_PICTURE_ASPECT_WIDTH = 16
private const val PICTURE_IN_PICTURE_ASPECT_HEIGHT = 9

@Composable
fun PictureInPictureAutoEnter(isPlaying: Boolean) {
    val activity = LocalContext.current.findActivity()
    DisposableEffect(isPlaying) {
        activity?.setPictureInPictureParams(pictureInPictureParams(isAutoEnterEnabled = isPlaying))
        onDispose { }
    }
    DisposableEffect(Unit) {
        onDispose { activity?.setPictureInPictureParams(pictureInPictureParams(isAutoEnterEnabled = false)) }
    }
}

@Composable
fun rememberIsInPictureInPictureMode(): Boolean {
    val activity = LocalContext.current.findActivity() as? ComponentActivity
    var isInPictureInPicture by remember { mutableStateOf(activity?.isInPictureInPictureMode == true) }
    DisposableEffect(activity) {
        val listener = Consumer<PictureInPictureModeChangedInfo> { info ->
            isInPictureInPicture = info.isInPictureInPictureMode
        }
        activity?.addOnPictureInPictureModeChangedListener(listener)
        onDispose { activity?.removeOnPictureInPictureModeChangedListener(listener) }
    }
    return isInPictureInPicture
}

private fun pictureInPictureParams(isAutoEnterEnabled: Boolean): PictureInPictureParams =
    PictureInPictureParams.Builder()
        .setAspectRatio(Rational(PICTURE_IN_PICTURE_ASPECT_WIDTH, PICTURE_IN_PICTURE_ASPECT_HEIGHT))
        .setAutoEnterEnabled(isAutoEnterEnabled)
        .build()
