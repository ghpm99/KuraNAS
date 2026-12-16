package com.kuranas.android.core.ui

import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Test

class AdaptiveLayoutTest {

    @Test
    fun `widths below 600 are compact`() {
        assertEquals(AdaptiveLayoutMode.Compact, adaptiveLayoutModeForWidth(0))
        assertEquals(AdaptiveLayoutMode.Compact, adaptiveLayoutModeForWidth(360))
        assertEquals(AdaptiveLayoutMode.Compact, adaptiveLayoutModeForWidth(599))
    }

    @Test
    fun `widths from 600 up to 839 are medium`() {
        assertEquals(AdaptiveLayoutMode.Medium, adaptiveLayoutModeForWidth(600))
        assertEquals(AdaptiveLayoutMode.Medium, adaptiveLayoutModeForWidth(839))
    }

    @Test
    fun `widths from 840 are expanded`() {
        assertEquals(AdaptiveLayoutMode.Expanded, adaptiveLayoutModeForWidth(840))
        assertEquals(AdaptiveLayoutMode.Expanded, adaptiveLayoutModeForWidth(1280))
    }

    @Test
    fun `content max width is unbounded on compact and grows with the mode`() {
        assertEquals(Dp.Unspecified, contentMaxWidthFor(AdaptiveLayoutMode.Compact))
        assertEquals(840.dp, contentMaxWidthFor(AdaptiveLayoutMode.Medium))
        assertEquals(1200.dp, contentMaxWidthFor(AdaptiveLayoutMode.Expanded))
    }
}
