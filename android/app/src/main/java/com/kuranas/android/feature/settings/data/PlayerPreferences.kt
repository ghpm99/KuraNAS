package com.kuranas.android.feature.settings.data

val SUPPORTED_SLIDESHOW_SECONDS = listOf(4, 8, 12, 20)
const val DEFAULT_SLIDESHOW_SECONDS = 4

data class PlayerPreferences(
    val shouldRememberMusicQueue: Boolean = true,
    val shouldRememberVideoProgress: Boolean = true,
    val shouldAutoplayNextVideo: Boolean = true,
    val imageSlideshowSeconds: Int = DEFAULT_SLIDESHOW_SECONDS,
)

fun PlayerSettingsDto.toPlayerPreferences(): PlayerPreferences = PlayerPreferences(
    shouldRememberMusicQueue = rememberMusicQueue,
    shouldRememberVideoProgress = rememberVideoProgress,
    shouldAutoplayNextVideo = autoplayNextVideo,
    imageSlideshowSeconds = imageSlideshowSeconds.takeIf { it in SUPPORTED_SLIDESHOW_SECONDS } ?: DEFAULT_SLIDESHOW_SECONDS,
)
