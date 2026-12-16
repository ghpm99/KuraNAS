package com.kuranas.android.feature.files.ui

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class FileItemActionsMenuTest {

    @Test
    fun `download is offered for a file with a download callback`() {
        assertTrue(shouldOfferDownload(isDirectory = false, onDownload = {}))
    }

    @Test
    fun `download is hidden for folders and when no callback is given`() {
        assertFalse(shouldOfferDownload(isDirectory = true, onDownload = {}))
        assertFalse(shouldOfferDownload(isDirectory = false, onDownload = null))
    }
}
