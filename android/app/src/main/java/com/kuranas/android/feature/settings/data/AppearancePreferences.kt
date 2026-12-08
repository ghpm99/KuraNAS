package com.kuranas.android.feature.settings.data

enum class ThemeMode(val wireValue: String) {
    Dark("dark"),
    Light("light"),
    System("system");

    companion object {
        fun fromWireValue(wireValue: String?): ThemeMode = entries.firstOrNull { it.wireValue == wireValue } ?: Dark
    }
}

enum class AccentColor(val wireValue: String) {
    Violet("violet"),
    Cyan("cyan"),
    Rose("rose");

    companion object {
        fun fromWireValue(wireValue: String?): AccentColor = entries.firstOrNull { it.wireValue == wireValue } ?: Violet
    }
}

data class AppearancePreferences(
    val themeMode: ThemeMode = ThemeMode.Dark,
    val accentColor: AccentColor = AccentColor.Violet,
    val shouldReduceMotion: Boolean = false,
)

fun AppearanceSettingsDto.toAppearancePreferences(): AppearancePreferences = AppearancePreferences(
    themeMode = ThemeMode.fromWireValue(themeMode),
    accentColor = AccentColor.fromWireValue(accentColor),
    shouldReduceMotion = reduceMotion,
)
