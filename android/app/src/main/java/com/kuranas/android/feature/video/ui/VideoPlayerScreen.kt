package com.kuranas.android.feature.video.ui

import android.content.Context
import android.content.res.Configuration
import android.view.ViewGroup
import androidx.activity.compose.BackHandler
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.material.icons.filled.SkipNext
import androidx.compose.material.icons.filled.SkipPrevious
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.annotation.OptIn
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.media3.common.C
import androidx.media3.common.PlaybackException
import androidx.media3.common.Player
import androidx.media3.common.Tracks
import androidx.media3.common.util.UnstableApi
import androidx.media3.datasource.HttpDataSource
import androidx.media3.exoplayer.DefaultRenderersFactory
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.ui.PlayerView
import kotlinx.coroutines.launch
import com.kuranas.android.R
import com.kuranas.android.feature.files.ui.FileStarButton
import com.kuranas.android.feature.files.ui.FileStarErrorHost
import com.kuranas.android.feature.video.data.VideoSubtitleTrack

@Composable
fun VideoPlayerScreen(
    videoId: String,
    playlistId: Int? = null,
    onNavigateBack: () -> Unit,
    viewModel: VideoPlayerViewModel = hiltViewModel(),
) {
    val context = LocalContext.current
    val scope = rememberCoroutineScope()
    val player = remember { playerFallingBackToSoftwareDecoder(context) }
    val absoluteTimePlayer = remember(player) {
        AbsoluteTimePlayer(
            player = player,
            timelineProvider = { viewModel.convertedTimeline },
            onAbsoluteSeek = { targetMs ->
                scope.launch {
                    viewModel.reopenStreamAt(targetMs)?.let { reopened ->
                        player.startPlaying(reopened, viewModel.subtitleTracks.value)
                    }
                }
            },
        )
    }
    var playbackError by remember { mutableStateOf<VideoPlaybackErrorMessage?>(null) }
    var isPlaying by remember { mutableStateOf(false) }
    var playerView by remember { mutableStateOf<PlayerView?>(null) }
    val isInPictureInPicture = rememberIsInPictureInPictureMode()
    PictureInPictureAutoEnter(isPlaying)

    DisposableEffect(player) {
        val listener = object : Player.Listener {
            override fun onPlayerError(error: PlaybackException) {
                val rejection = error.cause as? HttpDataSource.InvalidResponseCodeException
                scope.launch {
                    val fallback = viewModel.fallbackStart(error.errorCode, player.currentPosition)
                    if (fallback == null) {
                        playbackError = describePlaybackError(error.errorCode, rejection?.responseBody)
                        return@launch
                    }
                    playbackError = null
                    player.startPlaying(fallback, viewModel.subtitleTracks.value)
                }
            }

            override fun onIsPlayingChanged(isPlayingNow: Boolean) {
                isPlaying = isPlayingNow
            }

            override fun onTracksChanged(tracks: Tracks) {
                player.selectSubtitle(viewModel.selectedSubtitleKey.value)
            }

            override fun onPlaybackStateChanged(playbackState: Int) {
                if (playbackState == Player.STATE_ENDED) viewModel.onPlaybackEnded()
            }

            override fun onPlayWhenReadyChanged(playWhenReady: Boolean, reason: Int) {
                if (!playWhenReady) viewModel.reportProgressNow(player.toPlayerProgress().copy(isPlaying = false))
            }
        }
        player.addListener(listener)
        viewModel.startProgressReporting { player.toPlayerProgress() }
        onDispose {
            viewModel.stopProgressReporting()
            viewModel.reportProgressNow(player.toPlayerProgress().copy(isPlaying = false))
            player.removeListener(listener)
            player.release()
        }
    }

    LaunchedEffect(videoId, playlistId) {
        playbackError = null
        val start = viewModel.openVideo(videoId, playlistId)
        player.startPlaying(start, viewModel.subtitleTracks.value)
    }

    val isLandscape = LocalConfiguration.current.orientation == Configuration.ORIENTATION_LANDSCAPE
    var hasExitedFullscreen by remember { mutableStateOf(false) }
    LaunchedEffect(isLandscape) { hasExitedFullscreen = false }
    val isFullscreen = isFullscreenActive(isLandscape, hasExitedFullscreen)
    ImmersiveSystemBars(isImmersive = isFullscreen)
    BackHandler(enabled = isFullscreen) { hasExitedFullscreen = true }

    val navigationAvailability by viewModel.navigationAvailability.collectAsState()
    val navigationError by viewModel.navigationError.collectAsState()
    val currentVideoId by viewModel.currentVideoId.collectAsState()
    val starredById by viewModel.stars.starredById.collectAsState()
    val subtitleTracks by viewModel.subtitleTracks.collectAsState()
    val selectedSubtitleKey by viewModel.selectedSubtitleKey.collectAsState()

    LaunchedEffect(selectedSubtitleKey) { player.selectSubtitle(selectedSubtitleKey) }

    LaunchedEffect(viewModel) {
        viewModel.mediaChanges.collect { start ->
            playbackError = null
            player.startPlaying(start, viewModel.subtitleTracks.value)
        }
    }

    FileStarErrorHost(viewModel.stars) {
        Box(modifier = Modifier.fillMaxSize()) {
            AndroidView(
                factory = { ctx ->
                    PlayerView(ctx).apply {
                        playerView = this
                        this.player = absoluteTimePlayer
                        layoutParams = ViewGroup.LayoutParams(
                            ViewGroup.LayoutParams.MATCH_PARENT,
                            ViewGroup.LayoutParams.MATCH_PARENT,
                        )
                    }
                },
                modifier = Modifier.fillMaxSize(),
            )
            if (!isInPictureInPicture) {
                VideoGestureLayer(
                    onTap = { playerView?.let { view -> if (view.isControllerFullyVisible) view.hideController() else view.showController() } },
                    onSeekRequested = { deltaMs ->
                        scope.launch { seekPlayer(player, viewModel, deltaMs) }
                    },
                )
            }
            playbackError?.let { message ->
                Text(
                    text = message.serverMessage ?: stringResource(message.fallbackResId),
                    modifier = Modifier.align(Alignment.Center).padding(24.dp),
                )
            }
            navigationError?.let { message ->
                Text(
                    text = message,
                    modifier = Modifier.align(Alignment.BottomCenter).padding(24.dp),
                )
            }
            if (!isInPictureInPicture) Row(
                modifier = Modifier.align(Alignment.TopStart).padding(16.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                IconButton(onClick = onNavigateBack) {
                    Icon(Icons.AutoMirrored.Filled.ArrowBack, contentDescription = stringResource(R.string.action_back))
                }
                IconButton(onClick = viewModel::goToPrevious, enabled = navigationAvailability.canGoPrevious) {
                    Icon(Icons.Filled.SkipPrevious, contentDescription = stringResource(R.string.video_previous))
                }
                IconButton(onClick = viewModel::goToNext, enabled = navigationAvailability.canGoNext) {
                    Icon(Icons.Filled.SkipNext, contentDescription = stringResource(R.string.video_next))
                }
                if (subtitleTracks.isNotEmpty()) {
                    VideoSubtitleMenu(
                        tracks = subtitleTracks,
                        selectedKey = selectedSubtitleKey,
                        onSelect = viewModel::selectSubtitle,
                    )
                }
                currentVideoId?.let { playingVideoId ->
                    FileStarButton(
                        isStarred = starredById[playingVideoId] ?: false,
                        onToggleStar = { viewModel.stars.toggle(playingVideoId, isStarredFallback = false) },
                    )
                }
            }
        }
    }
}

private suspend fun seekPlayer(player: Player, viewModel: VideoPlayerViewModel, deltaMs: Long) {
    val currentAbsoluteMs = viewModel.streamOffsetMs + player.currentPosition
    val durationMs = if (viewModel.isStreamSeekable) player.duration else viewModel.videoDurationMs ?: C.TIME_UNSET
    val targetMs = clampSeekPositionMs(currentAbsoluteMs, deltaMs, durationMs)
    val reopened = viewModel.reopenStreamAt(targetMs)
    if (reopened == null) player.seekTo(targetMs) else player.startPlaying(reopened, viewModel.subtitleTracks.value)
}

private fun Player.startPlaying(start: VideoPlayerStart, subtitleTracks: List<VideoSubtitleTrack>) {
    setMediaItem(buildVideoMediaItem(start.streamUrl, subtitleTracks), start.startPositionMs)
    prepare()
    play()
}

private fun Player.toPlayerProgress() = PlayerProgress(
    positionMs = currentPosition,
    durationMs = duration,
    isPlaying = isPlaying,
)

@OptIn(UnstableApi::class)
private fun playerFallingBackToSoftwareDecoder(context: Context): ExoPlayer {
    val renderersFactory = DefaultRenderersFactory(context).setEnableDecoderFallback(true)
    return ExoPlayer.Builder(context, renderersFactory).build()
}
