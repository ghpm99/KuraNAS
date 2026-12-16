package com.kuranas.android.feature.video.ui

import com.kuranas.android.feature.video.data.VideoSubtitleTrack

/**
 * Devolve a chave da faixa a ligar para a preferência lembrada: a primeira faixa não forçada do
 * mesmo idioma. Sem idioma lembrado (legenda desligada) ou sem faixa equivalente, devolve null.
 */
fun pickSubtitleKeyForLanguage(tracks: List<VideoSubtitleTrack>, rememberedLanguage: String?): String? {
    if (rememberedLanguage.isNullOrBlank()) return null
    return tracks.firstOrNull { track ->
        track.isPlayable && !track.isForced && track.language.equals(rememberedLanguage, ignoreCase = true)
    }?.key
}
