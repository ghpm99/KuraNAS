package com.kuranas.android.feature.video.ui

import androidx.media3.common.C
import androidx.media3.common.ForwardingPlayer
import androidx.media3.common.Player

/**
 * Player entregue ao PlayerView que mostra posição e duração absolutas do vídeo original quando o
 * stream é convertido, e transforma qualquer seek em [onAbsoluteSeek], já que o stream convertido
 * não aceita seek e precisa ser reaberto no novo ponto. Sem [timelineProvider] ativo, repassa tudo
 * ao player original.
 */
class AbsoluteTimePlayer(
    player: Player,
    private val timelineProvider: () -> ConvertedStreamTimeline?,
    private val onAbsoluteSeek: (Long) -> Unit,
) : ForwardingPlayer(player) {

    override fun getCurrentPosition(): Long = absolute(super.getCurrentPosition())

    override fun getContentPosition(): Long = absolute(super.getContentPosition())

    override fun getBufferedPosition(): Long = absolute(super.getBufferedPosition())

    override fun getContentBufferedPosition(): Long = absolute(super.getContentBufferedPosition())

    override fun getDuration(): Long = videoDurationOr(super.getDuration())

    override fun getContentDuration(): Long = videoDurationOr(super.getContentDuration())

    override fun isCurrentMediaItemSeekable(): Boolean =
        timelineProvider() != null || super.isCurrentMediaItemSeekable()

    override fun getAvailableCommands(): Player.Commands {
        val originalCommands = super.getAvailableCommands()
        if (timelineProvider() == null) return originalCommands
        return originalCommands.buildUpon().addAll(*SEEK_COMMANDS).build()
    }

    override fun isCommandAvailable(command: Int): Boolean {
        if (timelineProvider() != null && command in SEEK_COMMANDS) return true
        return super.isCommandAvailable(command)
    }

    override fun seekTo(positionMs: Long) = seekOrDelegate(positionMs) { super.seekTo(positionMs) }

    override fun seekTo(mediaItemIndex: Int, positionMs: Long) =
        seekOrDelegate(positionMs) { super.seekTo(mediaItemIndex, positionMs) }

    override fun seekToDefaultPosition() = seekOrDelegate(0L) { super.seekToDefaultPosition() }

    override fun seekToDefaultPosition(mediaItemIndex: Int) =
        seekOrDelegate(0L) { super.seekToDefaultPosition(mediaItemIndex) }

    override fun seekBack() = seekOrDelegate(currentPosition - seekBackIncrement) { super.seekBack() }

    override fun seekForward() = seekOrDelegate(currentPosition + seekForwardIncrement) { super.seekForward() }

    private fun absolute(streamPositionMs: Long): Long {
        val timeline = timelineProvider() ?: return streamPositionMs
        return timeline.toAbsolutePositionMs(streamPositionMs)
    }

    private fun videoDurationOr(streamDurationMs: Long): Long {
        val timeline = timelineProvider() ?: return streamDurationMs
        return timeline.videoDurationMs ?: C.TIME_UNSET
    }

    private fun seekOrDelegate(absoluteTargetMs: Long, delegateSeek: () -> Unit) {
        val timeline = timelineProvider()
        if (timeline == null) {
            delegateSeek()
            return
        }
        onAbsoluteSeek(timeline.clampToVideo(absoluteTargetMs))
    }

    private companion object {
        val SEEK_COMMANDS = intArrayOf(
            Player.COMMAND_SEEK_IN_CURRENT_MEDIA_ITEM,
            Player.COMMAND_SEEK_TO_DEFAULT_POSITION,
            Player.COMMAND_SEEK_BACK,
            Player.COMMAND_SEEK_FORWARD,
        )
    }
}
