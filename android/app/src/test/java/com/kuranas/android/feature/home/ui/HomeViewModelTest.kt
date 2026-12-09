package com.kuranas.android.feature.home.ui

import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.home.data.ContinueWatchingEntry
import com.kuranas.android.feature.home.data.HomeRepository
import com.kuranas.android.feature.home.data.RecentFileDto
import com.kuranas.android.feature.home.data.StorageSummary
import io.mockk.coEvery
import io.mockk.coVerify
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
    private val storageSummary = StorageSummary(usedBytes = 2048, totalFiles = 12)
    private val recentFiles = listOf(RecentFileDto(id = 1, name = "a.txt"))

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
        Dispatchers.setMain(UnconfinedTestDispatcher())
    }

    @After
    fun tearDown() {
        Dispatchers.resetMain()
    }

    private fun createViewModel() = HomeViewModel(repository)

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
}
