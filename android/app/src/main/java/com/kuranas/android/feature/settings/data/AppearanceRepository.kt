package com.kuranas.android.feature.settings.data

import com.kuranas.android.core.network.AppResult
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.distinctUntilChanged

class AppearanceRepository(
    private val cache: AppearanceCache,
    private val playerCache: PlayerPreferencesCache,
    private val hasServer: suspend () -> Boolean,
    private val fetchSettings: suspend () -> AppResult<ServerSettingsDto>,
) {

    val appearance: Flow<AppearancePreferences> = cache.appearance.distinctUntilChanged()

    suspend fun refresh() {
        if (!hasServer()) return
        val fetched = fetchSettings() as? AppResult.Success ?: return
        cache.save(fetched.data.appearance.toAppearancePreferences())
        playerCache.save(fetched.data.players.toPlayerPreferences())
    }
}
