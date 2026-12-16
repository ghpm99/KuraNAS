package com.kuranas.android.feature.video.ui

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.core.network.AppResult
import com.kuranas.android.feature.files.data.FileStarToggler
import com.kuranas.android.feature.files.ui.FileStarState
import com.kuranas.android.feature.settings.data.PlayerPreferencesCache
import com.kuranas.android.feature.video.data.PlaybackSessionDto
import com.kuranas.android.feature.video.data.VideoRepository
import com.kuranas.android.feature.video.data.VideoStreamKind
import com.kuranas.android.feature.video.data.VideoSubtitleTrack
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.Job
import kotlinx.coroutines.NonCancellable
import kotlinx.coroutines.channels.Channel
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.flow.receiveAsFlow
import kotlinx.coroutines.launch
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import javax.inject.Inject

data class VideoPlayerStart(val streamUrl: String, val startPositionMs: Long)

data class PlayerProgress(val positionMs: Long, val durationMs: Long, val isPlaying: Boolean)

data class VideoNavigationAvailability(val canGoPrevious: Boolean = false, val canGoNext: Boolean = false)

@HiltViewModel
class VideoPlayerViewModel @Inject constructor(
    private val repository: VideoRepository,
    private val playerPreferencesCache: PlayerPreferencesCache,
    starToggler: FileStarToggler,
) : ViewModel() {
    val stars = FileStarState(viewModelScope, starToggler)

    private val currentVideoIdState = MutableStateFlow<String?>(null)
    val currentVideoId: StateFlow<String?> = currentVideoIdState.asStateFlow()
    private var currentPlaylistId: Int? = null
    private var progressReportingJob: Job? = null
    private var progressReader: (() -> PlayerProgress)? = null
    private var playlistVideoIds: List<String> = emptyList()
    private val streamFallback = VideoStreamFallbackSequence()

    var streamOffsetMs: Long = 0L
        private set

    var videoDurationMs: Long? = null
        private set

    val convertedTimeline: ConvertedStreamTimeline?
        get() = if (isStreamSeekable) null else ConvertedStreamTimeline(streamOffsetMs, videoDurationMs)

    private val navigationAvailabilityState = MutableStateFlow(VideoNavigationAvailability())
    val navigationAvailability: StateFlow<VideoNavigationAvailability> = navigationAvailabilityState.asStateFlow()

    private val navigationErrorState = MutableStateFlow<String?>(null)
    val navigationError: StateFlow<String?> = navigationErrorState.asStateFlow()

    private val subtitleTracksState = MutableStateFlow<List<VideoSubtitleTrack>>(emptyList())
    val subtitleTracks: StateFlow<List<VideoSubtitleTrack>> = subtitleTracksState.asStateFlow()

    private val selectedSubtitleKeyState = MutableStateFlow<String?>(null)
    val selectedSubtitleKey: StateFlow<String?> = selectedSubtitleKeyState.asStateFlow()
    private var rememberedSubtitleLanguage: String? = null

    private val mediaChangeChannel = Channel<VideoPlayerStart>(Channel.BUFFERED)
    val mediaChanges = mediaChangeChannel.receiveAsFlow()

    fun getThumbnailUrl(videoId: String): String = runBlocking { repository.thumbnailUrl(videoId) }

    suspend fun openVideo(videoId: String, playlistId: Int? = null): VideoPlayerStart {
        currentVideoIdState.value = videoId
        currentPlaylistId = null
        playlistVideoIds = emptyList()
        navigationErrorState.value = null
        resetStreamFallback()
        loadSubtitles(videoId)
        val streamUrl = repository.streamUrl(videoId)
        val session = startPlaybackSession(videoId, playlistId)
        if (session == null) {
            refreshNavigationAvailability()
            return VideoPlayerStart(streamUrl, startPositionMs = 0L)
        }
        applySession(session)
        return VideoPlayerStart(streamUrl, savedPositionMs(session))
    }

    /**
     * Pede o mesmo vídeo no próximo formato da sequência (remux, depois transcode), retomando na
     * posição atual ([positionInStreamMs] dentro do stream, somada ao deslocamento do stream).
     * Devolve null quando não há mais alternativa para [errorCode].
     */
    suspend fun fallbackStart(errorCode: Int, positionInStreamMs: Long): VideoPlayerStart? {
        val videoId = currentVideoIdState.value ?: return null
        val nextKind = streamFallback.advanceAfterFailure(errorCode) ?: return null
        if (videoDurationMs == null) videoDurationMs = repository.getVideoDurationMs(videoId)
        val absolutePositionMs = streamOffsetMs + positionInStreamMs.coerceAtLeast(0L)
        streamOffsetMs = absolutePositionMs
        val streamUrl = repository.reencodedStreamUrl(videoId, nextKind, millisToSeconds(absolutePositionMs))
        return VideoPlayerStart(streamUrl, startPositionMs = 0L)
    }

    fun selectSubtitle(subtitleKey: String?) {
        selectedSubtitleKeyState.value = subtitleKey
        rememberedSubtitleLanguage = subtitleTracksState.value.firstOrNull { it.key == subtitleKey }?.language
    }

    private suspend fun loadSubtitles(videoId: String) {
        val tracks = (repository.getSubtitleTracks(videoId) as? AppResult.Success)?.data.orEmpty()
        subtitleTracksState.value = tracks
        selectedSubtitleKeyState.value = pickSubtitleKeyForLanguage(tracks, rememberedSubtitleLanguage)
    }

    val isStreamSeekable: Boolean get() = streamFallback.currentKind == VideoStreamKind.Direct

    /**
     * Streams de remux e transcode não aceitam seek no player; o salto reabre o stream a partir de
     * [absolutePositionMs]. Devolve null quando o stream atual é seekable e o player basta.
     */
    suspend fun reopenStreamAt(absolutePositionMs: Long): VideoPlayerStart? {
        val videoId = currentVideoIdState.value ?: return null
        if (isStreamSeekable) return null
        streamOffsetMs = absolutePositionMs
        val streamUrl = repository.reencodedStreamUrl(videoId, streamFallback.currentKind, millisToSeconds(absolutePositionMs))
        return VideoPlayerStart(streamUrl, startPositionMs = 0L)
    }

    private fun resetStreamFallback() {
        streamFallback.reset()
        streamOffsetMs = 0L
        videoDurationMs = null
    }

    private suspend fun startPlaybackSession(videoId: String, playlistId: Int?): PlaybackSessionDto? {
        if (playlistId != null) {
            val playlistSession = (repository.startPlayback(videoId, playlistId) as? AppResult.Success)?.data
            if (playlistSession != null) return playlistSession
        }
        return (repository.startPlayback(videoId) as? AppResult.Success)?.data
    }

    fun goToNext() = navigate { repository.nextVideo() }

    fun goToPrevious() = navigate { repository.previousVideo() }

    private fun navigate(requestShift: suspend () -> AppResult<PlaybackSessionDto>) {
        viewModelScope.launch {
            navigationErrorState.value = null
            progressReader?.let { readProgress -> sendProgress(readProgress().copy(isPlaying = false)) }
            val previousVideoId = currentVideoIdState.value
            when (val shift = requestShift()) {
                is AppResult.Error -> navigationErrorState.value = shift.message
                is AppResult.Success -> {
                    applySession(shift.data)
                    if (currentVideoIdState.value == previousVideoId) return@launch
                    val destinationId = currentVideoIdState.value ?: return@launch
                    resetStreamFallback()
                    loadSubtitles(destinationId)
                    mediaChangeChannel.send(
                        VideoPlayerStart(
                            streamUrl = repository.streamUrl(destinationId),
                            startPositionMs = savedPositionMs(shift.data),
                        ),
                    )
                }
            }
        }
    }

    private suspend fun savedPositionMs(session: PlaybackSessionDto): Long {
        if (!playerPreferencesCache.players.first().shouldRememberVideoProgress) return 0L
        return secondsToMillis(session.playbackState.currentTime)
    }

    fun onPlaybackEnded() {
        viewModelScope.launch {
            if (!playerPreferencesCache.players.first().shouldAutoplayNextVideo) return@launch
            if (!navigationAvailabilityState.value.canGoNext) return@launch
            goToNext()
        }
    }

    private fun applySession(session: PlaybackSessionDto) {
        currentPlaylistId = session.playbackState.playlistId
        session.playbackState.videoId?.let { currentVideoIdState.value = it.toString() }
        playlistVideoIds = session.playlist.items.map { it.video.id }
        refreshNavigationAvailability()
    }

    private fun refreshNavigationAvailability() {
        val currentIndex = playlistVideoIds.indexOf(currentVideoIdState.value)
        navigationAvailabilityState.value = VideoNavigationAvailability(
            canGoPrevious = currentIndex > 0,
            canGoNext = currentIndex >= 0 && currentIndex < playlistVideoIds.lastIndex,
        )
    }

    fun startProgressReporting(readProgress: () -> PlayerProgress) {
        progressReader = readProgress
        progressReportingJob?.cancel()
        progressReportingJob = viewModelScope.launch {
            while (true) {
                delay(PROGRESS_REPORT_INTERVAL_MS)
                val progress = readProgress()
                if (progress.isPlaying) sendProgress(progress)
            }
        }
    }

    fun stopProgressReporting() {
        progressReportingJob?.cancel()
        progressReportingJob = null
        progressReader = null
    }

    fun reportProgressNow(progress: PlayerProgress) {
        viewModelScope.launch { sendProgress(progress) }
    }

    private suspend fun sendProgress(progress: PlayerProgress) {
        val videoId = currentVideoIdState.value ?: return
        withContext(NonCancellable) {
            repository.updatePlaybackState(
                videoId = videoId,
                playlistId = currentPlaylistId,
                currentTimeSeconds = millisToSeconds(streamOffsetMs + progress.positionMs),
                durationSeconds = progress.durationMs.takeIf { it > 0 }?.let(::millisToSeconds),
                isPaused = !progress.isPlaying,
            )
        }
    }

    private fun secondsToMillis(seconds: Double): Long = (seconds * MILLIS_PER_SECOND).toLong().coerceAtLeast(0L)

    private fun millisToSeconds(millis: Long): Double = millis / MILLIS_PER_SECOND

    companion object {
        const val PROGRESS_REPORT_INTERVAL_MS = 5_000L
        private const val MILLIS_PER_SECOND = 1000.0
    }
}
