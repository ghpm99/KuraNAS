package com.kuranas.android.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.ui.graphics.Color
import com.kuranas.android.feature.settings.data.AppearancePreferences

data class SemanticColors(
    val positive: Color,
    val negative: Color,
    val alert: Color,
    val info: Color,
)

val LocalReduceMotion = staticCompositionLocalOf { false }

private val LocalSemanticColors = staticCompositionLocalOf {
    SemanticColors(
        positive = StatusPositive,
        negative = StatusNegative,
        alert = StatusAlert,
        info = StatusInfo,
    )
}

@Composable
fun KuranasTheme(
    appearance: AppearancePreferences = AppearancePreferences(),
    content: @Composable () -> Unit,
) {
    CompositionLocalProvider(
        LocalSemanticColors provides SemanticColors(
            positive = StatusPositive,
            negative = StatusNegative,
            alert = StatusAlert,
            info = StatusInfo,
        ),
        LocalReduceMotion provides appearance.shouldReduceMotion,
    ) {
        MaterialTheme(
            colorScheme = colorSchemeFor(appearance, isSystemInDarkTheme()),
            typography = Typography,
            content = content,
        )
    }
}

object KuranasTheme {
    val semantic: SemanticColors
        @Composable get() = LocalSemanticColors.current
}
