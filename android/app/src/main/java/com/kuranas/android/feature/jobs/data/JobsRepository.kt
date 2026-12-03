package com.kuranas.android.feature.jobs.data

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

class JobsRepository @Inject constructor(private val api: JobsApi) {

    suspend fun getJobs(page: Int): AppResult<ListPage<JobDto>> = safeApiCall {
        api.listJobs(page, JOBS_PAGE_SIZE).toListPage()
    }

    suspend fun getJob(jobId: Int): AppResult<JobDto> = safeApiCall { api.getJobById(jobId) }

    suspend fun getJobSteps(jobId: Int): AppResult<List<JobStepDto>> = safeApiCall { api.getJobSteps(jobId) }

    suspend fun cancelJob(jobId: Int): AppResult<Unit> = safeApiCall { api.cancelJob(jobId) }

    private companion object {
        const val JOBS_PAGE_SIZE = 20
    }
}

@Module
@InstallIn(SingletonComponent::class)
object JobsModule {
    @Provides
    @Singleton
    fun provideJobsApi(retrofit: Retrofit): JobsApi = retrofit.create(JobsApi::class.java)
}
