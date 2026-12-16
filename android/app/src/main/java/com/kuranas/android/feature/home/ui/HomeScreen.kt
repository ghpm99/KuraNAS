package com.kuranas.android.feature.home.ui

import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.adaptiveContentWidth
import com.kuranas.android.core.ui.adaptiveGridCells
import com.kuranas.android.core.ui.rememberAdaptiveLayoutMode
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.LinearProgressIndicator
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.text.style.TextOverflow
import coil3.compose.AsyncImage
import com.kuranas.android.feature.home.data.ContinueWatchingEntry
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyGridItemSpanScope
import androidx.compose.foundation.lazy.grid.LazyGridScope
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Folder
import androidx.compose.material.icons.filled.MusicNote
import androidx.compose.material.icons.filled.Pause
import androidx.compose.material.icons.filled.PlayArrow
import androidx.compose.material.icons.filled.Photo
import androidx.compose.material.icons.filled.VideoLibrary
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.R
import com.kuranas.android.core.ui.components.FileSizeText
import com.kuranas.android.core.ui.components.formatBytes
import com.kuranas.android.feature.home.data.StorageSummary
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.files.data.FileItemDto
import com.kuranas.android.feature.home.data.ActiveJobs
import com.kuranas.android.feature.home.data.BackupSummary
import com.kuranas.android.feature.home.data.HomeBackupState
import com.kuranas.android.feature.home.data.IndexingHealth
import com.kuranas.android.feature.home.data.IndexingStatus
import com.kuranas.android.feature.home.data.hasIndexingProblem
import com.kuranas.android.feature.home.data.resolveBackupState
import com.kuranas.android.feature.home.data.resolveIndexingStatus
import com.kuranas.android.feature.jobs.ui.formatJobDate
import com.kuranas.android.feature.home.data.RecentFileDto
import com.kuranas.android.feature.home.data.RecentPhoto
import com.kuranas.android.feature.music.data.TrackDto
import com.kuranas.android.feature.music.playback.NowPlayingState

