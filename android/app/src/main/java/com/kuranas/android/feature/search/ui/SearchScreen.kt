package com.kuranas.android.feature.search.ui

import androidx.compose.material.icons.automirrored.filled.ArrowBack
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListScope
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.AudioFile
import androidx.compose.material.icons.filled.Folder
import androidx.compose.material.icons.filled.Image
import androidx.compose.material.icons.filled.InsertDriveFile
import androidx.compose.material.icons.filled.Search
import androidx.compose.material.icons.filled.VideoFile
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.TextField
import androidx.compose.material3.TextFieldDefaults
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import com.kuranas.android.R
import com.kuranas.android.core.paging.PagedListState
import com.kuranas.android.core.ui.ReconnectionRefresh
import com.kuranas.android.core.ui.components.GlassLevel
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.core.ui.components.glass
import com.kuranas.android.feature.search.data.SearchFileDto

@Composable
fun SearchScreen(
    onNavigateBack: () -> Unit,
    onOpenFile: (String) -> Unit,
    onPlayAudio: (String) -> Unit,
    onPlayVideo: (String) -> Unit,
    viewModel: SearchViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    ReconnectionRefresh(viewModel::refresh)

    Column(modifier = Modifier.fillMaxSize().padding(horizontal = 16.dp)) {
        KNHeader(title = stringResource(R.string.nav_search), leadingIcon = Icons.AutoMirrored.Filled.ArrowBack, onLeadingClick = onNavigateBack)
        TextField(
            value = state.query,
            onValueChange = viewModel::onQueryChange,
            placeholder = { Text(stringResource(R.string.search_placeholder)) },
            leadingIcon = { Icon(Icons.Default.Search, contentDescription = null) },
            singleLine = true,
            colors = TextFieldDefaults.colors(
                focusedContainerColor = Color.Transparent,
                unfocusedContainerColor = Color.Transparent,
            ),
            modifier = Modifier.fillMaxWidth().glass(GlassLevel.Light, radius = 16.dp),
        )

        when {
            state.isLoading -> LoadingView()
            state.results != null -> {
                val results = state.results!!
                LazyColumn(contentPadding = PaddingValues(vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    searchGroup(SearchGroup.FILES, R.string.nav_files, results.files, state, viewModel) { file ->
                        when {
                            file.mimeType.startsWith("audio/") -> onPlayAudio(file.id)
                            file.mimeType.startsWith("video/") -> onPlayVideo(file.id)
                            else -> onOpenFile(file.id)
                        }
                    }
                    searchGroup(SearchGroup.MUSIC, R.string.nav_music, results.music, state, viewModel) { file -> onPlayAudio(file.id) }
                    searchGroup(SearchGroup.VIDEOS, R.string.nav_videos, results.videos, state, viewModel) { file -> onPlayVideo(file.id) }
                    if (results.total == 0) {
                        item { Text(stringResource(R.string.search_no_results, state.query), style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(top = 16.dp)) }
                    }
                }
            }
        }
    }
}

private fun LazyListScope.searchGroup(
    group: SearchGroup,
    titleRes: Int,
    previewItems: List<SearchFileDto>,
    state: SearchUiState,
    viewModel: SearchViewModel,
    onItemClick: (SearchFileDto) -> Unit,
) {
    val expanded = state.expandedGroups[group]
    val visibleItems = if (expanded != null && !expanded.isLoading && expanded.error == null) expanded.items else previewItems
    if (visibleItems.isEmpty() && expanded == null) return

    item(key = "title-${group.name}") {
        Text(stringResource(titleRes), style = MaterialTheme.typography.labelMedium, modifier = Modifier.padding(top = 8.dp))
    }
    items(visibleItems, key = { "${group.name}-${it.id}" }) { file ->
        SearchResultItem(file = file, onClick = { onItemClick(file) })
    }
    item(key = "footer-${group.name}") {
        SearchGroupFooter(
            isExpanded = expanded != null,
            groupState = expanded,
            onSeeAll = { viewModel.expandGroup(group) },
            onRetryGroup = { viewModel.retryGroup(group) },
            onLoadMore = { viewModel.loadMore(group) },
            onRetryLoadMore = { viewModel.retryLoadMore(group) },
        )
    }
}

@Composable
private fun SearchGroupFooter(
    isExpanded: Boolean,
    groupState: PagedListState<SearchFileDto>?,
    onSeeAll: () -> Unit,
    onRetryGroup: () -> Unit,
    onLoadMore: () -> Unit,
    onRetryLoadMore: () -> Unit,
) {
    when {
        !isExpanded -> TextButton(onClick = onSeeAll) { Text(stringResource(R.string.search_group_see_all)) }
        groupState == null -> Unit
        groupState.isLoading || groupState.isLoadingMore -> LoadingView()
        groupState.error != null -> TextButton(onClick = onRetryGroup) { Text(groupState.error) }
        groupState.loadMoreError != null -> TextButton(onClick = onRetryLoadMore) { Text(stringResource(R.string.search_group_retry_load_more)) }
        groupState.hasMore -> TextButton(onClick = onLoadMore) { Text(stringResource(R.string.search_group_load_more)) }
    }
}

@Composable
private fun SearchResultItem(file: SearchFileDto, onClick: () -> Unit) {
    val icon = when {
        file.isDir -> Icons.Default.Folder
        file.mimeType.startsWith("image/") -> Icons.Default.Image
        file.mimeType.startsWith("video/") -> Icons.Default.VideoFile
        file.mimeType.startsWith("audio/") -> Icons.Default.AudioFile
        else -> Icons.Default.InsertDriveFile
    }
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .glass(GlassLevel.Flat, radius = 12.dp)
            .clickable(onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icon, contentDescription = null, modifier = Modifier.size(20.dp), tint = MaterialTheme.colorScheme.primary)
        Column {
            Text(file.name, style = MaterialTheme.typography.bodyMedium, maxLines = 1)
            Text(file.path, style = MaterialTheme.typography.bodySmall, maxLines = 1)
        }
    }
}
