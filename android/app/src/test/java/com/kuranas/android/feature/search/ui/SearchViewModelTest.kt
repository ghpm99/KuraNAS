package com.kuranas.android.feature.search.ui

import androidx.lifecycle.SavedStateHandle
import com.kuranas.android.core.network.FakeNetworkErrorTexts
import com.kuranas.android.core.network.NetworkErrorTextsRegistry
import com.kuranas.android.core.network.PageDto
import com.kuranas.android.core.network.PaginationDto
import com.kuranas.android.feature.search.data.SearchApi
import com.kuranas.android.feature.search.data.SearchFileDto
import com.kuranas.android.feature.search.data.SearchResultsDto
import androidx.lifecycle.viewModelScope
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.mockk
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.job
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.advanceUntilIdle
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import java.io.IOException

@OptIn(ExperimentalCoroutinesApi::class)
class SearchViewModelTest {

    private val api = mockk<SearchApi>()
    private val createdViewModels = mutableListOf<SearchViewModel>()

    private fun createViewModel(savedStateHandle: SavedStateHandle = SavedStateHandle()) =
        SearchViewModel(api, savedStateHandle).also(createdViewModels::add)

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
        NetworkErrorTextsRegistry.install(FakeNetworkErrorTexts)
        coEvery { api.searchGlobal(any()) } returns SearchResultsDto()
    }

    @After
    fun tearDown() {
        runBlocking { createdViewModels.forEach { it.viewModelScope.coroutineContext.job.cancelAndJoin() } }
        Dispatchers.resetMain()
    }

    @Test
    fun `reconexao repete a busca com a consulta digitada`() = runTest {
        val viewModel = createViewModel()
        viewModel.onQueryChange("ferias")
        advanceTimeBy(500)
        awaitSettled(viewModel)

        viewModel.refresh()
        awaitSettled(viewModel)

        coVerify(exactly = 2, timeout = 5_000) { api.searchGlobal("ferias") }
        assertEquals("ferias", viewModel.state.value.query)
        assertNotNull(viewModel.state.value.results)
    }

    @Test
    fun `reconexao sem consulta nao chama a api`() = runTest {
        val viewModel = createViewModel()

        viewModel.refresh()
        advanceUntilIdle()

        coVerify(exactly = 0) { api.searchGlobal(any()) }
        assertNull(viewModel.state.value.results)
    }

    @Test
    fun `reconexao mantem os resultados visiveis enquanto repete a busca`() = runTest {
        val viewModel = createViewModel()
        viewModel.onQueryChange("ferias")
        advanceTimeBy(500)
        awaitSettled(viewModel)

        viewModel.refresh()

        assertFalse(viewModel.state.value.isLoading)
        assertNotNull(viewModel.state.value.results)
    }

    @Test
    fun `consulta salva e restaurada e a busca e repetida apos recriar o viewmodel`() = runTest {
        val savedStateHandle = SavedStateHandle(mapOf("search_query" to "ferias"))

        val restoredViewModel = createViewModel(savedStateHandle)
        awaitSettled(restoredViewModel)

        assertEquals("ferias", restoredViewModel.state.value.query)
        coVerify(exactly = 1) { api.searchGlobal("ferias") }
    }

    @Test
    fun `digitar guarda a consulta no estado salvo`() = runTest {
        val savedStateHandle = SavedStateHandle()
        val viewModel = createViewModel(savedStateHandle)

        viewModel.onQueryChange("ferias")

        assertEquals("ferias", savedStateHandle.get<String>("search_query"))
    }

    @Test
    fun `ver todos carrega a primeira pagina do grupo com a consulta atual`() = runTest {
        coEvery { api.searchFilesByKind("ferias", listOf("audio"), 1, any()) } returns pageOf(listOf(file(1), file(2)), hasNext = true)
        val viewModel = searchedViewModel("ferias")

        viewModel.expandGroup(SearchGroup.MUSIC)
        awaitGroupSettled(viewModel, SearchGroup.MUSIC)

        val musicState = viewModel.state.value.expandedGroups.getValue(SearchGroup.MUSIC)
        assertEquals(listOf("1", "2"), musicState.items.map { it.id })
        assertTrue(musicState.hasMore)
    }

    @Test
    fun `carregar mais anexa a proxima pagina com a mesma consulta`() = runTest {
        coEvery { api.searchFilesByKind("ferias", listOf("video"), 1, any()) } returns pageOf(listOf(file(1)), hasNext = true)
        coEvery { api.searchFilesByKind("ferias", listOf("video"), 2, any()) } returns pageOf(listOf(file(2)), hasNext = false)
        val viewModel = searchedViewModel("ferias")
        viewModel.expandGroup(SearchGroup.VIDEOS)
        awaitGroupSettled(viewModel, SearchGroup.VIDEOS)

        viewModel.loadMore(SearchGroup.VIDEOS)
        awaitGroupSettled(viewModel, SearchGroup.VIDEOS, expectedItems = 2)

        val videoState = viewModel.state.value.expandedGroups.getValue(SearchGroup.VIDEOS)
        assertEquals(listOf("1", "2"), videoState.items.map { it.id })
        assertFalse(videoState.hasMore)
        coVerify(exactly = 1) { api.searchFilesByKind("ferias", listOf("video"), 2, any()) }
    }

    @Test
    fun `erro ao carregar mais mantem os itens ja carregados`() = runTest {
        coEvery { api.searchFilesByKind("ferias", listOf("audio"), 1, any()) } returns pageOf(listOf(file(1)), hasNext = true)
        coEvery { api.searchFilesByKind("ferias", listOf("audio"), 2, any()) } throws IOException("sem rede")
        val viewModel = searchedViewModel("ferias")
        viewModel.expandGroup(SearchGroup.MUSIC)
        awaitGroupSettled(viewModel, SearchGroup.MUSIC)

        viewModel.loadMore(SearchGroup.MUSIC)
        runBlocking { withTimeout(5_000) { viewModel.state.first { it.expandedGroups[SearchGroup.MUSIC]?.loadMoreError != null } } }

        val musicState = viewModel.state.value.expandedGroups.getValue(SearchGroup.MUSIC)
        assertEquals(listOf("1"), musicState.items.map { it.id })
        assertNotNull(musicState.loadMoreError)
    }

    @Test
    fun `nova consulta recolhe os grupos expandidos`() = runTest {
        coEvery { api.searchFilesByKind(any(), any(), any(), any()) } returns pageOf(listOf(file(1)), hasNext = true)
        val viewModel = searchedViewModel("ferias")
        viewModel.expandGroup(SearchGroup.FILES)

        viewModel.onQueryChange("praia")

        assertTrue(viewModel.state.value.expandedGroups.isEmpty())
    }

    @Test
    fun `grupo de arquivos pede os tipos que nao sao musica nem video`() = runTest {
        coEvery { api.searchFilesByKind(any(), any(), any(), any()) } returns pageOf(emptyList(), hasNext = false)
        val viewModel = searchedViewModel("ferias")

        viewModel.expandGroup(SearchGroup.FILES)

        coVerify { api.searchFilesByKind("ferias", listOf("document", "image", "archive", "other"), 1, any()) }
    }

    private fun pageOf(files: List<SearchFileDto>, hasNext: Boolean) =
        PageDto(files, PaginationDto(page = 1, pageSize = files.size, hasNext = hasNext))

    private fun file(id: Int) = SearchFileDto(rawId = id, name = "arquivo$id", format = ".mp3")

    private fun TestScope.searchedViewModel(query: String): SearchViewModel {
        val viewModel = createViewModel()
        viewModel.onQueryChange(query)
        advanceTimeBy(500)
        awaitSettled(viewModel)
        return viewModel
    }

    private fun awaitGroupSettled(viewModel: SearchViewModel, group: SearchGroup, expectedItems: Int = 1) = runBlocking {
        withTimeout(5_000) {
            viewModel.state.first {
                val groupState = it.expandedGroups[group]
                groupState != null && !groupState.isLoading && !groupState.isLoadingMore && groupState.items.size >= expectedItems
            }
        }
    }

    private fun awaitSettled(viewModel: SearchViewModel) = runBlocking {
        withTimeout(5_000) { viewModel.state.first { !it.isLoading && it.results != null } }
    }
}
