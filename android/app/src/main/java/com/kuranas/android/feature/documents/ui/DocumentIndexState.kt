package com.kuranas.android.feature.documents.ui

import androidx.annotation.StringRes
import com.kuranas.android.R

enum class DocumentIndexState(private val apiValue: String, @StringRes val labelRes: Int) {
    PARTIAL("partial", R.string.documents_index_state_partial),
    NAME_ONLY("name_only", R.string.documents_index_state_name_only),
    QUEUED("queued", R.string.documents_index_state_queued),
    FAILED("failed", R.string.documents_index_state_failed),
    ;

    companion object {
        fun noticeFor(rawIndexState: String): DocumentIndexState? = entries.firstOrNull { it.apiValue == rawIndexState }
    }
}
