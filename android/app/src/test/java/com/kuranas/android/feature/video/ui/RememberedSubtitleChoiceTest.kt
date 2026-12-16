package com.kuranas.android.feature.video.ui

import com.kuranas.android.feature.video.data.VideoSubtitleTrack
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class RememberedSubtitleChoiceTest {
    private fun track(key: String, language: String, isForced: Boolean = false) =
        VideoSubtitleTrack(key, label = key, language = language, isForced = isForced, vttUrl = "")

    private val tracks = listOf(track("a", "en", isForced = true), track("b", "en"), track("c", "pt-BR"))

    @Test
    fun picksFirstNonForcedTrackOfRememberedLanguage() {
        assertEquals("b", pickSubtitleKeyForLanguage(tracks, "EN"))
    }

    @Test
    fun noRememberedLanguageMeansSubtitlesOff() {
        assertNull(pickSubtitleKeyForLanguage(tracks, null))
        assertNull(pickSubtitleKeyForLanguage(tracks, ""))
    }

    @Test
    fun missingLanguageMeansSubtitlesOff() {
        assertNull(pickSubtitleKeyForLanguage(tracks, "fr"))
    }

    @Test
    fun unavailableTrackIsNeverPickedForRememberedLanguage() {
        val imageBased = VideoSubtitleTrack("img", label = "img", language = "fr", isForced = false, vttUrl = "", unavailableReason = "imagem")
        assertNull(pickSubtitleKeyForLanguage(listOf(imageBased), "fr"))
    }
}
