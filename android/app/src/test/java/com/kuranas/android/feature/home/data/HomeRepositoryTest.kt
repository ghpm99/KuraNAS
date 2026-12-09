package com.kuranas.android.feature.home.data

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.server.ServerStore
import com.kuranas.android.core.network.PageDto
import com.kuranas.android.feature.files.data.FileItemDto
import com.kuranas.android.feature.images.data.ImageLibraryItemDto
import com.kuranas.android.feature.images.data.ImageLibraryPageDto
import com.kuranas.android.feature.music.data.TrackDto
import com.kuranas.android.feature.video.data.VideoItemDto
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.IOException

class HomeRepositoryTest {

    private val api = mockk<HomeApi>()
    private val serverStore = mockk<ServerStore>().also { store ->
        every { store.serverUrl } returns flowOf("http://nas:8000")
    }
    private val repository = HomeRepository(api, serverStore)

    @Test
    fun `recent files failure does not affect storage summary`() = runTest {
        coEvery { api.getAnalyticsStorage() } returns AnalyticsStorageStatsDto(
            storage = AnalyticsStorageDto(usedBytes = 4096, totalBytes = 16384, freeBytes = 12288),
            counts = AnalyticsCountsDto(filesTotal = 7),
        )
        coEvery { api.getAnalyticsRecentFiles() } throws IOException("offline")

        val storage = repository.getStorageSummary()
        val recentFiles = repository.getRecentFiles()

        assertEquals(AppResult.Success(StorageSummary(usedBytes = 4096, totalBytes = 16384, freeBytes = 12288, totalFiles = 7)), storage)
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

    @Test
    fun `continue watching drops items without video and requests four`() = runTest {
        coEvery { api.getContinueWatching(4) } returns listOf(
            ContinueWatchingItemDto(video = null),
            ContinueWatchingItemDto(
                video = VideoItemDto(rawId = 9, name = "ep.mkv", parentPath = "/series"),
                positionSeconds = 30.0,
                durationSeconds = 120.0,
            ),
        )

        val entries = (repository.getContinueWatching() as AppResult.Success).data

        coVerify { api.getContinueWatching(4) }
        assertEquals(1, entries.size)
        assertEquals(9, entries.first().videoId)
        assertEquals(0.25f, entries.first().progressFraction, 0.0001f)
        assertEquals(null, entries.first().seriesName)
        assertEquals("http://nas:8000/api/v1/files/video-thumbnail/9?width=400&height=225", entries.first().thumbnailUrl)
    }

    @Test
    fun `continue watching failure is reported as error`() = runTest {
        coEvery { api.getContinueWatching(4) } throws IOException("offline")

        assertTrue(repository.getContinueWatching() is AppResult.Error)
    }

    @Test
    fun `recently played drops plays without track and requests first page of six`() = runTest {
        val track = TrackDto(id = 4, name = "song.mp3")
        coEvery { api.getRecentPlays(1, 6) } returns PageDto(
            items = listOf(RecentPlayDto(track = null), RecentPlayDto(track = track, playCount = 2)),
        )

        val tracks = repository.getRecentlyPlayedTracks()

        coVerify { api.getRecentPlays(1, 6) }
        assertEquals(AppResult.Success(listOf(track)), tracks)
    }

    @Test
    fun `recently played failure is reported as error`() = runTest {
        coEvery { api.getRecentPlays(1, 6) } throws IOException("offline")

        assertTrue(repository.getRecentlyPlayedTracks() is AppResult.Error)
    }

    @Test
    fun `recent photos request newest six, drop items without id and build thumbnail url`() = runTest {
        coEvery { api.getRecentPhotos("added_at", "desc", 6) } returns ImageLibraryPageDto(
            items = listOf(
                ImageLibraryItemDto(fileId = 0, name = "ghost.jpg"),
                ImageLibraryItemDto(fileId = 12, name = "beach.jpg"),
            ),
        )

        val photos = repository.getRecentPhotos()

        coVerify { api.getRecentPhotos("added_at", "desc", 6) }
        assertEquals(
            AppResult.Success(
                listOf(RecentPhoto(12, "beach.jpg", "http://nas:8000/api/v1/files/thumbnail/12?width=480&height=360")),
            ),
            photos,
        )
    }

    @Test
    fun `recent photos failure is reported as error`() = runTest {
        coEvery { api.getRecentPhotos("added_at", "desc", 6) } throws IOException("offline")

        assertTrue(repository.getRecentPhotos() is AppResult.Error)
    }

    @Test
    fun `recently starred requests first page of six sorted by starred at`() = runTest {
        coEvery { api.getRecentlyStarred(1, 6, "starred_at") } returns PageDto(
            items = listOf(FileItemDto(rawId = 4, name = "fav.txt")),
        )

        val favorites = (repository.getRecentlyStarred() as AppResult.Success).data

        coVerify { api.getRecentlyStarred(1, 6, "starred_at") }
        assertEquals(listOf(4), favorites.map { file -> file.rawId })
    }

    @Test
    fun `recently starred failure is reported as error`() = runTest {
        coEvery { api.getRecentlyStarred(1, 6, "starred_at") } throws IOException("offline")

        assertTrue(repository.getRecentlyStarred() is AppResult.Error)
    }

    @Test
    fun `indexing health maps the health endpoint`() = runTest {
        coEvery { api.getAnalyticsHealth() } returns AnalyticsHealthDto(
            status = "scanning",
            lastScanAt = "2026-12-01T10:00:00Z",
            indexedFiles = 120,
            errorsLast24h = 3,
        )

        val health = repository.getIndexingHealth()

        assertEquals(
            AppResult.Success(IndexingHealth(status = "scanning", indexedFiles = 120, errorsLast24h = 3, lastScanAt = "2026-12-01T10:00:00Z")),
            health,
        )
    }

    @Test
    fun `indexing health failure is reported as error`() = runTest {
        coEvery { api.getAnalyticsHealth() } throws IOException("offline")

        assertTrue(repository.getIndexingHealth() is AppResult.Error)
    }

    @Test
    fun `backup summary maps the backup status endpoint`() = runTest {
        coEvery { api.getBackupStatus() } returns BackupStatusDto(
            enabled = true,
            hasRun = true,
            status = "failed",
            endedAt = "2026-12-01T10:00:00Z",
            lastError = "disk full",
            jobId = 42,
        )

        val backup = repository.getBackupSummary()

        assertEquals(
            AppResult.Success(
                BackupSummary(isEnabled = true, hasRun = true, status = "failed", lastError = "disk full", endedAt = "2026-12-01T10:00:00Z", jobId = 42),
            ),
            backup,
        )
    }

    @Test
    fun `backup summary failure is reported as error`() = runTest {
        coEvery { api.getBackupStatus() } throws IOException("offline")

        assertTrue(repository.getBackupSummary() is AppResult.Error)
    }

    @Test
    fun `active jobs maps the active count endpoint`() = runTest {
        coEvery { api.getActiveJobsCount() } returns ActiveJobsCountDto(queued = 1, running = 2, total = 3)

        assertEquals(AppResult.Success(ActiveJobs(queued = 1, running = 2, total = 3)), repository.getActiveJobs())
    }

    @Test
    fun `active jobs failure is reported as error`() = runTest {
        coEvery { api.getActiveJobsCount() } throws IOException("offline")

        assertTrue(repository.getActiveJobs() is AppResult.Error)
    }
}
