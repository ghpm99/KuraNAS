package com.kuranas.android.feature.music.playback

enum class FallbackDecision { RETRY_CONVERTED, SHOW_ERROR }

/**
 * Decide o que fazer quando a faixa falha: a primeira falha pede o stream convertido do
 * servidor; falhar de novo no convertido (ou depois de já ter tentado) mostra o erro.
 * Uma reprodução bem-sucedida zera a tentativa da faixa.
 */
class StreamFallbackPolicy {
    private val convertedTrackIds = mutableSetOf<Int>()

    fun onPlaybackError(trackId: Int): FallbackDecision =
        if (convertedTrackIds.add(trackId)) FallbackDecision.RETRY_CONVERTED else FallbackDecision.SHOW_ERROR

    fun isConvertedAttempt(trackId: Int): Boolean = trackId in convertedTrackIds

    fun onPlaybackSucceeded(trackId: Int) {
        convertedTrackIds.remove(trackId)
    }
}
