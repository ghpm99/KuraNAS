package com.kuranas.android.feature.video.ui

import androidx.media3.common.PlaybackException
import com.kuranas.android.R
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class VideoPlaybackErrorMessageTest {
    @Test
    fun decodingFailureMapsToFormatMessage() {
        val message = describePlaybackError(PlaybackException.ERROR_CODE_DECODING_FAILED, null)
        assertEquals(R.string.video_player_error_format, message.fallbackResId)
        assertNull(message.serverMessage)
    }

    @Test
    fun connectionFailureMapsToNetworkMessage() {
        val message = describePlaybackError(PlaybackException.ERROR_CODE_IO_NETWORK_CONNECTION_FAILED, null)
        assertEquals(R.string.video_player_error_network, message.fallbackResId)
    }

    @Test
    fun unknownCodeMapsToGenericMessage() {
        val message = describePlaybackError(PlaybackException.ERROR_CODE_UNSPECIFIED, null)
        assertEquals(R.string.video_player_error_generic, message.fallbackResId)
    }

    @Test
    fun serverErrorBodyIsKeptVerbatim() {
        val body = """{"error":"Vídeo precisa de conversão"}""".toByteArray()
        val message = describePlaybackError(PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS, body)
        assertEquals("Vídeo precisa de conversão", message.serverMessage)
    }

    @Test
    fun nonJsonBodyIsIgnored() {
        val message = describePlaybackError(PlaybackException.ERROR_CODE_IO_BAD_HTTP_STATUS, "<html>".toByteArray())
        assertNull(message.serverMessage)
    }
}
