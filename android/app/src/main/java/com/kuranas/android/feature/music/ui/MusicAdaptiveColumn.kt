package com.kuranas.android.feature.music.ui

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import com.kuranas.android.core.ui.adaptiveContentWidth
import com.kuranas.android.core.ui.rememberAdaptiveLayoutMode

@Composable
fun MusicAdaptiveColumn(content: @Composable ColumnScope.() -> Unit) {
    val layoutMode = rememberAdaptiveLayoutMode()
    Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.TopCenter) {
        Column(
            modifier = Modifier.fillMaxHeight().adaptiveContentWidth(layoutMode).padding(horizontal = 16.dp),
            content = content,
        )
    }
}
