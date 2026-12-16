package com.kuranas.android.core.ui

import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp

enum class AdaptiveLayoutMode { Compact, Medium, Expanded }

const val MEDIUM_MIN_WIDTH_DP = 600
const val EXPANDED_MIN_WIDTH_DP = 840

private val MediumContentMaxWidth = 840.dp
private val ExpandedContentMaxWidth = 1200.dp

/** Maps a window width in dp to its layout mode: compact below 600, medium below 840, expanded from 840. */
fun adaptiveLayoutModeForWidth(widthDp: Int): AdaptiveLayoutMode = when {
    widthDp >= EXPANDED_MIN_WIDTH_DP -> AdaptiveLayoutMode.Expanded
    widthDp >= MEDIUM_MIN_WIDTH_DP -> AdaptiveLayoutMode.Medium
    else -> AdaptiveLayoutMode.Compact
}

/** Widest a screen's content may grow in the given mode; unbounded on compact. */
fun contentMaxWidthFor(mode: AdaptiveLayoutMode): Dp = when (mode) {
    AdaptiveLayoutMode.Compact -> Dp.Unspecified
    AdaptiveLayoutMode.Medium -> MediumContentMaxWidth
    AdaptiveLayoutMode.Expanded -> ExpandedContentMaxWidth
}

/** Current layout mode, derived from the configuration's screen width. */
@Composable
fun rememberAdaptiveLayoutMode(): AdaptiveLayoutMode =
    adaptiveLayoutModeForWidth(LocalConfiguration.current.screenWidthDp)

/** Fills the available width up to the mode's content max width. Wrap in a top-centered Box to center it. */
fun Modifier.adaptiveContentWidth(mode: AdaptiveLayoutMode): Modifier {
    val maxWidth = contentMaxWidthFor(mode)
    return if (maxWidth == Dp.Unspecified) fillMaxWidth() else widthIn(max = maxWidth).fillMaxWidth()
}

/** Grid columns that grow with the width: as many columns as fit [minColumnWidth]. */
fun adaptiveGridCells(minColumnWidth: Dp = 320.dp): GridCells = GridCells.Adaptive(minColumnWidth)
