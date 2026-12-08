package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.AppResult
import io.mockk.coEvery
import io.mockk.mockk
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.IOException

class HomeRepositoryTest {

    private val api = mockk<HomeApi>()
    private val repository = HomeRepository(api)

    @Test
    fun `recent files failure does not affect storage summary`() = runTest {
        coEvery { api.getAnalyticsStorage() } returns AnalyticsStorageStatsDto(
            storage = AnalyticsStorageDto(usedBytes = 4096),
            counts = AnalyticsCountsDto(filesTotal = 7),
        )
        coEvery { api.getAnalyticsRecentFiles() } throws IOException("offline")

        val storage = repository.getStorageSummary()
        val recentFiles = repository.getRecentFiles()

        assertEquals(AppResult.Success(StorageSummary(usedBytes = 4096, totalFiles = 7)), storage)
        assertTrue(recentFiles is AppResult.Error)
    }

    @Test
    fun `storage failure does not affect recent files`() = runTest {
        coEvery { api.getAnalyticsStorage() } throws IOException("offline")
        coEvery { api.getAnalyticsRecentFiles() } returns listOf(RecentFileDto(id = 3, name = "b.txt"))

        val storage = repository.getStorageSummary()
        val recentFiles = repository.getRecentFiles()

        assertTrue(storage is AppResult.Error)
        assertEquals(AppResult.Success(listOf(RecentFileDto(id = 3, name = "b.txt"))), recentFiles)
    }
}
