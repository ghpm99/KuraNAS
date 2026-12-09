package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.server.ServerStore
import com.kuranas.android.feature.files.data.FileItemDto
import com.kuranas.android.feature.music.data.TrackDto
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import kotlinx.coroutines.flow.first
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

data class StorageSummary(
    val usedBytes: Long,
    val totalBytes: Long,
    val freeBytes: Long,
    val totalFiles: Long,
)

data class IndexingHealth(
    val status: String,
    val indexedFiles: Long,
    val errorsLast24h: Long,
    val lastScanAt: String?,
)

data class BackupSummary(
    val isEnabled: Boolean,
    val hasRun: Boolean,
    val status: String,
    val lastError: String?,
    val endedAt: String?,
    val jobId: Int? = null,
)

data class ActiveJobs(
    val queued: Int,
    val running: Int,
    val total: Int,
)

data class ContinueWatchingEntry(
    val videoId: Int,
    val fileName: String,
    val parentPath: String,
    val seriesName: String?,
    val season: Int?,
    val episode: Int?,
    val progressFraction: Float,
    val thumbnailUrl: String,
)

data class RecentPhoto(
    val id: Int,
    val name: String,
    val thumbnailUrl: String,
)

class HomeRepository @Inject constructor(
    private val api: HomeApi,
    private val serverStore: ServerStore,
) {

    suspend fun getStorageSummary(): AppResult<StorageSummary> = safeApiCall {
        val analytics = api.getAnalyticsStorage()
        StorageSummary(
            usedBytes = analytics.storage.usedBytes,
            totalBytes = analytics.storage.totalBytes,
            freeBytes = analytics.storage.freeBytes,
            totalFiles = analytics.counts.filesTotal,
        )
    }

    suspend fun getIndexingHealth(): AppResult<IndexingHealth> = safeApiCall {
        val health = api.getAnalyticsHealth()
        IndexingHealth(
            status = health.status,
            indexedFiles = health.indexedFiles,
            errorsLast24h = health.errorsLast24h,
            lastScanAt = health.lastScanAt,
        )
    }

    suspend fun getBackupSummary(): AppResult<BackupSummary> = safeApiCall {
        val backup = api.getBackupStatus()
        BackupSummary(
            isEnabled = backup.enabled,
            hasRun = backup.hasRun,
            status = backup.status,
            lastError = backup.lastError,
            endedAt = backup.endedAt,
            jobId = backup.jobId,
        )
    }

    suspend fun getActiveJobs(): AppResult<ActiveJobs> = safeApiCall {
        val counts = api.getActiveJobsCount()
        ActiveJobs(queued = counts.queued, running = counts.running, total = counts.total)
    }

    suspend fun getRecentFiles(): AppResult<List<RecentFileDto>> = safeApiCall {
        api.getAnalyticsRecentFiles()
    }

    suspend fun getContinueWatching(): AppResult<List<ContinueWatchingEntry>> = safeApiCall {
        val serverUrl = serverStore.serverUrl.first().orEmpty()
        api.getContinueWatching(CONTINUE_WATCHING_LIMIT).mapNotNull { item -> item.toEntry(serverUrl) }
    }

    suspend fun getRecentlyPlayedTracks(): AppResult<List<TrackDto>> = safeApiCall {
        api.getRecentPlays(page = 1, pageSize = RECENTLY_PLAYED_LIMIT).items.mapNotNull { play -> play.track }
    }

    suspend fun getRecentPhotos(): AppResult<List<RecentPhoto>> = safeApiCall {
        val serverUrl = serverStore.serverUrl.first().orEmpty()
        api.getRecentPhotos(sort = RECENT_PHOTOS_SORT, order = RECENT_PHOTOS_ORDER, pageSize = RECENT_PHOTOS_LIMIT)
            .items
            .filter { photo -> photo.fileId > 0 }
            .map { photo ->
                RecentPhoto(
                    id = photo.fileId,
                    name = photo.name,
                    thumbnailUrl = "$serverUrl/api/v1/files/thumbnail/${photo.fileId}?width=$PHOTO_THUMBNAIL_WIDTH&height=$PHOTO_THUMBNAIL_HEIGHT",
                )
            }
    }

    suspend fun getRecentlyStarred(): AppResult<List<FileItemDto>> = safeApiCall {
        api.getRecentlyStarred(page = 1, pageSize = FAVORITES_LIMIT, sort = FAVORITES_SORT).items
    }

    private fun ContinueWatchingItemDto.toEntry(serverUrl: String): ContinueWatchingEntry? {
        val watchedVideo = video ?: return null
        return ContinueWatchingEntry(
            videoId = watchedVideo.rawId,
            fileName = watchedVideo.name,
            parentPath = watchedVideo.parentPath,
            seriesName = seriesName?.takeIf { name -> name.isNotBlank() },
            season = season,
            episode = episode,
            progressFraction = progressFraction(),
            thumbnailUrl = "$serverUrl/api/v1/files/video-thumbnail/${watchedVideo.rawId}?width=$THUMBNAIL_WIDTH&height=$THUMBNAIL_HEIGHT",
        )
    }

    private fun ContinueWatchingItemDto.progressFraction(): Float {
        if (durationSeconds <= 0.0) return 0f
        return (positionSeconds / durationSeconds).coerceIn(0.0, 1.0).toFloat()
    }

    private companion object {
        const val CONTINUE_WATCHING_LIMIT = 4
        const val RECENTLY_PLAYED_LIMIT = 6
        const val RECENT_PHOTOS_LIMIT = 6
        const val FAVORITES_LIMIT = 6
        const val FAVORITES_SORT = "starred_at"
        const val RECENT_PHOTOS_SORT = "added_at"
        const val RECENT_PHOTOS_ORDER = "desc"
        const val PHOTO_THUMBNAIL_WIDTH = 480
        const val PHOTO_THUMBNAIL_HEIGHT = 360
        const val THUMBNAIL_WIDTH = 400
        const val THUMBNAIL_HEIGHT = 225
    }
}

@Module
@dagger.hilt.InstallIn(SingletonComponent::class)
object HomeModule {
    @Provides
    @Singleton
    fun provideHomeApi(retrofit: Retrofit): HomeApi = retrofit.create(HomeApi::class.java)
}
