package com.kuranas.android.feature.settings.data

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class PlayerPreferencesTest {

    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `missing fields map to the server defaults`() {
        val dto = json.decodeFromString<ServerSettingsDto>("{}")

        assertEquals(PlayerPreferences(true, true, true, 4), dto.players.toPlayerPreferences())
    }

    @Test
    fun `explicit values are preserved`() {
        val dto = PlayerSettingsDto(
            rememberMusicQueue = false,
            rememberVideoProgress = false,
            autoplayNextVideo = false,
            imageSlideshowSeconds = 20,
        )

        assertEquals(PlayerPreferences(false, false, false, 20), dto.toPlayerPreferences())
    }

    @Test
    fun `unsupported slideshow seconds fall back to the default`() {
        assertEquals(4, PlayerSettingsDto(imageSlideshowSeconds = 7).toPlayerPreferences().imageSlideshowSeconds)
        assertEquals(4, PlayerSettingsDto(imageSlideshowSeconds = 0).toPlayerPreferences().imageSlideshowSeconds)
    }

    @Test
    fun `supported slideshow seconds are kept`() {
        listOf(4, 8, 12, 20).forEach { seconds ->
            assertEquals(seconds, PlayerSettingsDto(imageSlideshowSeconds = seconds).toPlayerPreferences().imageSlideshowSeconds)
        }
    }
}
