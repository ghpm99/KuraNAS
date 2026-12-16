package com.kuranas.android.feature.video.ui

import androidx.annotation.StringRes
import androidx.media3.common.PlaybackException
import com.kuranas.android.R
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive

data class VideoPlaybackErrorMessage(
    val serverMessage: String?,
    @param:StringRes val fallbackResId: Int,
)

/**
 * Descreve uma falha de reprodução: a mensagem do servidor, quando a resposta HTTP trouxe uma
 * (`{"error": "..."}`), e o recurso traduzido que cobre o código de erro do player.
 */
fun describePlaybackError(errorCode: Int, responseBody: ByteArray?): VideoPlaybackErrorMessage =
    VideoPlaybackErrorMessage(
        serverMessage = responseBody?.let(::serverMessageFrom),
        fallbackResId = fallbackResIdFor(errorCode),
    )

private fun fallbackResIdFor(errorCode: Int): Int = when (errorCode) {
    PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED,
    PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT,
    PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS,
    -> R.string.video_player_error_network

    PlaybackException.ERROR_CODE_DECODER_INIT_FAILED,
    PlaybackException.ERROR_CODE_DECODER_QUERY_FAILED,
    PlaybackException.ERROR_CODE_DECODING_FAILED,
    PlaybackException.ERROR_CODE_DECODING_FORMAT_EXCEEDS_CAPABILITIES,
    PlaybackException.ERROR_CODE_DECODING_FORMAT_UNSUPPORTED,
    PlaybackException.ERROR_CODE_PARSING_CONTAINER_UNSUPPORTED,
    -> R.string.video_player_error_format

    else -> R.string.video_player_error_generic
}

private fun serverMessageFrom(responseBody: ByteArray): String? = runCatching {
    Json.parseToJsonElement(responseBody.decodeToString()).jsonObject["error"]?.jsonPrimitive?.content
}.getOrNull()?.takeIf { it.isNotBlank() }
