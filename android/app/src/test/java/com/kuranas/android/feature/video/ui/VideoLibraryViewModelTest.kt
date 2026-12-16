package com.kuranas.android.feature.video.ui

import androidx.lifecycle.SavedStateHandle
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.core.paging.ListPage
import com.kuranas.android.feature.files.data.FileStarStore
import com.kuranas.android.feature.files.data.FileStarToggler
import com.kuranas.android.feature.video.data.VideoItemDto
import com.kuranas.android.feature.video.data.VideoRepository
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.job
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class VideoLibraryViewModelTest {

    private val repository = mockk<VideoRepository>()
    private val dispatcher = UnconfinedTestDispatcher()
    private val createdViewModels = mutableListOf<VideoLibraryViewModel>()

    private fun createViewModel(savedStateHandle: SavedStateHandle = SavedStateHandle()) =
        VideoLibraryViewModel(repository, FileStarToggler(mockk(), FileStarStore()), savedStateHandle)
            .also(createdViewModels::add)

    @Before
    fun setUp() {
        Dispatchers.setMain(dispatcher)
    }

    @After
    fun tearDown() {
        runBlocking { createdViewModels.forEach { it.viewModelScope.coroutineContext.job.cancelAndJoin() } }
        Dispatchers.resetMain()
    }

    private fun givenPage(searchQuery: String, page: Int, hasNext: Boolean, vararg rawIds: Int) {
        coEvery { repository.getLibraryVideos(searchQuery, page) } returns
            AppResult.Success(ListPage(rawIds.map { VideoItemDto(rawId = it) }, hasNext))
    }

    @Test
    fun `initial load fills the first page`() {
        givenPage("", 1, true, 1, 2)

        val state = createViewModel().state.value

        assertFalse(state.isLoading)
        assertNull(state.error)
        assertEquals(listOf("1", "2"), state.videos.map { it.id })
        assertTrue(state.hasMore)
    }

    @Test
    fun `loadMore appends the next page without duplicates`() {
        givenPage("", 1, true, 1, 2)
        givenPage("", 2, false, 2, 3)
        val viewModel = createViewModel()

        viewModel.loadMore()

        val state = viewModel.state.value
        assertEquals(listOf("1", "2", "3"), state.videos.map { it.id })
        assertFalse(state.hasMore)
    }

    @Test
    fun `fast typing triggers a single search after the debounce and restarts at page one`() {
        givenPage("", 1, false, 1)
        givenPage("matrix", 1, false, 9)
        val viewModel = createViewModel()

        viewModel.onSearchQueryChange("m")
        dispatcher.scheduler.advanceTimeBy(200)
        viewModel.onSearchQueryChange("ma")
        dispatcher.scheduler.advanceTimeBy(200)
        viewModel.onSearchQueryChange("matrix")
        dispatcher.scheduler.advanceTimeBy(399)
        dispatcher.scheduler.runCurrent()
        coVerify(exactly = 0) { repository.getLibraryVideos("matrix", 1) }

        dispatcher.scheduler.advanceTimeBy(1)
        dispatcher.scheduler.runCurrent()

        coVerify(exactly = 1) { repository.getLibraryVideos("matrix", 1) }
        coVerify(exactly = 0) { repository.getLibraryVideos("m", any()) }
        coVerify(exactly = 0) { repository.getLibraryVideos("ma", any()) }
        assertEquals(listOf("9"), viewModel.state.value.videos.map { it.id })
        assertEquals("matrix", viewModel.state.value.searchQuery)
    }

    @Test
    fun `server error is shown as received`() {
        coEvery { repository.getLibraryVideos("", 1) } returns AppResult.Error("library unavailable")

        val state = createViewModel().state.value

        assertFalse(state.isLoading)
        assertEquals("library unavailable", state.error)
    }

    @Test
    fun `a failed next page keeps the items and retry appends the same page`() {
        givenPage("", 1, true, 1, 2)
        coEvery { repository.getLibraryVideos("", 2) } returns AppResult.Error("sem rede")
        val viewModel = createViewModel()

        viewModel.loadMore()

        assertEquals(listOf("1", "2"), viewModel.state.value.videos.map { it.id })
        assertEquals("sem rede", viewModel.state.value.loadMoreError)

        givenPage("", 2, false, 3)
        viewModel.retryLoadMore()

        assertEquals(listOf("1", "2", "3"), viewModel.state.value.videos.map { it.id })
        assertNull(viewModel.state.value.loadMoreError)
        coVerify(exactly = 2) { repository.getLibraryVideos("", 2) }
    }

    @Test
    fun `refresh reloads the first page with the current search and replaces the items`() {
        givenPage("", 1, false, 1)
        givenPage("matrix", 1, false, 9)
        val viewModel = createViewModel()
        viewModel.onSearchQueryChange("matrix")
        dispatcher.scheduler.advanceTimeBy(500)
        dispatcher.scheduler.runCurrent()
        givenPage("matrix", 1, false, 9, 10)

        viewModel.refresh()

        val state = viewModel.state.value
        assertEquals(listOf("9", "10"), state.videos.map { it.id })
        assertFalse(state.isLoading)
        coVerify(exactly = 2) { repository.getLibraryVideos("matrix", 1) }
    }

    @Test
    fun `query restored from saved state is used by the first page request`() {
        givenPage("matrix", 1, false, 9)

        val viewModel = createViewModel(SavedStateHandle(mapOf("video_library_search_query" to "matrix")))

        coVerify(exactly = 1) { repository.getLibraryVideos("matrix", 1) }
        coVerify(exactly = 0) { repository.getLibraryVideos("", any()) }
        assertEquals("matrix", viewModel.state.value.searchQuery)
        assertEquals(listOf("9"), viewModel.state.value.videos.map { it.id })
    }

    @Test
    fun `typing persists the query in the saved state`() {
        givenPage("", 1, false, 1)
        val savedStateHandle = SavedStateHandle()
        val viewModel = createViewModel(savedStateHandle)

        viewModel.onSearchQueryChange("matrix")

        assertEquals("matrix", savedStateHandle.get<String>("video_library_search_query"))
    }
}
