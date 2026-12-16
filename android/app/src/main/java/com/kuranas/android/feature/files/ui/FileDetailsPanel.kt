package com.kuranas.android.feature.files.ui

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import com.kuranas.android.R
import com.kuranas.android.core.ui.components.FileSizeText
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.files.data.FileItemDto

internal val FileDetailsPanelWidth = 340.dp

@Composable
internal fun FileDetailsPanel(file: FileItemDto?, onOpen: (FileItemDto) -> Unit, modifier: Modifier = Modifier) {
    Column(
        modifier = modifier
            .glass(GlassLevel.Light, radius = 12.dp)
            .padding(16.dp)
            .verticalScroll(rememberScrollState()),
        verticalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (file == null) {
            EmptyDetails()
            return@Column
        }
        Text(file.name, style = MaterialTheme.typography.titleMedium)
        DetailRow(stringResource(R.string.file_field_type), stringResource(if (file.isDir) R.string.file_type_folder else R.string.file_type_file))
        if (!file.isDir) {
            DetailRow(stringResource(R.string.file_field_format), file.format.ifBlank { stringResource(R.string.adaptive_details_no_value) })
            DetailRow(stringResource(R.string.file_field_size)) { FileSizeText(file.size) }
        }
        if (file.createdAt.isNotBlank()) DetailRow(stringResource(R.string.file_field_created), formatDate(file.createdAt))
        if (file.updatedAt.isNotBlank()) DetailRow(stringResource(R.string.file_field_updated), formatDate(file.updatedAt))
        if (!file.isDir) {
            TextButton(onClick = { onOpen(file) }) { Text(stringResource(R.string.adaptive_details_open)) }
        }
    }
}

@Composable
private fun EmptyDetails() {
    Column(modifier = Modifier.fillMaxSize(), horizontalAlignment = Alignment.CenterHorizontally) {
        Text(
            stringResource(R.string.adaptive_details_empty),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
    }
}

@Composable
private fun DetailRow(label: String, value: String) = DetailRow(label) {
    Text(value, style = MaterialTheme.typography.bodySmall)
}

@Composable
private fun DetailRow(label: String, value: @Composable () -> Unit) {
    Column(modifier = Modifier.fillMaxWidth()) {
        Text(label, style = MaterialTheme.typography.labelSmall, color = MaterialTheme.colorScheme.primary)
        value()
    }
}
