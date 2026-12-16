package com.kuranas.android.feature.files.ui

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.MoreVert
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.kuranas.android.R

internal fun shouldOfferDownload(isDirectory: Boolean, onDownload: (() -> Unit)?): Boolean =
    !isDirectory && onDownload != null

@Composable
internal fun FileItemActionsMenu(
    isDirectory: Boolean,
    onDownload: (() -> Unit)?,
    onDelete: (() -> Unit)?,
) {
    val canDownload = shouldOfferDownload(isDirectory, onDownload)
    if (!canDownload && onDelete == null) return
    var isExpanded by remember { mutableStateOf(false) }
    Box {
        IconButton(onClick = { isExpanded = true }, modifier = Modifier.size(32.dp)) {
            Icon(
                imageVector = Icons.Default.MoreVert,
                contentDescription = stringResource(R.string.files_item_more_actions),
                tint = MaterialTheme.colorScheme.onSurfaceVariant,
                modifier = Modifier.size(18.dp),
            )
        }
        DropdownMenu(expanded = isExpanded, onDismissRequest = { isExpanded = false }) {
            if (canDownload) {
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.files_selection_download)) },
                    onClick = {
                        isExpanded = false
                        onDownload?.invoke()
                    },
                )
            }
            if (onDelete != null) {
                DropdownMenuItem(
                    text = { Text(stringResource(R.string.files_delete_action)) },
                    onClick = {
                        isExpanded = false
                        onDelete()
                    },
                )
            }
        }
    }
}
