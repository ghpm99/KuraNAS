package com.kuranas.android.feature.settings.data

import app.cash.turbine.test
import com.kuranas.android.core.network.AppResult
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Test

class AppearanceRepositoryTest {

    private class FakeAppearanceCache(initial: AppearancePreferences) : AppearanceCache {
        val stored = MutableStateFlow(initial)
        override val appearance = stored
        override suspend fun save(appearance: AppearancePreferences) {
            stored.value = appearance
        }
    }

    private val cachedAppearance = AppearancePreferences(ThemeMode.Light, AccentColor.Cyan, false)
    private val serverSettings = ServerSettingsDto(
        appearance = AppearanceSettingsDto(accentColor = "rose", reduceMotion = true, themeMode = "system"),
    )
    private val serverAppearance = AppearancePreferences(ThemeMode.System, AccentColor.Rose, true)

    private fun repositoryOf(
        cache: AppearanceCache,
        playerCache: PlayerPreferencesCache = FakePlayerPreferencesCache(),
        hasServer: Boolean = true,
        fetched: AppResult<ServerSettingsDto> = AppResult.Success(serverSettings),
    ) = AppearanceRepository(cache, playerCache, { hasServer }, { fetched })

    @Test
    fun `emits cached value first then fetched one`() = runTest {
        val repository = repositoryOf(FakeAppearanceCache(cachedAppearance))

        repository.appearance.test {
            assertEquals(cachedAppearance, awaitItem())
            repository.refresh()
            assertEquals(serverAppearance, awaitItem())
        }
    }

    @Test
    fun `network error keeps cached value`() = runTest {
        val cache = FakeAppearanceCache(cachedAppearance)
        val repository = repositoryOf(cache, fetched = AppResult.Error("Sem conexão"))

        repository.refresh()

        assertEquals(cachedAppearance, repository.appearance.first())
    }

    @Test
    fun `does not fetch when there is no server`() = runTest {
        var hasFetched = false
        val cache = FakeAppearanceCache(cachedAppearance)
        val repository = AppearanceRepository(cache, FakePlayerPreferencesCache(), { false }, {
            hasFetched = true
            AppResult.Success(serverSettings)
        })

        repository.refresh()

        assertEquals(false, hasFetched)
        assertEquals(cachedAppearance, cache.stored.value)
    }

    @Test
    fun `refresh stores the server player preferences from the same fetch`() = runTest {
        val playerCache = FakePlayerPreferencesCache()
        val settings = ServerSettingsDto(
            players = PlayerSettingsDto(
                rememberMusicQueue = false,
                rememberVideoProgress = false,
                autoplayNextVideo = false,
                imageSlideshowSeconds = 12,
            ),
        )

        repositoryOf(FakeAppearanceCache(cachedAppearance), playerCache, fetched = AppResult.Success(settings)).refresh()

        assertEquals(PlayerPreferences(false, false, false, 12), playerCache.stored.value)
    }

    @Test
    fun `network error keeps cached player preferences`() = runTest {
        val cachedPlayers = PlayerPreferences(shouldAutoplayNextVideo = false, imageSlideshowSeconds = 20)
        val playerCache = FakePlayerPreferencesCache(cachedPlayers)

        repositoryOf(FakeAppearanceCache(cachedAppearance), playerCache, fetched = AppResult.Error("Sem conexão")).refresh()

        assertEquals(cachedPlayers, playerCache.stored.value)
    }
}
