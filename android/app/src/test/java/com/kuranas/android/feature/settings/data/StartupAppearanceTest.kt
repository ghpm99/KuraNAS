package com.kuranas.android.feature.settings.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class StartupAppearanceTest {

    private val loadedAppearance = AppearancePreferences(ThemeMode.Light, AccentColor.Rose, true)

    @Test
    fun `holds the first frame while nothing loaded and no timeout`() {
        assertNull(resolveStartupAppearance(loadedAppearance = null, hasTimedOut = false))
    }

    @Test
    fun `falls back to defaults when timed out without a loaded value`() {
        assertEquals(AppearancePreferences(), resolveStartupAppearance(loadedAppearance = null, hasTimedOut = true))
    }

    @Test
    fun `uses the loaded appearance regardless of timeout`() {
        assertEquals(loadedAppearance, resolveStartupAppearance(loadedAppearance, hasTimedOut = false))
        assertEquals(loadedAppearance, resolveStartupAppearance(loadedAppearance, hasTimedOut = true))
    }
}
