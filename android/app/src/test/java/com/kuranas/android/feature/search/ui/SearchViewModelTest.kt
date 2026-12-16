package com.kuranas.android.feature.search.ui

import androidx.lifecycle.SavedStateHandle
import com.kuranas.android.feature.search.data.SearchApi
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
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class SearchViewModelTest {

    private val api = mockk<SearchApi>()
    private val createdViewModels = mutableListOf<SearchViewModel>()

    private fun createViewModel(savedStateHandle: SavedStateHandle = SavedStateHandle()) =
        SearchViewModel(api, savedStateHandle).also(createdViewModels::add)

    @Before
    fun setUp() {
        Dispatchers.setMain(UnconfinedTestDispatcher())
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

    private fun awaitSettled(viewModel: SearchViewModel) = runBlocking {
        withTimeout(5_000) { viewModel.state.first { !it.isLoading && it.results != null } }
    }
}
