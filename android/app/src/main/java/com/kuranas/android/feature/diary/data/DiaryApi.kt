package com.kuranas.android.feature.diary.data

import com.kuranas.android.core.network.PageDto
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import retrofit2.http.Body
import retrofit2.http.DELETE
import retrofit2.http.GET
import retrofit2.http.POST
import retrofit2.http.PUT
import retrofit2.http.Path
import retrofit2.http.Query

interface DiaryApi {
    @GET("api/v1/diary/")
    suspend fun getDiary(
        @Query("page") page: Int,
        @Query("page_size") pageSize: Int,
        @Query("date_from") dateFrom: String? = null,
        @Query("date_to") dateTo: String? = null,
    ): PageDto<DiaryEntryDto>

    @GET("api/v1/diary/summary")
    suspend fun getSummary(@Query("date") date: String? = null): DiarySummaryDto

    @POST("api/v1/diary/")
    suspend fun createEntry(@Body body: CreateDiaryRequest): DiaryEntryDto

    @POST("api/v1/diary/copy")
    suspend fun duplicateEntry(@Body body: DuplicateDiaryRequest): DiaryEntryDto

    @POST("api/v1/diary/stop")
    suspend fun stopRunningActivity(): DiaryEntryDto

    @PUT("api/v1/diary/{id}")
    suspend fun updateEntry(@Path("id") id: Int, @Body body: EditDiaryRequest): DiaryEntryDto

    @DELETE("api/v1/diary/{id}")
    suspend fun deleteEntry(@Path("id") id: Int)
}

/** Mirrors diary.DiaryDto. An activity with no `ended_at` is still running. */
@Serializable
data class DiaryEntryDto(
    val id: Int = 0,
    val name: String = "",
    val description: String = "",
    @SerialName("start_time") val startTime: String = "",
    @SerialName("ended_at") val endedAt: String? = null,
    val duration: Int = 0,
) {
    val isRunning: Boolean get() = endedAt == null
}

/** Mirrors diary.DiarySummary. */
@Serializable
data class DiarySummaryDto(
    val date: String = "",
    @SerialName("total_activities") val totalActivities: Int = 0,
    @SerialName("total_time_spent_seconds") val totalTimeSpentSeconds: Int = 0,
    @SerialName("longest_activity") val longestActivity: LongestActivityDto? = null,
    val activities: List<ActivityTimeSpentDto> = emptyList(),
)

@Serializable
data class LongestActivityDto(
    val name: String = "",
    @SerialName("duration_seconds") val durationSeconds: Int = 0,
    @SerialName("duration_formatted") val durationFormatted: String = "",
)

@Serializable
data class ActivityTimeSpentDto(
    val name: String = "",
    @SerialName("duration_seconds") val durationSeconds: Int = 0,
    val occurrences: Int = 0,
)

@Serializable
data class CreateDiaryRequest(val name: String, val description: String = "")

@Serializable
data class DuplicateDiaryRequest(val id: Int)

@Serializable
data class EditDiaryRequest(
    val name: String,
    val description: String,
    @SerialName("start_time") val startTime: String,
    @SerialName("ended_at") val endedAt: String?,
)
