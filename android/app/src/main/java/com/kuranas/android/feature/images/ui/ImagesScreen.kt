package com.kuranas.android.feature.images.ui

import com.kuranas.android.core.ui.ReconnectionRefresh
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Star
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.wrapContentSize
import androidx.compose.foundation.lazy.grid.GridCells
import androidx.compose.foundation.lazy.grid.GridItemSpan
import androidx.compose.foundation.lazy.grid.LazyVerticalGrid
import androidx.compose.foundation.lazy.grid.items
import androidx.compose.foundation.lazy.grid.rememberLazyGridState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.pulltorefresh.PullToRefreshBox
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.unit.dp
import androidx.hilt.navigation.compose.hiltViewModel
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LifecycleEventEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import coil3.compose.AsyncImage
import com.kuranas.android.R
import com.kuranas.android.core.ui.components.EmptyView
import com.kuranas.android.core.ui.components.ErrorView
import com.kuranas.android.core.ui.components.KNHeader
import com.kuranas.android.core.ui.components.LoadingView
import com.kuranas.android.feature.images.data.ImageLibraryItemDto
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.time.format.FormatStyle

private const val PREFETCH_DISTANCE_ITEMS = 24

@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun ImagesScreen(
    onOpenImage: (String) -> Unit,
    onOpenSearch: () -> Unit,
    viewModel: ImagesViewModel = hiltViewModel(),
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val starredById by viewModel.starredById.collectAsStateWithLifecycle()

    val dayGroups = remember(state.images) { groupImagesByDay(state.images) }
    val gridState = rememberLazyGridState()
    val isNearEnd by remember {
        derivedStateOf {
            val lastVisibleIndex = gridState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
            lastVisibleIndex >= gridState.layoutInfo.totalItemsCount - PREFETCH_DISTANCE_ITEMS
        }
    }
    LaunchedEffect(isNearEnd, state.images.size, state.hasMore) {
        if (isNearEnd) viewModel.loadMore()
    }

    var firstResume by rememberSaveable { mutableStateOf(true) }
    LifecycleEventEffect(Lifecycle.Event.ON_RESUME) {
        if (firstResume) firstResume = false else viewModel.revalidate()
    }

    ReconnectionRefresh {
        viewModel.revalidate()
        if (state.hasLoadMoreFailed) viewModel.loadMore()
    }

    Column(modifier = Modifier.fillMaxSize().padding(horizontal = 16.dp)) {
        KNHeader(title = stringResource(R.string.nav_images), onSearchClick = onOpenSearch)
        PullToRefreshBox(
            isRefreshing = state.isRefreshing,
            onRefresh = viewModel::refresh,
            modifier = Modifier.fillMaxSize(),
        ) {
            when {
                state.isLoading -> LoadingView()
                state.error != null -> ErrorView(state.error!!, onRetry = viewModel::load)
                state.images.isEmpty() -> EmptyView(stringResource(R.string.images_empty))
                else -> LazyVerticalGrid(
                    state = gridState,
                    columns = GridCells.Adaptive(minSize = 120.dp),
                    contentPadding = PaddingValues(bottom = 24.dp),
                    verticalArrangement = Arrangement.spacedBy(4.dp),
                    horizontalArrangement = Arrangement.spacedBy(4.dp),
                ) {
                    dayGroups.forEach { dayGroup ->
                        item(key = "day-${dayGroup.day}", span = { GridItemSpan(maxLineSpan) }) {
                            ImageDayHeader(dayGroup.day)
                        }
                        items(dayGroup.images, key = { it.id }) { image ->
                            ImageTile(
                                image = image,
                                thumbnailUrl = viewModel.thumbnailUrl(image.id),
                                isStarred = starredById[image.id] ?: image.starred,
                                onOpen = { onOpenImage(image.id) },
                            )
                        }
                    }
                    if (state.isLoadingMore) {
                        item(span = { GridItemSpan(maxLineSpan) }) {
                            CircularProgressIndicator(
                                modifier = Modifier.fillMaxWidth().padding(16.dp).wrapContentSize(Alignment.Center),
                            )
                        }
                    }
                    if (state.hasLoadMoreFailed) {
                        item(span = { GridItemSpan(maxLineSpan) }) {
                            LoadMoreRetry(onRetry = viewModel::loadMore)
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun ImageDayHeader(day: LocalDate?) {
    val dayFormatter = remember { DateTimeFormatter.ofLocalizedDate(FormatStyle.LONG) }
    Text(
        text = day?.format(dayFormatter) ?: stringResource(R.string.images_day_unknown),
        style = MaterialTheme.typography.titleSmall,
        color = MaterialTheme.colorScheme.onSurfaceVariant,
        modifier = Modifier.padding(top = 12.dp, bottom = 4.dp),
    )
}

@Composable
private fun ImageTile(
    image: ImageLibraryItemDto,
    thumbnailUrl: String,
    isStarred: Boolean,
    onOpen: () -> Unit,
) {
    Box(
        modifier = Modifier
            .aspectRatio(1f)
            .clip(RoundedCornerShape(8.dp))
            .clickable(onClick = onOpen),
    ) {
        AsyncImage(
            model = thumbnailUrl,
            contentDescription = image.name,
            contentScale = ContentScale.Crop,
            modifier = Modifier.fillMaxSize(),
        )
        if (isStarred) {
            Icon(
                imageVector = Icons.Default.Star,
                contentDescription = stringResource(R.string.images_starred_indicator),
                tint = MaterialTheme.colorScheme.secondary,
                modifier = Modifier.align(Alignment.TopEnd).padding(6.dp).size(16.dp),
            )
        }
    }
}

@Composable
private fun LoadMoreRetry(onRetry: () -> Unit) {
    Column(
        horizontalAlignment = Alignment.CenterHorizontally,
        modifier = Modifier.fillMaxWidth().padding(16.dp),
    ) {
        Text(
            text = stringResource(R.string.images_load_more_failed),
            style = MaterialTheme.typography.bodyMedium,
            color = MaterialTheme.colorScheme.onSurfaceVariant,
        )
        TextButton(onClick = onRetry) { Text(stringResource(R.string.action_retry)) }
    }
}
