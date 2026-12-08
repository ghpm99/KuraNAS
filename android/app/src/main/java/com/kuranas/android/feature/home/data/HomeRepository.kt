package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.network.safeApiCall
import dagger.Module
import dagger.Provides
import dagger.hilt.InstallIn
import dagger.hilt.components.SingletonComponent
import retrofit2.Retrofit
import javax.inject.Inject
import javax.inject.Singleton

data class StorageSummary(
    val usedBytes: Long,
    val totalFiles: Long,
)

class HomeRepository @Inject constructor(private val api: HomeApi) {

    suspend fun getStorageSummary(): AppResult<StorageSummary> = safeApiCall {
        val analytics = api.getAnalyticsStorage()
        StorageSummary(
            usedBytes = analytics.storage.usedBytes,
            totalFiles = analytics.counts.filesTotal,
        )
    }

    suspend fun getRecentFiles(): AppResult<List<RecentFileDto>> = safeApiCall {
        api.getAnalyticsRecentFiles()
    }
}

@Module
@dagger.hilt.InstallIn(SingletonComponent::class)
object HomeModule {
    @Provides
    @Singleton
    fun provideHomeApi(retrofit: Retrofit): HomeApi = retrofit.create(HomeApi::class.java)
}
