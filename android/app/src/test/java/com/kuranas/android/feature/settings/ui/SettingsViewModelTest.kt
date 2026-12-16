package com.kuranas.android.feature.settings.ui

import com.kuranas.android.core.network.FakeNetworkErrorTexts
import com.kuranas.android.core.network.NetworkErrorTextsRegistry
import com.kuranas.android.core.server.ChangeServerAction
import com.kuranas.android.core.server.ServerStore
import com.kuranas.android.feature.files.data.UploadDestinationStore
import com.kuranas.android.feature.settings.data.AboutDto
import com.kuranas.android.feature.settings.data.ConfigApi
import androidx.lifecycle.viewModelScope
import io.mockk.coEvery
import io.mockk.coVerify
import io.mockk.every
import io.mockk.mockk
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.awaitCancellation
import kotlinx.coroutines.cancelAndJoin
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.job
import kotlinx.coroutines.withTimeout
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.runTest
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Before
import org.junit.Test
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import java.io.IOException

@OptIn(ExperimentalCoroutinesApi::class)
class SettingsViewModelTest {

    private val api = mockk<ConfigApi>()
    private val serverStore = mockk<ServerStore>()
    private val changeServerAction = mockk<ChangeServerAction>(relaxed = true)
    private val uploadDestinationStore = mockk<UploadDestinationStore>(relaxed = true)

    private lateinit var viewModel: SettingsViewModel

    @Before
    fun setUp() {
        NetworkErrorTextsRegistry.install(FakeNetworkErrorTexts)
        Dispatchers.setMain(UnconfinedTestDispatcher())
        coEvery { api.getAbout() } coAnswers { awaitCancellation() }
        every { serverStore.serverUrl } returns flowOf("http://192.168.0.10:8000")
        every { uploadDestinationStore.alwaysSendDestination } returns flowOf(null)
    }

    @After
    fun tearDown() {
        runBlocking { viewModel.viewModelScope.coroutineContext.job.cancelAndJoin() }
        Dispatchers.resetMain()
    }

    @Test
    fun `trocar servidor delega para a acao compartilhada`() = runTest {
        viewModel = SettingsViewModel(api, serverStore, changeServerAction, uploadDestinationStore)
        viewModel.changeServer()

        coVerify(exactly = 1) { changeServerAction.changeServer() }
    }

    @Test
    fun `about falha deixa o servidor inalcancavel com a mensagem do erro`() = runTest {
        coEvery { api.getAbout() } throws IOException("sem rede")
        coEvery { api.getSettings() } throws IOException("sem rede")
        coEvery { api.getUpdateStatus() } throws IOException("sem rede")
        viewModel = SettingsViewModel(api, serverStore, changeServerAction, uploadDestinationStore)

        val loadedState = awaitLoadedState()

        assertFalse(loadedState.isServerReachable)
        assertEquals(FakeNetworkErrorTexts.NO_CONNECTION, loadedState.error)
    }

    @Test
    fun `about ok deixa o servidor alcancavel`() = runTest {
        coEvery { api.getAbout() } returns AboutDto(version = "1.0")
        coEvery { api.getSettings() } throws IOException("sem rede")
        coEvery { api.getUpdateStatus() } throws IOException("sem rede")
        viewModel = SettingsViewModel(api, serverStore, changeServerAction, uploadDestinationStore)

        assertTrue(awaitLoadedState().isServerReachable)
    }

    @Test
    fun `reconexao recarrega as configuracoes sem voltar ao estado de carregando`() = runTest {
        coEvery { api.getAbout() } throws IOException("sem rede")
        coEvery { api.getSettings() } throws IOException("sem rede")
        coEvery { api.getUpdateStatus() } throws IOException("sem rede")
        viewModel = SettingsViewModel(api, serverStore, changeServerAction, uploadDestinationStore)
        assertFalse(awaitLoadedState().isServerReachable)

        coEvery { api.getAbout() } returns AboutDto(version = "1.0")
        viewModel.refresh()

        assertFalse(viewModel.state.value.isLoading)
        val reloadedState = runBlocking { withTimeout(5_000) { viewModel.state.first { it.isServerReachable } } }
        assertTrue(reloadedState.isServerReachable)
        coVerify(exactly = 2) { api.getAbout() }
    }

    private fun awaitLoadedState(): SettingsUiState = runBlocking {
        withTimeout(5_000) { viewModel.state.first { !it.isLoading } }
    }
}
