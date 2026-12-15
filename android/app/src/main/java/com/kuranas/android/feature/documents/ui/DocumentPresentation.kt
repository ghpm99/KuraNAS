package com.kuranas.android.feature.documents.ui

import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Article
import androidx.compose.material.icons.filled.Description
import androidx.compose.material.icons.filled.PictureAsPdf
import androidx.compose.material.icons.filled.TableChart
import androidx.compose.ui.graphics.vector.ImageVector

private val SPREADSHEET_FORMATS = setOf(".xls", ".xlsx", ".ods", ".csv")
private val PLAIN_TEXT_FORMATS = setOf(".txt", ".md", ".rtf")

internal fun documentFormatIcon(format: String): ImageVector = when (format.lowercase()) {
    ".pdf" -> Icons.Default.PictureAsPdf
    in SPREADSHEET_FORMATS -> Icons.Default.TableChart
    in PLAIN_TEXT_FORMATS -> Icons.Default.Article
    else -> Icons.Default.Description
}
