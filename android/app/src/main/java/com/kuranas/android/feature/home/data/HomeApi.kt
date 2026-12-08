package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.mimeTypeForFormat
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.http.GET

interface HomeApi {
    @GET("api/v1/analytics/storage")
    suspend fun getAnalyticsStorage(): AnalyticsStorageStatsDto

    @GET("api/v1/analytics/recent-files")
    suspend fun getAnalyticsRecentFiles(): List<RecentFileDto>
}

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