private val HomeMinColumnWidth = 320.dp
private val FullWidthSpan: LazyGridItemSpanScope.() -> GridItemSpan = { GridItemSpan(maxLineSpan) }

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun HomeScreen(
    onOpenFiles: () -> Unit,
    onOpenMusic: () -> Unit,
    onOpenVideo: () -> Unit,
    onOpenImages: () -> Unit,
    onOpenImage: (String) -> Unit,
    onOpenVideoFile: (String) -> Unit,
    onPlayAudio: (String) -> Unit,
    onOpenFile: (String, String) -> Unit,
    onOpenFolder: (String, String) -> Unit,
    onOpenSearch: () -> Unit,
    onOpenJobs: () -> Unit,
    onOpenJobDetail: (Int) -> Unit,
    viewModel: HomeViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val nowPlaying by viewModel.nowPlaying.collectAsStateWithLifecycle()
    val isRefreshing by viewModel.isRefreshing.collectAsStateWithLifecycle()

    var firstResume by rememberSaveable { mutableStateOf(true) }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        if (firstResume) firstResume = false else viewModel.refresh()
    }

    ReconnectionRefresh(viewModel::refresh)

    Box(modifier = Modifier.fillMaxSize(), contentAlignment = Alignment.TopCenter) {
    Column(modifier = Modifier.fillMaxSize().adaptiveContentWidth(rememberAdaptiveLayoutMode()).padding(horizontal = 16.dp)) {
        KNHeader(title = stringResource(R.string.nav_home), onSearchClick = onOpenSearch)
        PullToRefreshBox(
            isRefreshing = isRefreshing,
            onRefresh = viewModel::refresh,
            modifier = Modifier.fillMaxSize(),
        ) {
            LazyVerticalGrid(
                columns = adaptiveGridCells(HomeMinColumnWidth),
                modifier = Modifier.fillMaxSize(),
                contentPadding = PaddingValues(bottom = 24.dp),
                verticalArrangement = Arrangement.spacedBy(12.dp),
                horizontalArrangement = Arrangement.spacedBy(12.dp),
            ) {
                item(span = FullWidthSpan) {
                    ContinueWatchingBlock(
                        continueWatching = state.continueWatching,
                        onRetry = viewModel::retryContinueWatching,
                        onOpenVideoFile = onOpenVideoFile,
                    )
                }
                item(span = FullWidthSpan) {
                    ContinueListeningBlock(
                        nowPlaying = nowPlaying,
                        recentlyPlayed = state.continueListening,
                        onRetry = viewModel::retryContinueListening,
                        onToggleCurrentTrack = viewModel::toggleCurrentTrack,
                        onPlayRecentlyPlayed = viewModel::playRecentlyPlayed,
                    )
                }
                item(span = FullWidthSpan) {
                    RecentPhotosBlock(
                        recentPhotos = state.recentPhotos,
                        onRetry = viewModel::retryRecentPhotos,
                        onOpenImage = onOpenImage,
                    )
                }
                item(span = FullWidthSpan) {
                    Spacer(Modifier.height(4.dp))
                    Text(stringResource(R.string.home_recent_files_title), style = MaterialTheme.typography.titleMedium)
                }
                recentFilesBlock(
                    recentFiles = state.recentFiles,
                    onRetry = viewModel::retryRecentFiles,
                    onOpenImage = onOpenImage,
                    onOpenVideoFile = onOpenVideoFile,
                    onPlayAudio = onPlayAudio,
                    onOpenFile = onOpenFile,
                )
                item(span = FullWidthSpan) {
                    Spacer(Modifier.height(4.dp))
                    Text(stringResource(R.string.nav_favorites), style = MaterialTheme.typography.titleMedium)
                }
                favoritesBlock(
                    favorites = state.favorites,
                    onRetry = viewModel::retryFavorites,
                    onOpenImage = onOpenImage,
                    onOpenVideoFile = onOpenVideoFile,
                    onPlayAudio = onPlayAudio,
                    onOpenFile = onOpenFile,
                    onOpenFolder = onOpenFolder,
                )
                item(span = FullWidthSpan) {
                    StatusBlock(
                        state = state,
                        onRetryStorage = viewModel::retryStorage,
                        onRetryIndexing = viewModel::retryIndexing,
                        onRetryBackup = viewModel::retryBackup,
                        onRetryActiveJobs = viewModel::retryActiveJobs,
                        onOpenJobs = onOpenJobs,
                        onOpenJobDetail = onOpenJobDetail,
                    )
                }
                item(span = FullWidthSpan) {
                    Text(stringResource(R.string.home_quick_access), style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(vertical = 4.dp))
                    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                        QuickAccessItem(stringResource(R.string.nav_files), Icons.Default.Folder, Modifier.weight(1f), onOpenFiles)
                        QuickAccessItem(stringResource(R.string.nav_music), Icons.Default.MusicNote, Modifier.weight(1f), onOpenMusic)
                        QuickAccessItem(stringResource(R.string.nav_videos), Icons.Default.VideoLibrary, Modifier.weight(1f), onOpenVideo)
                        QuickAccessItem(stringResource(R.string.nav_images), Icons.Default.Photo, Modifier.weight(1f), onOpenImages)
                    }
                }
            }
        }
    }
    }
}

@Composable
private fun StatusBlock(
    state: HomeUiState,
    onRetryStorage: () -> Unit,
    onRetryIndexing: () -> Unit,
    onRetryBackup: () -> Unit,
    onRetryActiveJobs: () -> Unit,
    onOpenJobs: () -> Unit,
    onOpenJobDetail: (Int) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.home_status_title), style = MaterialTheme.typography.titleMedium)
        StatusPart(state.storage, onRetryStorage) { storage ->
            StatsCard(storage)
        }
        StatusPart(state.indexing, onRetryIndexing) { health ->
            IndexingStatusCard(health, onClick = onOpenJobs)
        }
        StatusPart(state.backup, onRetryBackup) { backup ->
            BackupStatusCard(backup, onClick = { openBackupJob(backup, onOpenJobs, onOpenJobDetail) })
        }
        StatusPart(state.activeJobs, onRetryActiveJobs) { activeJobs ->
            ActiveJobsStatusCard(activeJobs, onClick = onOpenJobs)
        }
    }
}

@Composable
private fun <T> StatusPart(part: HomeBlockState<T>, onRetry: () -> Unit, content: @Composable (T) -> Unit) {
    when (part) {
        is HomeBlockState.Loading -> BlockPlaceholder(height = StatusPartPlaceholderHeight) { LoadingView() }
        is HomeBlockState.Failed -> BlockPlaceholder(height = StatusPartPlaceholderHeight) {
            BlockError(part.message, onRetry)
        }
        is HomeBlockState.Loaded -> content(part.content)
    }
}

