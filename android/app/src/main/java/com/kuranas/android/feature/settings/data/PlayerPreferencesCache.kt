package com.kuranas.android.feature.settings.data

import android.content.Context
import androidx.datastore.core.DataStore
import androidx.datastore.preferences.core.Preferences
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.intPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import dagger.hilt.android.qualifiers.ApplicationContext
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map
import javax.inject.Inject
import javax.inject.Singleton

interface PlayerPreferencesCache {
    val players: Flow<PlayerPreferences>
    suspend fun save(players: PlayerPreferences)
}

private val Context.playerPreferencesDataStore: DataStore<Preferences> by preferencesDataStore("player_prefs")

@Singleton
class DataStorePlayerPreferencesCache @Inject constructor(
    @ApplicationContext private val context: Context,
) : PlayerPreferencesCache {

    private val rememberMusicQueueKey = booleanPreferencesKey("remember_music_queue")
    private val rememberVideoProgressKey = booleanPreferencesKey("remember_video_progress")
    private val autoplayNextVideoKey = booleanPreferencesKey("autoplay_next_video")
    private val imageSlideshowSecondsKey = intPreferencesKey("image_slideshow_seconds")

    override val players: Flow<PlayerPreferences> = context.playerPreferencesDataStore.data.map { stored ->
        val defaults = PlayerPreferences()
        PlayerPreferences(
            shouldRememberMusicQueue = stored[rememberMusicQueueKey] ?: defaults.shouldRememberMusicQueue,
            shouldRememberVideoProgress = stored[rememberVideoProgressKey] ?: defaults.shouldRememberVideoProgress,
            shouldAutoplayNextVideo = stored[autoplayNextVideoKey] ?: defaults.shouldAutoplayNextVideo,
            imageSlideshowSeconds = stored[imageSlideshowSecondsKey]
                ?.takeIf { it in SUPPORTED_SLIDESHOW_SECONDS }
                ?: defaults.imageSlideshowSeconds,
        )
    }

    override suspend fun save(players: PlayerPreferences) {
        context.playerPreferencesDataStore.edit {
            it[rememberMusicQueueKey] = players.shouldRememberMusicQueue
            it[rememberVideoProgressKey] = players.shouldRememberVideoProgress
            it[autoplayNextVideoKey] = players.shouldAutoplayNextVideo
            it[imageSlideshowSecondsKey] = players.imageSlideshowSeconds
        }
    }
}
