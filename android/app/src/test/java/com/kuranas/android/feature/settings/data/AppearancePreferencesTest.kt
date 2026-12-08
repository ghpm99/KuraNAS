package com.kuranas.android.feature.settings.data

import org.junit.Assert.assertEquals
import org.junit.Test

class AppearancePreferencesTest {

    @Test
    fun `maps every known value`() {
        val dto = AppearanceSettingsDto(accentColor = "rose", reduceMotion = true, themeMode = "system")

        assertEquals(
            AppearancePreferences(ThemeMode.System, AccentColor.Rose, shouldReduceMotion = true),
            dto.toAppearancePreferences(),
        )
    }

    @Test
    fun `maps light and cyan`() {
        val dto = AppearanceSettingsDto(accentColor = "cyan", themeMode = "light")

        assertEquals(AppearancePreferences(ThemeMode.Light, AccentColor.Cyan, false), dto.toAppearancePreferences())
    }

    @Test
    fun `unknown values fall back to server defaults`() {
        val dto = AppearanceSettingsDto(accentColor = "magenta", reduceMotion = false, themeMode = "sepia")

        assertEquals(AppearancePreferences(), dto.toAppearancePreferences())
    }

    @Test
    fun `missing appearance fields decode to defaults`() {
        val dto = kotlinx.serialization.json.Json { ignoreUnknownKeys = true }
            .decodeFromString<ServerSettingsDto>("""{"appearance":{}}""")

        assertEquals(AppearancePreferences(), dto.appearance.toAppearancePreferences())
    }

    @Test
    fun `missing appearance object decodes to defaults`() {
        val dto = kotlinx.serialization.json.Json { ignoreUnknownKeys = true }
            .decodeFromString<ServerSettingsDto>("{}")

        assertEquals(AppearancePreferences(), dto.appearance.toAppearancePreferences())
    }
}
