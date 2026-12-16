package com.kuranas.android.feature.video.data

import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class VideoSubtitleTrackTest {
    private val json = Json { ignoreUnknownKeys = true }

    private val backendResponse = """
        [
          {"id":7,"source":"external","label":"Movie.pt-BR","language":"pt-BR","format":"srt","is_forced":false},
          {"id":0,"source":"embedded","key":"42:3","stream_index":3,"label":"English","language":"en","format":"vtt","is_forced":true},
          {"id":0,"source":"embedded","key":"42:5","label":"sem indice","language":"fr","format":"vtt","is_forced":false},
          {"id":0,"source":"embedded","key":"42:8","stream_index":8,"label":"","language":"fr","format":"vtt","is_forced":false,"unavailable_reason":"Legenda em imagem"},
          {"id":9,"source":"other","label":"x","language":"","format":"","is_forced":false}
        ]
    """.trimIndent()

    private fun tracks() = json.decodeFromString<List<VideoSubtitleDto>>(backendResponse)
        .toSubtitleTracks(videoId = "42", serverBaseUrl = "http://nas:8000")

    @Test
    fun externalSubtitleUsesItsFileIdRoute() {
        val external = tracks().first()
        assertEquals("external:7", external.key)
        assertEquals("http://nas:8000/api/v1/video/subtitles/7/vtt", external.vttUrl)
        assertEquals("pt-BR", external.language)
    }

    @Test
    fun embeddedSubtitleUsesVideoIdAndStreamIndexRoute() {
        val embedded = tracks()[1]
        assertEquals("42:3", embedded.key)
        assertEquals("http://nas:8000/api/v1/video/subtitles/42/embedded/3/vtt", embedded.vttUrl)
        assertEquals(true, embedded.isForced)
    }

    @Test
    fun unusableEntriesAreDropped() {
        assertEquals(listOf("external:7", "42:3", "42:8"), tracks().map { it.key })
    }

    @Test
    fun imageBasedSubtitleStaysListedAsUnavailableWithServerReason() {
        val imageBased = tracks().first { it.key == "42:8" }
        assertEquals(false, imageBased.isPlayable)
        assertEquals("Legenda em imagem", imageBased.unavailableReason)
        assertEquals(true, tracks().first().isPlayable)
    }
}
