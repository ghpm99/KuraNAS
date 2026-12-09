package com.kuranas.android.feature.home.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.files.data.FileItemDto
import com.kuranas.android.feature.home.data.ActiveJobs
import com.kuranas.android.feature.home.data.BackupSummary
import com.kuranas.android.feature.home.data.ContinueWatchingEntry
import com.kuranas.android.feature.home.data.IndexingHealth
import com.kuranas.android.feature.home.data.HomeRepository
import com.kuranas.android.feature.home.data.RecentFileDto
import com.kuranas.android.feature.home.data.RecentPhoto
import com.kuranas.android.feature.home.data.StorageSummary
import io.mockk.coEvery
import com.kuranas.android.feature.music.data.TrackDto
import com.kuranas.android.feature.music.playback.NowPlayingState
import com.kuranas.android.feature.music.playback.PlayerConnection
import io.mockk.coVerify
import io.mockk.every
import io.mockk.verify
import kotlinx.coroutines.flow.MutableStateFlow
import io.mockk.mockk
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class HomeViewModelTest {

    private val repository = mockk<HomeRepository>()
    private val player = mockk<PlayerConnection>(relaxed = true)
    private val playerState = MutableStateFlow(NowPlayingState())
    private val recentlyPlayed = listOf(TrackDto(id = 1, name = "a.mp3"), TrackDto(id = 2, name = "b.mp3"))
    private val storageSummary = StorageSummary(usedBytes = 2048, totalBytes = 8192, freeBytes = 6144, totalFiles = 12)
    private val indexingHealth = IndexingHealth(status = "ok", indexedFiles = 10, errorsLast24h = 0, lastScanAt = null)
    private val backupSummary = BackupSummary(isEnabled = true, hasRun = true, status = "completed", lastError = null, endedAt = null)
    private val activeJobs = ActiveJobs(queued = 1, running = 2, total = 3)
    private val recentFiles = listOf(RecentFileDto(id = 1, name = "a.txt"))

    private val favorites = listOf(FileItemDto(rawId = 2, name = "fav.txt"))

    private val recentPhotos = listOf(RecentPhoto(id = 8, name = "p.jpg", thumbnailUrl = "http://nas/p"))

    private val continueWatching = listOf(
        ContinueWatchingEntry(
            videoId = 5,
            fileName = "ep.mkv",
            parentPath = "/series",
            seriesName = "Show",
            season = 1,
            episode = 2,
            progressFraction = 0.5f,
            thumbnailUrl = "http://nas/thumb",
        ),
    )

    @Before
    fun setUp() {
        coEvery { repository.getContinueWatching() } returns AppResult.Success(continueWatching)
        every { player.state } returns playerState
        coEvery { repository.getIndexingHealth() } returns AppResult.Success(indexingHealth)
        coEvery { repository.getBackupSummary() } returns AppResult.Success(backupSummary)
        coEvery { repository.getActiveJobs() } returns AppResult.Success(activeJobs)
        coEvery { repository.getRecentPhotos() } returns AppResult.Success(recentPhotos)
        coEvery { repository.getRecentlyStarred() } returns AppResult.Success(favorites)
        coEvery { repository.getRecentlyPlayedTracks() } returns AppResult.Success(recentlyPlayed)
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun createViewModel() = HomeViewModel(repository, player)

    @Test
    fun `storage failure does not affect loaded recent files`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Error("storage down")
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)

        val state = createViewModel().state.value

        assertEquals(HomeBlockState.Failed("storage down"), state.storage)
        assertEquals(HomeBlockState.Loaded(recentFiles), state.recentFiles)
    }

    @Test
    fun `recent files failure does not affect loaded storage`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Error("recent down")

        val state = createViewModel().state.value

        assertEquals(HomeBlockState.Loaded(storageSummary), state.storage)
        assertEquals(HomeBlockState.Failed("recent down"), state.recentFiles)
    }

    @Test
    fun `retrying storage reloads only the storage block`() {
        coEvery { repository.getStorageSummary() } returnsMany listOf(
            AppResult.Error("storage down"),
            AppResult.Success(storageSummary),
        )
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        viewModel.retryStorage()

        assertEquals(HomeBlockState.Loaded(storageSummary), viewModel.state.value.storage)
        coVerify(exactly = 2) { repository.getStorageSummary() }
        coVerify(exactly = 1) { repository.getRecentFiles() }
    }

    @Test
    fun `retrying recent files reloads only the recent files block`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returnsMany listOf(
            AppResult.Error("recent down"),
            AppResult.Success(recentFiles),
        )
        val viewModel = createViewModel()

        viewModel.retryRecentFiles()

        assertEquals(HomeBlockState.Loaded(recentFiles), viewModel.state.value.recentFiles)
        coVerify(exactly = 1) { repository.getStorageSummary() }
        coVerify(exactly = 2) { repository.getRecentFiles() }
    }

    @Test
    fun `failed refresh keeps content already on screen`() {
        coEvery { repository.getStorageSummary() } returnsMany listOf(
            AppResult.Success(storageSummary),
            AppResult.Error("storage down"),
        )
        coEvery { repository.getRecentFiles() } returnsMany listOf(
            AppResult.Success(recentFiles),
            AppResult.Error("recent down"),
        )
        val viewModel = createViewModel()

        viewModel.refresh()

        val state = viewModel.state.value
        assertEquals(HomeBlockState.Loaded(storageSummary), state.storage)
        assertEquals(HomeBlockState.Loaded(recentFiles), state.recentFiles)
        assertFalse(viewModel.isRefreshing.value)
    }

    @Test
    fun `continue watching failure does not affect other blocks`() {
        coEvery { repository.getContinueWatching() } returns AppResult.Error("continue down")
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)

        val state = createViewModel().state.value

        assertEquals(HomeBlockState.Failed("continue down"), state.continueWatching)
        assertEquals(HomeBlockState.Loaded(storageSummary), state.storage)
        assertEquals(HomeBlockState.Loaded(recentFiles), state.recentFiles)
    }

    @Test
    fun `retrying continue watching reloads only that block`() {
        coEvery { repository.getContinueWatching() } returnsMany listOf(
            AppResult.Error("continue down"),
            AppResult.Success(continueWatching),
        )
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        viewModel.retryContinueWatching()

        assertEquals(HomeBlockState.Loaded(continueWatching), viewModel.state.value.continueWatching)
        coVerify(exactly = 2) { repository.getContinueWatching() }
        coVerify(exactly = 1) { repository.getStorageSummary() }
        coVerify(exactly = 1) { repository.getRecentFiles() }
    }

    @Test
    fun `recently played failure does not affect other blocks and retry reloads only it`() {
        coEvery { repository.getRecentlyPlayedTracks() } returnsMany listOf(
            AppResult.Error("plays down"),
            AppResult.Success(recentlyPlayed),
        )
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        assertEquals(HomeBlockState.Failed("plays down"), viewModel.state.value.continueListening)
        assertEquals(HomeBlockState.Loaded(storageSummary), viewModel.state.value.storage)
        assertEquals(HomeBlockState.Loaded(continueWatching), viewModel.state.value.continueWatching)

        viewModel.retryContinueListening()

        assertEquals(HomeBlockState.Loaded(recentlyPlayed), viewModel.state.value.continueListening)
        coVerify(exactly = 2) { repository.getRecentlyPlayedTracks() }
        coVerify(exactly = 1) { repository.getStorageSummary() }
        coVerify(exactly = 1) { repository.getContinueWatching() }
    }

    @Test
    fun `current track skips recently played request`() {
        playerState.value = NowPlayingState(currentTrack = recentlyPlayed.first(), queue = recentlyPlayed)
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        viewModel.refresh()

        coVerify(exactly = 0) { repository.getRecentlyPlayedTracks() }
    }

    @Test
    fun `playing a recently played track queues all of them at its index`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        viewModel.playRecentlyPlayed(recentlyPlayed, 1)

        verify { player.playContext(recentlyPlayed, 1) }
    }

    @Test
    fun `toggling the current track toggles the player`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)

        createViewModel().toggleCurrentTrack()

        verify { player.togglePlayPause() }
    }

    @Test
    fun `recent photos failure does not affect other blocks and retry reloads only it`() {
        coEvery { repository.getRecentPhotos() } returnsMany listOf(
            AppResult.Error("photos down"),
            AppResult.Success(recentPhotos),
        )
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        assertEquals(HomeBlockState.Failed("photos down"), viewModel.state.value.recentPhotos)
        assertEquals(HomeBlockState.Loaded(storageSummary), viewModel.state.value.storage)
        assertEquals(HomeBlockState.Loaded(continueWatching), viewModel.state.value.continueWatching)

        viewModel.retryRecentPhotos()

        assertEquals(HomeBlockState.Loaded(recentPhotos), viewModel.state.value.recentPhotos)
        coVerify(exactly = 2) { repository.getRecentPhotos() }
        coVerify(exactly = 1) { repository.getStorageSummary() }
        coVerify(exactly = 1) { repository.getContinueWatching() }
    }

    @Test
    fun `favorites failure does not affect other blocks and retry reloads only it`() {
        coEvery { repository.getRecentlyStarred() } returnsMany listOf(
            AppResult.Error("favorites down"),
            AppResult.Success(favorites),
        )
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        val viewModel = createViewModel()

        assertEquals(HomeBlockState.Failed("favorites down"), viewModel.state.value.favorites)
        assertEquals(HomeBlockState.Loaded(storageSummary), viewModel.state.value.storage)
        assertEquals(HomeBlockState.Loaded(recentPhotos), viewModel.state.value.recentPhotos)

        viewModel.retryFavorites()

        assertEquals(HomeBlockState.Loaded(favorites), viewModel.state.value.favorites)
        coVerify(exactly = 2) { repository.getRecentlyStarred() }
        coVerify(exactly = 1) { repository.getStorageSummary() }
        coVerify(exactly = 1) { repository.getRecentPhotos() }
    }

    @Test
    fun `backup failure does not affect storage indexing or active jobs`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        coEvery { repository.getBackupSummary() } returns AppResult.Error("backup down")

        val state = createViewModel().state.value

        assertEquals(HomeBlockState.Failed("backup down"), state.backup)
        assertEquals(HomeBlockState.Loaded(storageSummary), state.storage)
        assertEquals(HomeBlockState.Loaded(indexingHealth), state.indexing)
        assertEquals(HomeBlockState.Loaded(activeJobs), state.activeJobs)
    }

    @Test
    fun `retrying backup reloads only the backup part`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        coEvery { repository.getBackupSummary() } returnsMany listOf(
            AppResult.Error("backup down"),
            AppResult.Success(backupSummary),
        )
        val viewModel = createViewModel()

        viewModel.retryBackup()

        assertEquals(HomeBlockState.Loaded(backupSummary), viewModel.state.value.backup)
        coVerify(exactly = 2) { repository.getBackupSummary() }
        coVerify(exactly = 1) { repository.getIndexingHealth() }
        coVerify(exactly = 1) { repository.getActiveJobs() }
        coVerify(exactly = 1) { repository.getStorageSummary() }
    }

    @Test
    fun `retrying indexing and active jobs reloads only the respective part`() {
        coEvery { repository.getStorageSummary() } returns AppResult.Success(storageSummary)
        coEvery { repository.getRecentFiles() } returns AppResult.Success(recentFiles)
        coEvery { repository.getIndexingHealth() } returnsMany listOf(
            AppResult.Error("health down"),
            AppResult.Success(indexingHealth),
        )
        coEvery { repository.getActiveJobs() } returnsMany listOf(
            AppResult.Error("jobs down"),
            AppResult.Success(activeJobs),
        )
        val viewModel = createViewModel()

        viewModel.retryIndexing()
        viewModel.retryActiveJobs()

        assertEquals(HomeBlockState.Loaded(indexingHealth), viewModel.state.value.indexing)
        assertEquals(HomeBlockState.Loaded(activeJobs), viewModel.state.value.activeJobs)
        coVerify(exactly = 2) { repository.getIndexingHealth() }
        coVerify(exactly = 2) { repository.getActiveJobs() }
        coVerify(exactly = 1) { repository.getBackupSummary() }
    }
}
