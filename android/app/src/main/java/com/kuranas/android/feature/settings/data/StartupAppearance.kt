package com.kuranas.android.feature.settings.data

const val STARTUP_APPEARANCE_TIMEOUT_MILLIS = 1_000L

fun resolveStartupAppearance(
    loadedAppearance: AppearancePreferences?,
    hasTimedOut: Boolean,
): AppearancePreferences? = loadedAppearance ?: AppearancePreferences().takeIf { hasTimedOut }
