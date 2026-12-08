package com.kuranas.android.ui.theme

import androidx.compose.ui.graphics.Color
import com.kuranas.android.feature.settings.data.AccentColor
import com.kuranas.android.feature.settings.data.AppearancePreferences
import com.kuranas.android.feature.settings.data.ThemeMode
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Test

class AppearanceColorSchemesTest {

    private fun appearanceOf(themeMode: ThemeMode, accentColor: AccentColor = AccentColor.Violet) =
        AppearancePreferences(themeMode, accentColor)

    @Test
    fun `dark mode ignores system setting`() {
        assertEquals(true, isDarkTheme(ThemeMode.Dark, isSystemDark = false))
        assertEquals(false, isDarkTheme(ThemeMode.Light, isSystemDark = true))
    }

    @Test
    fun `system mode follows the system`() {
        assertEquals(true, isDarkTheme(ThemeMode.System, isSystemDark = true))
        assertEquals(false, isDarkTheme(ThemeMode.System, isSystemDark = false))
    }

    @Test
    fun `violet dark keeps the existing palette`() {
        val scheme = colorSchemeFor(appearanceOf(ThemeMode.Dark), isSystemDark = false)

        assertEquals(Blue500, scheme.primary)
        assertEquals(Teal500, scheme.secondary)
        assertEquals(BgCanvas, scheme.background)
    }

    @Test
    fun `light mode uses a light background`() {
        val scheme = colorSchemeFor(appearanceOf(ThemeMode.Light), isSystemDark = true)

        assertEquals(Color(0xFFF5F7FB), scheme.background)
        assertNotEquals(BgCanvas, scheme.background)
    }

    @Test
    fun `each accent yields a distinct primary per brightness`() {
        for (themeMode in listOf(ThemeMode.Dark, ThemeMode.Light)) {
            val primaries = AccentColor.entries.map {
                colorSchemeFor(appearanceOf(themeMode, it), isSystemDark = false).primary
            }
            assertEquals(AccentColor.entries.size, primaries.toSet().size)
        }
    }

    @Test
    fun `cyan and rose match the web accents in light mode`() {
        assertEquals(Color(0xFF0891B2), colorSchemeFor(appearanceOf(ThemeMode.Light, AccentColor.Cyan), false).primary)
        assertEquals(Color(0xFFE11D48), colorSchemeFor(appearanceOf(ThemeMode.Light, AccentColor.Rose), false).primary)
    }

    @Test
    fun `system mode picks scheme from system brightness`() {
        val appearance = appearanceOf(ThemeMode.System, AccentColor.Rose)

        val darkScheme = colorSchemeFor(appearance, isSystemDark = true)
        val lightScheme = colorSchemeFor(appearance, isSystemDark = false)

        assertEquals(BgCanvas, darkScheme.background)
        assertEquals(Color(0xFFF5F7FB), lightScheme.background)
        assertEquals(Color(0xFFFB7185), darkScheme.primary)
        assertEquals(Color(0xFFE11D48), lightScheme.primary)
    }
}
