package com.kuranas.android.feature.settings.data

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import javax.inject.Inject
import javax.inject.Singleton

interface AppearanceCache {
    val appearance: Flow<AppearancePreferences>
    suspend fun save(appearance: AppearancePreferences)
}

private val Context.appearanceDataStore: DataStore<Preferences> by preferencesDataStore("appearance_prefs")

@Singleton
class DataStoreAppearanceCache @Inject constructor(
    @ApplicationContext private val context: Context,
) : AppearanceCache {

    private val themeModeKey = stringPreferencesKey("theme_mode")
    private val accentColorKey = stringPreferencesKey("accent_color")
    private val reduceMotionKey = booleanPreferencesKey("reduce_motion")

    override val appearance: Flow<AppearancePreferences> = context.appearanceDataStore.data.map { stored ->
        AppearancePreferences(
            themeMode = ThemeMode.fromWireValue(stored[themeModeKey]),
            accentColor = AccentColor.fromWireValue(stored[accentColorKey]),
            shouldReduceMotion = stored[reduceMotionKey] ?: false,
        )
    }

    override suspend fun save(appearance: AppearancePreferences) {
        context.appearanceDataStore.edit {
            it[themeModeKey] = appearance.themeMode.wireValue
            it[accentColorKey] = appearance.accentColor.wireValue
            it[reduceMotionKey] = appearance.shouldReduceMotion
        }
    }
}
