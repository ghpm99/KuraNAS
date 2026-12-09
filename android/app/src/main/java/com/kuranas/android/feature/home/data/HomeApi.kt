package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.PageDto
import com.kuranas.android.core.network.mimeTypeForFormat
import com.kuranas.android.feature.files.data.FileItemDto
import com.kuranas.android.feature.images.data.ImageLibraryPageDto
import com.kuranas.android.feature.music.data.TrackDto
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import com.kuranas.android.feature.video.data.VideoItemDto
import retrofit2.http.GET
import retrofit2.http.Query

interface HomeApi {
    @GET("api/v1/analytics/storage")
    suspend fun getAnalyticsStorage(): AnalyticsStorageStatsDto

    @GET("api/v1/analytics/health")
    suspend fun getAnalyticsHealth(): AnalyticsHealthDto

    @GET("api/v1/backup/status")
    suspend fun getBackupStatus(): BackupStatusDto

    @GET("api/v1/jobs/active-count")
    suspend fun getActiveJobsCount(): ActiveJobsCountDto

    @GET("api/v1/analytics/recent-files")
    suspend fun getAnalyticsRecentFiles(): List<RecentFileDto>

    @GET("api/v1/video/continue")
    suspend fun getContinueWatching(@Query("limit") limit: Int): List<ContinueWatchingItemDto>

    @GET("api/v1/music/library/recent-plays")
    suspend fun getRecentPlays(
        @Query("page") page: Int,
        @Query("page_size") pageSize: Int,
    ): PageDto<RecentPlayDto>

    @GET("api/v1/image/library")
    suspend fun getRecentPhotos(
        @Query("sort") sort: String,
        @Query("order") order: String,
        @Query("page_size") pageSize: Int,
    ): ImageLibraryPageDto

    @GET("api/v1/files/starred")
    suspend fun getRecentlyStarred(
        @Query("page") page: Int,
        @Query("page_size") pageSize: Int,
        @Query("sort") sort: String,
    ): PageDto<FileItemDto>
}

@Serializable
data class RecentPlayDto(
    val track: TrackDto? = null,
    @SerialName("play_count") val playCount: Int = 0,
    @SerialName("last_played_at") val lastPlayedAt: String = "",
)

@Serializable
data class ContinueWatchingItemDto(
    val video: VideoItemDto? = null,
    @SerialName("position_seconds") val positionSeconds: Double = 0.0,
    @SerialName("duration_seconds") val durationSeconds: Double = 0.0,
    @SerialName("updated_at") val updatedAt: String = "",
    @SerialName("playlist_id") val playlistId: Int? = null,
    @SerialName("series_name") val seriesName: String? = null,
    val season: Int? = null,
    val episode: Int? = null,
)

@Serializable
data class RecentFileDto(
    val id: Int = 0,
    val name: String = "",
    val path: String = "",
    @SerialName("parent_path") val parentPath: String = "",
    val format: String = "",
    @SerialName("size_bytes") val sizeBytes: Long = 0,
    @SerialName("created_at") val createdAt: String = "",
    @SerialName("updated_at") val updatedAt: String = "",
) {
    val size: Long get() = sizeBytes
    val mimeType: String get() = mimeTypeForFormat(format)
}

@Serializable
data class AnalyticsStorageStatsDto(
    val storage: AnalyticsStorageDto = AnalyticsStorageDto(),
    val counts: AnalyticsCountsDto = AnalyticsCountsDto(),
)

@Serializable
data class AnalyticsStorageDto(
    @SerialName("total_bytes") val totalBytes: Long = 0,
    @SerialName("used_bytes") val usedBytes: Long = 0,
    @SerialName("free_bytes") val freeBytes: Long = 0,
    @SerialName("growth_bytes") val growthBytes: Long = 0,
)

@Serializable
data class AnalyticsCountsDto(
    @SerialName("files_total") val filesTotal: Long = 0,
    @SerialName("files_added") val filesAdded: Long = 0,
    val folders: Long = 0,
)

@Serializable
data class AnalyticsHealthDto(
    val status: String = "",
    @SerialName("last_scan_at") val lastScanAt: String? = null,
    @SerialName("indexed_files") val indexedFiles: Long = 0,
    @SerialName("errors_last_24h") val errorsLast24h: Long = 0,
)

@Serializable
data class BackupStatusDto(
    val enabled: Boolean = false,
    @SerialName("has_run") val hasRun: Boolean = false,
    val status: String = "",
    @SerialName("ended_at") val endedAt: String? = null,
    @SerialName("last_error") val lastError: String? = null,
    @SerialName("job_id") val jobId: Int? = null,
)

@Serializable
data class ActiveJobsCountDto(
    val queued: Int = 0,
    val running: Int = 0,
    val total: Int = 0,
)
