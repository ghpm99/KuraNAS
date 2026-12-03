package com.kuranas.android.feature.diary.data

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.core.paging.toListPage
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

class DiaryRepository @Inject constructor(private val api: DiaryApi) {

    suspend fun getActivities(
        page: Int,
        dateFrom: String? = null,
        dateTo: String? = null,
    ): AppResult<ListPage<DiaryEntryDto>> = safeApiCall {
        api.getDiary(page, DIARY_PAGE_SIZE, dateFrom, dateTo).toListPage()
    }

    suspend fun getSummary(date: String? = null): AppResult<DiarySummaryDto> = safeApiCall { api.getSummary(date) }

    suspend fun createActivity(name: String, description: String): AppResult<DiaryEntryDto> =
        safeApiCall { api.createEntry(CreateDiaryRequest(name = name, description = description)) }

    suspend fun repeatActivity(id: Int): AppResult<DiaryEntryDto> =
        safeApiCall { api.duplicateEntry(DuplicateDiaryRequest(id)) }

    suspend fun editActivity(
        id: Int,
        name: String,
        description: String,
        startTime: String,
        endedAt: String?,
    ): AppResult<DiaryEntryDto> = safeApiCall {
        api.updateEntry(id, EditDiaryRequest(name = name, description = description, startTime = startTime, endedAt = endedAt))
    }

    suspend fun stopRunningActivity(): AppResult<DiaryEntryDto> = safeApiCall { api.stopRunningActivity() }

    suspend fun deleteActivity(id: Int): AppResult<Unit> = safeApiCall { api.deleteEntry(id) }

    private companion object {
        const val DIARY_PAGE_SIZE = 50
    }
}

@Module
@InstallIn(SingletonComponent::class)
object DiaryModule {
    @Provides
    @Singleton
    fun provideDiaryApi(retrofit: Retrofit): DiaryApi = retrofit.create(DiaryApi::class.java)
}
