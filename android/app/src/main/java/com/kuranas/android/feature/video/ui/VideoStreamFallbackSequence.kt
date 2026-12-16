package com.kuranas.android.feature.video.ui

import androidx.media3.common.PlaybackException
import com.kuranas.android.feature.video.data.VideoStreamKind

fun isFormatFailureCode(errorCode: Int): Boolean = errorCode in FORMAT_FAILURE_CODES

private val FORMAT_FAILURE_CODES = setOf(
    PlaybackException.ERROR_CODE_DECODER_INIT_FAILED,
    PlaybackException.ERROR_CODE_DECODER_QUERY_FAILED,
    PlaybackException.ERROR_CODE_DECODING_FAILED,
    PlaybackException.ERROR_CODE_DECODING_FORMAT_EXCEEDS_CAPABILITIES,
    PlaybackException.ERROR_CODE_DECODING_FORMAT_UNSUPPORTED,
    PlaybackException.ERROR_CODE_PARSING_CONTAINER_UNSUPPORTED,
    PlaybackException.ERROR_CODE_PARSING_CONTAINER_MALFORMED,
)

/**
 * Sequência de tentativas de um vídeo: original, depois remux, depois transcode.
 * [advanceAfterFailure] devolve o próximo tipo de stream a tentar, ou null quando as
 * alternativas acabaram ou a falha não é de formato.
 */
class VideoStreamFallbackSequence {
    var currentKind: VideoStreamKind = VideoStreamKind.Direct
        private set

    fun reset() {
        currentKind = VideoStreamKind.Direct
    }

    fun advanceAfterFailure(errorCode: Int): VideoStreamKind? {
        val nextKind = when (currentKind) {
            VideoStreamKind.Direct -> VideoStreamKind.Remux.takeIf { isFormatFailureCode(errorCode) }
            VideoStreamKind.Remux -> VideoStreamKind.Transcode.takeIf { isFormatFailureCode(errorCode) || isRejectedByServer(errorCode) }
            VideoStreamKind.Transcode -> null
        } ?: return null
        currentKind = nextKind
        return nextKind
    }

    private fun isRejectedByServer(errorCode: Int): Boolean = errorCode == PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS
}
