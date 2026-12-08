package com.kuranas.android.feature.settings.data

import kotlinx.coroutines.flow.MutableStateFlow

class FakePlayerPreferencesCache(initial: PlayerPreferences = PlayerPreferences()) : PlayerPreferencesCache {
    val stored = MutableStateFlow(initial)
    override val players = stored
    override suspend fun save(players: PlayerPreferences) {
        stored.value = players
    }
}