@Composable
private fun IndexingStatusCard(health: IndexingHealth, onClick: () -> Unit) {
    val statusLabel = when (resolveIndexingStatus(health)) {
        IndexingStatus.OK -> R.string.home_indexing_ok
        IndexingStatus.SCANNING -> R.string.home_indexing_scanning
        IndexingStatus.ERROR -> R.string.home_indexing_error
    }
    StatusCard(
        label = stringResource(R.string.home_indexing_label),
        value = stringResource(statusLabel),
        hasProblem = hasIndexingProblem(health),
        onClick = onClick,
    ) {
        Text(
            pluralStringResource(R.plurals.home_indexed_files, health.indexedFiles.toInt(), health.indexedFiles),
            style = MaterialTheme.typography.bodySmall,
        )
        Text(
            pluralStringResource(R.plurals.home_errors_last_24h, health.errorsLast24h.toInt(), health.errorsLast24h),
            style = MaterialTheme.typography.bodySmall,
        )
    }
}

@Composable
private fun BackupStatusCard(backup: BackupSummary, onClick: () -> Unit) {
    val backupState = resolveBackupState(backup)
    val valueLabel = when (backupState) {
        HomeBackupState.DISABLED -> R.string.home_backup_disabled
        HomeBackupState.NEVER_RAN -> R.string.home_backup_never_ran
        HomeBackupState.RUNNING -> R.string.home_backup_running
        HomeBackupState.PROBLEM -> R.string.home_backup_problem
        HomeBackupState.UP_TO_DATE -> R.string.home_backup_up_to_date
    }
    val detail = when {
        backupState == HomeBackupState.PROBLEM && !backup.lastError.isNullOrEmpty() -> backup.lastError
        backup.endedAt != null -> formatJobDate(backup.endedAt)
        else -> null
    }
    StatusCard(
        label = stringResource(R.string.home_backup_label),
        value = stringResource(valueLabel),
        hasProblem = backupState == HomeBackupState.PROBLEM,
        onClick = onClick,
    ) {
        detail?.let { text -> Text(text, style = MaterialTheme.typography.bodySmall) }
    }
}

@Composable
private fun ActiveJobsStatusCard(activeJobs: ActiveJobs, onClick: () -> Unit) {
    StatusCard(
        label = stringResource(R.string.home_jobs_label),
        value = pluralStringResource(R.plurals.home_jobs_in_progress, activeJobs.total, activeJobs.total),
        hasProblem = false,
        onClick = onClick,
    ) {
        Text(
            stringResource(R.string.home_jobs_breakdown, activeJobs.running, activeJobs.queued),
            style = MaterialTheme.typography.bodySmall,
        )
    }
}

@Composable
private fun StatusCard(
    label: String,
    value: String,
    hasProblem: Boolean,
    onClick: () -> Unit,
    details: @Composable () -> Unit,
) {
    val problemDescription = stringResource(R.string.home_problem_in, label)
    val shape = RoundedCornerShape(16.dp)
    val problemBorder = if (hasProblem) Modifier.border(1.dp, MaterialTheme.colorScheme.error, shape) else Modifier
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 16.dp)
            .then(problemBorder)
            .clip(shape)
            .clickable(onClick = onClick)
            .semantics(mergeDescendants = true) { if (hasProblem) contentDescription = problemDescription }
            .padding(16.dp),
    ) {
        Text(label, style = MaterialTheme.typography.labelMedium)
        Text(
            value,
            style = MaterialTheme.typography.titleLarge,
            color = if (hasProblem) MaterialTheme.colorScheme.error else Color.Unspecified,
        )
        details()
    }
}

@Composable
private fun ContinueWatchingBlock(
    continueWatching: HomeBlockState<List<ContinueWatchingEntry>>,
    onRetry: () -> Unit,
    onOpenVideoFile: (String) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.video_continue_watching), style = MaterialTheme.typography.titleMedium)
        when (continueWatching) {
            is HomeBlockState.Loading -> BlockPlaceholder(height = ContinueWatchingPlaceholderHeight) { LoadingView() }
            is HomeBlockState.Failed -> BlockPlaceholder(height = ContinueWatchingPlaceholderHeight) {
                BlockError(continueWatching.message, onRetry)
            }
            is HomeBlockState.Loaded -> {
                if (continueWatching.content.isEmpty()) {
                    Text(stringResource(R.string.home_continue_watching_empty), style = MaterialTheme.typography.bodyMedium)
                    return@Column
                }
                LazyRow(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    items(continueWatching.content, key = { entry -> entry.videoId }) { entry ->
                        ContinueWatchingCard(entry, onClick = { onOpenVideoFile(entry.videoId.toString()) })
                    }
                }
            }
        }
    }
}

