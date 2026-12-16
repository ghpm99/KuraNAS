package com.kuranas.android.core.paging

import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.grid.LazyGridState
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.derivedStateOf
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember

private const val PREFETCH_DISTANCE_ITEMS = 10

/** True when the last visible item is within the prefetch distance of the end of [totalItemsCount]. */
fun isNearEndOfList(lastVisibleIndex: Int, totalItemsCount: Int): Boolean =
    lastVisibleIndex >= totalItemsCount - PREFETCH_DISTANCE_ITEMS

@Composable
fun LoadMoreOnNearEnd(listState: LazyListState, itemCount: Int, hasMore: Boolean, onLoadMore: () -> Unit) {
    val isNearEnd by remember(listState) {
        derivedStateOf {
            val lastVisibleIndex = listState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
            isNearEndOfList(lastVisibleIndex, listState.layoutInfo.totalItemsCount)
        }
    }
    LaunchedEffect(isNearEnd, itemCount, hasMore) {
        if (isNearEnd) onLoadMore()
    }
}

@Composable
fun LoadMoreOnNearEnd(gridState: LazyGridState, itemCount: Int, hasMore: Boolean, onLoadMore: () -> Unit) {
    val isNearEnd by remember(gridState) {
        derivedStateOf {
            val lastVisibleIndex = gridState.layoutInfo.visibleItemsInfo.lastOrNull()?.index ?: 0
            isNearEndOfList(lastVisibleIndex, gridState.layoutInfo.totalItemsCount)
        }
    }
    LaunchedEffect(isNearEnd, itemCount, hasMore) {
        if (isNearEnd) onLoadMore()
    }
}
