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

private fun fallbackResIdFor(errorCode: Int): Int = when {
    isFormatFailureCode(errorCode) -> R.string.video_player_error_format
    errorCode in NETWORK_FAILURE_CODES -> R.string.video_player_error_network
    else -> R.string.video_player_error_generic
}

private val NETWORK_FAILURE_CODES = setOf(
    PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED,
    PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_TIMEOUT,
    PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS,
)

private fun serverMessageFrom(responseBody: ByteArray): String? = runCatching {
    Json.parseToJsonElement(responseBody.decodeToString()).jsonObject["error"]?.jsonPrimitive?.content
}.getOrNull()?.takeIf { it.isNotBlank() }