@Composable
private fun RecentPhotosBlock(
    recentPhotos: HomeBlockState<List<RecentPhoto>>,
    onRetry: () -> Unit,
    onOpenImage: (String) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.home_recent_photos_title), style = MaterialTheme.typography.titleMedium)
        when (recentPhotos) {
            is HomeBlockState.Loading -> BlockPlaceholder(height = RecentPhotosPlaceholderHeight) { LoadingView() }
            is HomeBlockState.Failed -> BlockPlaceholder(height = RecentPhotosPlaceholderHeight) {
                BlockError(recentPhotos.message, onRetry)
            }
            is HomeBlockState.Loaded -> {
                if (recentPhotos.content.isEmpty()) {
                    Text(stringResource(R.string.home_recent_photos_empty), style = MaterialTheme.typography.bodyMedium)
                    return@Column
                }
                LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    items(recentPhotos.content, key = { photo -> photo.id }) { photo ->
                        AsyncImage(
                            model = photo.thumbnailUrl,
                            contentDescription = photo.name,
                            contentScale = ContentScale.Crop,
                            modifier = Modifier
                                .size(RecentPhotoSize)
                                .clip(RoundedCornerShape(12.dp))
                                .clickable { onOpenImage(photo.id.toString()) },
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun ContinueListeningBlock(
    nowPlaying: NowPlayingState,
    recentlyPlayed: HomeBlockState<List<TrackDto>>,
    onRetry: () -> Unit,
    onToggleCurrentTrack: () -> Unit,
    onPlayRecentlyPlayed: (List<TrackDto>, Int) -> Unit,
) {
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(stringResource(R.string.home_continue_listening_title), style = MaterialTheme.typography.titleMedium)
        val currentTrack = nowPlaying.currentTrack
        if (currentTrack != null) {
            CurrentTrackCard(currentTrack, nowPlaying, onToggleCurrentTrack)
            return@Column
        }
        when (recentlyPlayed) {
            is HomeBlockState.Loading -> BlockPlaceholder(height = ContinueListeningPlaceholderHeight) { LoadingView() }
            is HomeBlockState.Failed -> BlockPlaceholder(height = ContinueListeningPlaceholderHeight) {
                BlockError(recentlyPlayed.message, onRetry)
            }
            is HomeBlockState.Loaded -> {
                if (recentlyPlayed.content.isEmpty()) {
                    Text(stringResource(R.string.home_continue_listening_empty), style = MaterialTheme.typography.bodyMedium)
                    return@Column
                }
                recentlyPlayed.content.forEachIndexed { index, track ->
                    TrackRow(track, onClick = { onPlayRecentlyPlayed(recentlyPlayed.content, index) })
                }
            }
        }
    }
}

@Composable
private fun CurrentTrackCard(track: TrackDto, nowPlaying: NowPlayingState, onToggleCurrentTrack: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Light, radius = 12.dp)
            .padding(start = 16.dp, top = 8.dp, bottom = 8.dp, end = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(track.title, style = MaterialTheme.typography.bodyMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            track.artist?.let { artist ->
                Text(artist, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
            Text(
                pluralStringResource(R.plurals.music_track_count, nowPlaying.queue.size, nowPlaying.queue.size),
                style = MaterialTheme.typography.bodySmall,
            )
        }
        IconButton(onClick = onToggleCurrentTrack) {
            Icon(
                imageVector = if (nowPlaying.isPlaying) Icons.Default.Pause else Icons.Default.PlayArrow,
                contentDescription = stringResource(if (nowPlaying.isPlaying) R.string.cd_pause else R.string.cd_play),
            )
        }
    }
}

@Composable
private fun TrackRow(track: TrackDto, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .glass(GlassLevel.Flat, radius = 12.dp)
            .padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(track.title, style = MaterialTheme.typography.bodyMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
            track.artist?.let { artist ->
                Text(artist, style = MaterialTheme.typography.bodySmall, maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        Icon(Icons.Default.PlayArrow, contentDescription = stringResource(R.string.cd_play))
    }
}

@Composable
private fun ContinueWatchingCard(entry: ContinueWatchingEntry, onClick: () -> Unit) {
    Column(
        modifier = Modifier
            .width(ContinueWatchingCardWidth)
            .clip(RoundedCornerShape(12.dp))
            .clickable(onClick = onClick)
            .glass(GlassLevel.Light, radius = 12.dp)
            .padding(8.dp),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        AsyncImage(
            model = entry.thumbnailUrl,
            contentDescription = entry.fileName,
            contentScale = ContentScale.Crop,
            modifier = Modifier
                .fillMaxWidth()
                .height(ContinueWatchingThumbnailHeight)
                .clip(RoundedCornerShape(8.dp)),
        )
        Text(
            entry.seriesName ?: entry.fileName,
            style = MaterialTheme.typography.bodyMedium,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Text(
            continueWatchingSubtitle(entry),
            style = MaterialTheme.typography.bodySmall,
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        LinearProgressIndicator(progress = { entry.progressFraction }, modifier = Modifier.fillMaxWidth())
    }
}

@Composable
private fun continueWatchingSubtitle(entry: ContinueWatchingEntry): String {
    val episode = entry.episode
    return when {
        entry.seriesName == null -> entry.parentPath
        episode == null -> entry.fileName
        entry.season == null -> stringResource(R.string.home_continue_watching_episode, episode)
        else -> stringResource(R.string.home_continue_watching_season_episode, entry.season, episode)
    }
}

private fun LazyGridScope.recentFilesBlock(
    recentFiles: HomeBlockState<List<RecentFileDto>>,
    onRetry: () -> Unit,
    onOpenImage: (String) -> Unit,
    onOpenVideoFile: (String) -> Unit,
    onPlayAudio: (String) -> Unit,
    onOpenFile: (String, String) -> Unit,
) {
    when (recentFiles) {
        is HomeBlockState.Loading -> item(span = FullWidthSpan) {
            BlockPlaceholder(height = RecentFilesPlaceholderHeight) { LoadingView() }
        }
        is HomeBlockState.Failed -> item(span = FullWidthSpan) {
            BlockPlaceholder(height = RecentFilesPlaceholderHeight) {
                BlockError(recentFiles.message, onRetry)
            }
        }
        is HomeBlockState.Loaded -> {
            if (recentFiles.content.isEmpty()) {
                item(span = FullWidthSpan) {
                    Text(
                        stringResource(R.string.home_recent_files_empty),
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
                return
            }
            items(recentFiles.content.take(10)) { file ->
                RecentFileItem(
                    name = file.name,
                    size = file.size,
                    mimeType = file.mimeType,
                    onClick = {
                        openFileByMimeType(
                            fileId = file.id.toString(),
                            fileName = file.name,
                            mimeType = file.mimeType,
                            onOpenImage = onOpenImage,
                            onOpenVideoFile = onOpenVideoFile,
                            onPlayAudio = onPlayAudio,
                            onOpenFile = onOpenFile,
                        )
                    },
                )
            }
        }
    }
}

private fun LazyGridScope.favoritesBlock(
    favorites: HomeBlockState<List<FileItemDto>>,
    onRetry: () -> Unit,
    onOpenImage: (String) -> Unit,
    onOpenVideoFile: (String) -> Unit,
    onPlayAudio: (String) -> Unit,
    onOpenFile: (String, String) -> Unit,
    onOpenFolder: (String, String) -> Unit,
) {
    when (favorites) {
        is HomeBlockState.Loading -> item(span = FullWidthSpan) {
            BlockPlaceholder(height = RecentFilesPlaceholderHeight) { LoadingView() }
        }
        is HomeBlockState.Failed -> item(span = FullWidthSpan) {
            BlockPlaceholder(height = RecentFilesPlaceholderHeight) {
                BlockError(favorites.message, onRetry)
            }
        }
        is HomeBlockState.Loaded -> {
            if (favorites.content.isEmpty()) {
                item(span = FullWidthSpan) {
                    Text(
                        stringResource(R.string.favorites_empty),
                        style = MaterialTheme.typography.bodyMedium,
                    )
                }
                return
            }
            items(favorites.content) { file ->
                RecentFileItem(
                    name = file.name,
                    size = file.size,
                    mimeType = file.mimeType,
                    onClick = {
                        if (file.isDir) {
                            onOpenFolder(file.id, file.name)
                        } else {
                            openFileByMimeType(
                                fileId = file.id,
                                fileName = file.name,
                                mimeType = file.mimeType,
                                onOpenImage = onOpenImage,
                                onOpenVideoFile = onOpenVideoFile,
                                onPlayAudio = onPlayAudio,
                                onOpenFile = onOpenFile,
                            )
                        }
                    },
                )
            }
        }
    }
}

private fun openFileByMimeType(
    fileId: String,
    fileName: String,
    mimeType: String,
    onOpenImage: (String) -> Unit,
    onOpenVideoFile: (String) -> Unit,
    onPlayAudio: (String) -> Unit,
    onOpenFile: (String, String) -> Unit,
) {
    when {
        mimeType.startsWith("image/") -> onOpenImage(fileId)
        mimeType.startsWith("video/") -> onOpenVideoFile(fileId)
        mimeType.startsWith("audio/") -> onPlayAudio(fileId)
        else -> onOpenFile(fileId, fileName)
    }
}

private val StatusPartPlaceholderHeight = 120.dp
private val ContinueWatchingPlaceholderHeight = 140.dp
private val ContinueListeningPlaceholderHeight = 140.dp
private val RecentPhotosPlaceholderHeight = 120.dp
private val RecentPhotoSize = 120.dp
private val ContinueWatchingCardWidth = 200.dp
private val ContinueWatchingThumbnailHeight = 112.dp
private val RecentFilesPlaceholderHeight = 160.dp

@Composable
private fun BlockPlaceholder(height: Dp, content: @Composable () -> Unit) {
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .height(height)
            .glass(GlassLevel.Flat, radius = 16.dp),
        contentAlignment = Alignment.Center,
    ) {
        content()
    }
}

@Composable
private fun BlockError(message: String, onRetry: () -> Unit) {
    Column(
        modifier = Modifier.padding(16.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Text(message, style = MaterialTheme.typography.bodyMedium)
        TextButton(onClick = onRetry) { Text(stringResource(R.string.action_retry)) }
    }
}

@Composable
private fun StatsCard(storage: StorageSummary) {
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Strong)
            .padding(20.dp),
    ) {
        Text(stringResource(R.string.home_storage), style = MaterialTheme.typography.labelMedium)
        Spacer(Modifier.height(4.dp))
        Text(
            stringResource(R.string.home_storage_used_of_total, formatBytes(storage.usedBytes), formatBytes(storage.totalBytes)),
            style = MaterialTheme.typography.headlineMedium,
        )
        Text(stringResource(R.string.home_storage_free, formatBytes(storage.freeBytes)), style = MaterialTheme.typography.bodySmall)
        Text(
            pluralStringResource(R.plurals.home_file_count, storage.totalFiles.toInt(), storage.totalFiles),
            style = MaterialTheme.typography.bodySmall,
        )
    }
}

@Composable
private fun QuickAccessItem(label: String, icon: ImageVector, modifier: Modifier, onClick: () -> Unit) {
    Column(
        modifier = modifier
            .glass(GlassLevel.Light, radius = 16.dp)
            .clickable(onClick = onClick)
            .padding(12.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.Center,
    ) {
        Icon(icon, contentDescription = label, modifier = Modifier.size(28.dp), tint = MaterialTheme.colorScheme.primary)
        Spacer(Modifier.height(4.dp))
        Text(label, style = MaterialTheme.typography.labelMedium)
    }
}

@Composable
private fun RecentFileItem(name: String, size: Long, mimeType: String, onClick: () -> Unit) {
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Flat, radius = 12.dp)
            .clickable(onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.SpaceBetween,
    ) {
        Column(modifier = Modifier.weight(1f)) {
            Text(name, style = MaterialTheme.typography.bodyMedium, maxLines = 1)
            Text(mimeType, style = MaterialTheme.typography.bodySmall, maxLines = 1)
        }
        FileSizeText(size)
    }
}

private fun openBackupJob(backup: BackupSummary, onOpenJobs: () -> Unit, onOpenJobDetail: (Int) -> Unit) {
    val backupJobId = backup.jobId
    if (backupJobId == null) {
        onOpenJobs()
        return
    }
    onOpenJobDetail(backupJobId)
}
