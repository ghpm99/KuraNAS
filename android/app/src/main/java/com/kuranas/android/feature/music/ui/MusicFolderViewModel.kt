package com.kuranas.android.feature.music.ui

import com.kuranas.android.feature.files.ui.FileStarState
import com.kuranas.android.core.paging.PagedListState
import com.kuranas.android.core.paging.PagedListLoader
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import com.kuranas.android.feature.music.data.MusicRepository
import com.kuranas.android.feature.music.data.TrackDto
import com.kuranas.android.feature.files.data.FileStarToggler
import com.kuranas.android.feature.music.playback.PlayerConnection
import dagger.hilt.android.lifecycle.HiltViewModel
import kotlinx.coroutines.flow.StateFlow
import javax.inject.Inject

@HiltViewModel
class MusicFolderViewModel @Inject constructor(
    private val repository: MusicRepository,
    private val player: PlayerConnection,
    starToggler: FileStarToggler,
) : ViewModel() {

    val stars = FileStarState(viewModelScope, starToggler)

    private val tracksLoader = PagedListLoader<TrackDto>(viewModelScope) { it.id }
    val state: StateFlow<PagedListState<TrackDto>> = tracksLoader.state

    fun load(key: String) = tracksLoader.load { page -> repository.getTracksByFolder(key, page) }

    fun refresh() = tracksLoader.refresh()

    fun loadMore() = tracksLoader.loadMore()

    fun retryLoadMore() = tracksLoader.retryLoadMore()

    fun play(track: TrackDto) = player.play(track, state.value.items)
}
