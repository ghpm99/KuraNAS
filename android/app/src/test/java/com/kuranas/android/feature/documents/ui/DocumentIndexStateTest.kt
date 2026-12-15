package com.kuranas.android.feature.documents.ui

import com.kuranas.android.feature.documents.data.DocumentDto
import com.kuranas.android.feature.documents.data.DocumentSearchResultDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DocumentIndexStateTest {

    @Test
    fun `each state that is not fully indexed has its own notice`() {
        assertEquals(DocumentIndexState.PARTIAL, DocumentIndexState.noticeFor("partial"))
        assertEquals(DocumentIndexState.NAME_ONLY, DocumentIndexState.noticeFor("name_only"))
        assertEquals(DocumentIndexState.QUEUED, DocumentIndexState.noticeFor("queued"))
        assertEquals(DocumentIndexState.FAILED, DocumentIndexState.noticeFor("failed"))
    }

    @Test
    fun `indexed, empty and unknown states show no notice`() {
        assertNull(DocumentIndexState.noticeFor("indexed"))
        assertNull(DocumentIndexState.noticeFor(""))
        assertNull(DocumentIndexState.noticeFor("estado_novo"))
    }

    @Test
    fun `a listed document carries the notice of its index state`() {
        assertEquals(DocumentIndexState.QUEUED, DocumentDto(id = 1, indexState = "queued").toListItem().indexStateNotice)
        assertNull(DocumentDto(id = 2, indexState = "indexed").toListItem().indexStateNotice)
    }

    @Test
    fun `a search result has no notice because the search does not send the index state`() {
        assertNull(DocumentSearchResultDto(fileId = 1).toListItem().indexStateNotice)
    }
}
