package com.kuranas.android.feature.music.playback

import androidx.media3.common.Player
import com.kuranas.android.feature.music.data.TrackDto
import com.kuranas.android.feature.music.data.UpdatePlayerStateRequest
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.StandardTestDispatcher
import kotlinx.coroutines.test.TestScope
import kotlinx.coroutines.test.advanceTimeBy
import kotlinx.coroutines.test.runCurrent
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.encodeToString
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class PlayerStateReporterTest {

    private val track = TrackDto(id = 42)
    private val nowPlaying = MutableStateFlow(NowPlayingState())
    private val sentRequests = mutableListOf<UpdatePlayerStateRequest>()
    private var shouldFailSending = false

    private fun TestScope.startReporter() {
        PlayerStateReporter(
            nowPlaying = nowPlaying,
            sendPlayerState = { request ->
                sentRequests += request
                if (shouldFailSending) throw IllegalStateException("offline")
            },
            scope = backgroundScope,
        ).start()
        runCurrent()
    }

    @Test
    fun `does not report at startup with nothing playing`() = runTest {
        startReporter()
        advanceTimeBy(PLAYER_STATE_HEARTBEAT_MS * 3)
        assertTrue(sentRequests.isEmpty())
    }

    @Test
    fun `reports immediately on play with mapped fields`() = runTest {
        startReporter()
        nowPlaying.value = NowPlayingState(
            currentTrack = track,
            isPlaying = true,
            positionMs = 12_500L,
            shuffle = true,
            repeatMode = Player.REPEAT_MODE_ONE,
        )
        runCurrent()

        assertEquals(
            listOf(
                UpdatePlayerStateRequest(
                    currentFileId = 42,
                    currentPosition = 12.5,
                    shuffle = true,
                    repeatMode = "one",
                    isPlaying = true,
                ),
            ),
            sentRequests,
        )
    }

    @Test
    fun `reports on pause with is playing false`() = runTest {
        startReporter()
        nowPlaying.value = NowPlayingState(currentTrack = track, isPlaying = true, repeatMode = Player.REPEAT_MODE_ALL)
        runCurrent()
        nowPlaying.value = nowPlaying.value.copy(isPlaying = false, positionMs = 3_000L)
        runCurrent()

        assertEquals(2, sentRequests.size)
        assertEquals(false, sentRequests.last().isPlaying)
        assertEquals(3.0, sentRequests.last().currentPosition, 0.0)
        assertEquals("all", sentRequests.last().repeatMode)
    }

    @Test
    fun `heartbeats every 30 seconds while playing and stops after pause`() = runTest {
        startReporter()
        nowPlaying.value = NowPlayingState(currentTrack = track, isPlaying = true)
        runCurrent()
        advanceTimeBy(PLAYER_STATE_HEARTBEAT_MS * 2 + 1)
        assertEquals(3, sentRequests.size)

        nowPlaying.value = nowPlaying.value.copy(isPlaying = false)
        runCurrent()
        val countAfterPause = sentRequests.size
        advanceTimeBy(PLAYER_STATE_HEARTBEAT_MS * 4)
        assertEquals(countAfterPause, sentRequests.size)
        assertEquals(4, countAfterPause)
    }

    @Test
    fun `does not report without a loaded track`() = runTest {
        startReporter()
        nowPlaying.value = NowPlayingState(isPlaying = true)
        runCurrent()
        assertTrue(sentRequests.isEmpty())
    }

    @Test
    fun `send failure does not break the reporter`() = runTest {
        shouldFailSending = true
        startReporter()
        nowPlaying.value = NowPlayingState(currentTrack = track, isPlaying = true)
        runCurrent()
        advanceTimeBy(PLAYER_STATE_HEARTBEAT_MS + 1)
        assertEquals(2, sentRequests.size)

        shouldFailSending = false
        nowPlaying.value = nowPlaying.value.copy(isPlaying = false)
        runCurrent()
        assertEquals(3, sentRequests.size)
    }

    @Test
    fun `request serializes is_playing`() {
        val json = Json { encodeDefaults = true }.encodeToString(UpdatePlayerStateRequest(isPlaying = true))
        assertTrue(json, json.contains("\"is_playing\":true"))
    }
}
