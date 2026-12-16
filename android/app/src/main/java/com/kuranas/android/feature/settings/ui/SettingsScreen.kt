package com.kuranas.android.feature.settings.ui

import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Circle
import androidx.compose.material.icons.filled.Cloud
import androidx.compose.material.icons.filled.Info
import androidx.compose.material.icons.filled.Logout
import androidx.compose.material.icons.filled.PhotoCamera
import androidx.compose.material.icons.filled.Update
import androidx.compose.material.icons.filled.Upload
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalUriHandler
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.BuildConfig
import com.kuranas.android.R
import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.components.ChangeServerConfirmationDialog
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.files.ui.destinationLabel
import com.kuranas.android.ui.theme.StatusNegative
import com.kuranas.android.ui.theme.StatusPositive

@Composable
fun SettingsScreen(onNavigateBack: () -> Unit, onOpenCameraUpload: () -> Unit, viewModel: SettingsViewModel = hiltViewModel()) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    var isChangeServerDialogVisible by remember { mutableStateOf(false) }
    val uriHandler = LocalUriHandler.current
    ReconnectionRefresh(viewModel::refresh)

    Column(modifier = Modifier.fillMaxSize().padding(horizontal = 16.dp)) {
        KNHeader(title = stringResource(R.string.settings_title), leadingIcon = Icons.AutoMirrored.Filled.ArrowBack, onLeadingClick = onNavigateBack)

        if (state.isLoading) {
            LoadingView()
            return@Column
        }

        LazyColumn(contentPadding = PaddingValues(bottom = 24.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
            item {
                Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Light).padding(16.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Icon(Icons.Default.Cloud, contentDescription = null, tint = MaterialTheme.colorScheme.primary)
                        Text(stringResource(R.string.settings_server), style = MaterialTheme.typography.titleMedium)
                    }
                    Spacer(Modifier.height(8.dp))
                    Text(state.currentServerUrl, style = MaterialTheme.typography.bodyMedium)
                    Spacer(Modifier.height(4.dp))
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                        val statusColor = if (state.isServerReachable) StatusPositive else StatusNegative
                        val statusLabel = if (state.isServerReachable) R.string.settings_connected else R.string.settings_disconnected
                        Icon(Icons.Default.Circle, contentDescription = null, modifier = Modifier.size(8.dp), tint = statusColor)
                        Text(stringResource(statusLabel), style = MaterialTheme.typography.bodySmall, color = statusColor)
                    }
                    if (!state.isServerReachable) {
                        state.error?.let { Text(it, style = MaterialTheme.typography.bodySmall, color = StatusNegative) }
                        TextButton(onClick = viewModel::load) { Text(stringResource(R.string.action_retry)) }
                    }
                }
            }

            state.about?.let { about ->
                item {
                    Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Flat).padding(16.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(Icons.Default.Info, contentDescription = null, tint = MaterialTheme.colorScheme.secondary)
                            Text(stringResource(R.string.settings_about_server), style = MaterialTheme.typography.titleMedium)
                        }
                        Spacer(Modifier.height(8.dp))
                        Text(stringResource(R.string.settings_version, about.version), style = MaterialTheme.typography.bodyMedium)
                        Text(stringResource(R.string.settings_platform, about.platform), style = MaterialTheme.typography.bodySmall)
                        resolveServerUptime(about)?.let { uptime ->
                            Text(stringResource(R.string.settings_uptime, formatUptime(uptime)), style = MaterialTheme.typography.bodySmall)
                        }
                    }
                }
            }

            item {
                Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Flat).padding(16.dp)) {
                    Text(stringResource(R.string.settings_app_version, BuildConfig.VERSION_NAME), style = MaterialTheme.typography.bodyMedium)
                }
            }

            state.directUploadDestination?.let { destination ->
                item {
                    Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Flat).padding(16.dp)) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            Icon(Icons.Default.Upload, contentDescription = null, tint = MaterialTheme.colorScheme.secondary)
                            Text(stringResource(R.string.settings_direct_upload_title), style = MaterialTheme.typography.titleMedium)
                        }
                        Spacer(Modifier.height(8.dp))
                        Text(stringResource(R.string.settings_direct_upload_folder, destinationLabel(destination)), style = MaterialTheme.typography.bodyMedium)
                        TextButton(onClick = viewModel::stopDirectUpload) {
                            Text(stringResource(R.string.settings_direct_upload_stop))
                        }
                    }
                }
            }

            item {
                Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Flat).clickable(onClick = onOpenCameraUpload).padding(16.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        Icon(Icons.Default.PhotoCamera, contentDescription = null, tint = MaterialTheme.colorScheme.secondary)
                        Text(stringResource(R.string.camera_upload_entry), style = MaterialTheme.typography.titleMedium)
                    }
                    Spacer(Modifier.height(4.dp))
                    Text(stringResource(R.string.camera_upload_entry_description), style = MaterialTheme.typography.bodySmall)
                }
            }

            state.updateStatus?.let { update ->
                if (update.hasUpdate) {
                    item {
                        Column(modifier = Modifier.fillMaxWidth().glass(GlassLevel.Strong).padding(16.dp)) {
                            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                Icon(Icons.Default.Update, contentDescription = null, tint = MaterialTheme.colorScheme.primary)
                                Text(stringResource(R.string.settings_update_available), style = MaterialTheme.typography.titleMedium)
                            }
                            Spacer(Modifier.height(4.dp))
                            Text(stringResource(R.string.settings_update_detail, update.latestVersion.orEmpty(), update.currentVersion.orEmpty()), style = MaterialTheme.typography.bodySmall)
                            if (update.releaseUrl.isNotBlank()) {
                                TextButton(onClick = { uriHandler.openUri(update.releaseUrl) }) {
                                    Text(stringResource(R.string.settings_update_release_notes))
                                }
                            }
                        }
                    }
                }
            }

            item {
                Button(
                    onClick = { isChangeServerDialogVisible = true },
                    colors = ButtonDefaults.buttonColors(containerColor = StatusNegative),
                    modifier = Modifier.fillMaxWidth(),
                ) {
                    Icon(Icons.Default.Logout, contentDescription = null, modifier = Modifier.size(18.dp))
                    Spacer(Modifier.size(8.dp))
                    Text(stringResource(R.string.action_change_server))
                }
            }
        }
    }

    if (isChangeServerDialogVisible) {
        ChangeServerConfirmationDialog(
            onConfirm = {
                isChangeServerDialogVisible = false
                viewModel.changeServer()
            },
            onDismiss = { isChangeServerDialogVisible = false },
        )
    }
}
