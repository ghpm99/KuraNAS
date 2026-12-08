package com.kuranas.android.feature.music.playback

import androidx.media3.common.Player
import com.kuranas.android.feature.music.data.UpdatePlayerStateRequest
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.collectLatest
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch

const val PLAYER_STATE_HEARTBEAT_MS = 30_000L

/**
 * Informa ao servidor o estado do player de música: na hora em que começa ou pausa a
 * reprodução e a cada [PLAYER_STATE_HEARTBEAT_MS] enquanto toca. Falhas de envio são ignoradas.
 */
class PlayerStateReporter(
    private val nowPlaying: StateFlow<NowPlayingState>,
    private val sendPlayerState: suspend (UpdatePlayerStateRequest) -> Unit,
    private val scope: CoroutineScope,
) {
    private var hasReportedPlaying = false

    fun start() {
        scope.launch {
            nowPlaying.map { it.isPlaying }.distinctUntilChanged().collectLatest { isPlaying ->
                if (isPlaying) reportWhilePlaying() else reportPauseIfWasPlaying()
            }
        }
    }

    private suspend fun reportWhilePlaying() {
        while (true) {
            report()
            hasReportedPlaying = true
            delay(PLAYER_STATE_HEARTBEAT_MS)
        }
    }

    private suspend fun reportPauseIfWasPlaying() {
        if (!hasReportedPlaying) return
        hasReportedPlaying = false
        report()
    }

    private suspend fun report() {
        val current = nowPlaying.value
        val track = current.currentTrack ?: return
        val request = UpdatePlayerStateRequest(
            currentFileId = track.id,
            currentPosition = current.positionMs / 1000.0,
            shuffle = current.shuffle,
            repeatMode = current.repeatMode.toBackendRepeatMode(),
            isPlaying = current.isPlaying,
        )
        try {
            sendPlayerState(request)
        } catch (cancellation: CancellationException) {
            throw cancellation
        } catch (failure: Exception) {
            return
        }
    }

    private fun Int.toBackendRepeatMode(): String = when (this) {
        Player.REPEAT_MODE_ALL -> "all"
        Player.REPEAT_MODE_ONE -> "one"
        else -> "none"
    }
}
