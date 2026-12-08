package com.kuranas.android.ui.theme

import androidx.compose.material3.ColorScheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.ui.graphics.Color
import com.kuranas.android.feature.settings.data.AccentColor
import com.kuranas.android.feature.settings.data.AppearancePreferences
import com.kuranas.android.feature.settings.data.ThemeMode

private data class AccentPalette(
    val primary: Color,
    val onPrimary: Color,
    val primaryContainer: Color,
    val onPrimaryContainer: Color,
    val secondary: Color,
    val onSecondary: Color,
    val secondaryContainer: Color,
    val onSecondaryContainer: Color,
)

private val VioletDark = AccentPalette(
    primary = Blue500,
    onPrimary = BgCanvas,
    primaryContainer = Blue700,
    onPrimaryContainer = Blue400,
    secondary = Teal500,
    onSecondary = BgCanvas,
    secondaryContainer = Navy900,
    onSecondaryContainer = Teal400,
)

private val VioletLight = AccentPalette(
    primary = Color(0xFF3F6FB5),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFD9E6FA),
    onPrimaryContainer = Color(0xFF1B3A66),
    secondary = Color(0xFF1F7A70),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFD3F1EC),
    onSecondaryContainer = Color(0xFF0F3F39),
)

private val CyanDark = AccentPalette(
    primary = Color(0xFF22D3EE),
    onPrimary = Color(0xFF04222A),
    primaryContainer = Color(0xFF0E7490),
    onPrimaryContainer = Color(0xFFCFF7FE),
    secondary = Color(0xFF67E8F9),
    onSecondary = Color(0xFF04222A),
    secondaryContainer = Navy900,
    onSecondaryContainer = Color(0xFFA5F3FC),
)

private val CyanLight = AccentPalette(
    primary = Color(0xFF0891B2),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFCFF7FE),
    onPrimaryContainer = Color(0xFF083B47),
    secondary = Color(0xFF0E7490),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFD6F3F9),
    onSecondaryContainer = Color(0xFF083B47),
)

private val RoseDark = AccentPalette(
    primary = Color(0xFFFB7185),
    onPrimary = Color(0xFF3B0614),
    primaryContainer = Color(0xFF9F1239),
    onPrimaryContainer = Color(0xFFFFE4E6),
    secondary = Color(0xFFFDA4AF),
    onSecondary = Color(0xFF3B0614),
    secondaryContainer = Navy900,
    onSecondaryContainer = Color(0xFFFECDD3),
)

private val RoseLight = AccentPalette(
    primary = Color(0xFFE11D48),
    onPrimary = Color(0xFFFFFFFF),
    primaryContainer = Color(0xFFFFE4E6),
    onPrimaryContainer = Color(0xFF4C0519),
    secondary = Color(0xFFBE123C),
    onSecondary = Color(0xFFFFFFFF),
    secondaryContainer = Color(0xFFFFE9EC),
    onSecondaryContainer = Color(0xFF4C0519),
)

private fun darkPaletteFor(accentColor: AccentColor): AccentPalette = when (accentColor) {
    AccentColor.Violet -> VioletDark
    AccentColor.Cyan -> CyanDark
    AccentColor.Rose -> RoseDark
}

private fun lightPaletteFor(accentColor: AccentColor): AccentPalette = when (accentColor) {
    AccentColor.Violet -> VioletLight
    AccentColor.Cyan -> CyanLight
    AccentColor.Rose -> RoseLight
}

fun isDarkTheme(themeMode: ThemeMode, isSystemDark: Boolean): Boolean = when (themeMode) {
    ThemeMode.Dark -> true
    ThemeMode.Light -> false
    ThemeMode.System -> isSystemDark
}

fun colorSchemeFor(appearance: AppearancePreferences, isSystemDark: Boolean): ColorScheme =
    if (isDarkTheme(appearance.themeMode, isSystemDark)) {
        darkScheme(darkPaletteFor(appearance.accentColor))
    } else {
        lightScheme(lightPaletteFor(appearance.accentColor))
    }

private fun darkScheme(palette: AccentPalette): ColorScheme = darkColorScheme(
    primary = palette.primary,
    onPrimary = palette.onPrimary,
    primaryContainer = palette.primaryContainer,
    onPrimaryContainer = palette.onPrimaryContainer,
    secondary = palette.secondary,
    onSecondary = palette.onSecondary,
    secondaryContainer = palette.secondaryContainer,
    onSecondaryContainer = palette.onSecondaryContainer,
    background = BgCanvas,
    onBackground = TextPrimary,
    surface = SurfaceElevated,
    onSurface = TextPrimary,
    surfaceVariant = SurfaceRaised,
    onSurfaceVariant = TextSecondary,
    outline = GlassStrongBorder,
    outlineVariant = DividerColor,
    error = StatusNegative,
    onError = TextPrimary,
    scrim = ScrimDeep,
)

private fun lightScheme(palette: AccentPalette): ColorScheme = lightColorScheme(
    primary = palette.primary,
    onPrimary = palette.onPrimary,
    primaryContainer = palette.primaryContainer,
    onPrimaryContainer = palette.onPrimaryContainer,
    secondary = palette.secondary,
    onSecondary = palette.onSecondary,
    secondaryContainer = palette.secondaryContainer,
    onSecondaryContainer = palette.onSecondaryContainer,
    background = Color(0xFFF5F7FB),
    onBackground = Color(0xFF0F172A),
    surface = Color(0xFFFFFFFF),
    onSurface = Color(0xFF0F172A),
    surfaceVariant = Color(0xFFEFF2F9),
    onSurfaceVariant = Color(0xFF475569),
    outline = Color(0xFFC3CCDE),
    outlineVariant = Color(0xFFDCE2EE),
    error = Color(0xFFDC2626),
    onError = Color(0xFFFFFFFF),
    scrim = ScrimDeep,
)
