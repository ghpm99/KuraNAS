package com.kuranas.android.feature.video.data

data class VideoSubtitleTrack(
    val key: String,
    val label: String,
    val language: String,
    val isForced: Boolean,
    val vttUrl: String,
    val unavailableReason: String? = null,
) {
    val isPlayable: Boolean get() = unavailableReason == null
}

private const val SOURCE_EXTERNAL = "external"
private const val SOURCE_EMBEDDED = "embedded"

/**
 * Converte a lista do servidor em faixas tocáveis. Legenda externa vira
 * `/video/subtitles/{id}/vtt`; embutida vira `/video/subtitles/{videoId}/embedded/{stream_index}/vtt`.
 * Faixas que o servidor marca com `unavailable_reason` (legenda em imagem) seguem na lista, sem
 * poder ser tocadas, com o motivo já traduzido. Itens de origem desconhecida ou embutidos sem `stream_index` são descartados.
 */
fun List<VideoSubtitleDto>.toSubtitleTracks(videoId: String, serverBaseUrl: String): List<VideoSubtitleTrack> {
    val subtitlesRoot = "$serverBaseUrl/api/v1/video/subtitles"
    return mapNotNull { subtitle ->
        val (key, vttUrl) = when (subtitle.source) {
            SOURCE_EXTERNAL -> "$SOURCE_EXTERNAL:${subtitle.id}" to "$subtitlesRoot/${subtitle.id}/vtt"
            SOURCE_EMBEDDED -> {
                val streamIndex = subtitle.streamIndex ?: return@mapNotNull null
                subtitle.key to "$subtitlesRoot/$videoId/embedded/$streamIndex/vtt"
            }
            else -> return@mapNotNull null
        }
        VideoSubtitleTrack(
            key = key,
            label = subtitle.label,
            language = subtitle.language,
            isForced = subtitle.isForced,
            vttUrl = vttUrl,
            unavailableReason = subtitle.unavailableReason.ifBlank { null },
        )
    }
}
