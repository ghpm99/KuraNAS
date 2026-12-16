package com.kuranas.android.feature.transfers.data.upload

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.provider.DocumentsContract
import io.mockk.every
import io.mockk.mockk
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder

class StagedFileModifiedTimeStamperTest {

    @get:Rule
    val temporaryFolder = TemporaryFolder()

    private val contentResolver = mockk<ContentResolver>()
    private val photoUri = mockk<Uri>()

    @Test
    fun `staged copy takes the modification time of the source`() {
        val stagedFile = temporaryFolder.newFile("photo.jpg")
        val cursor = mockk<Cursor>(relaxed = true)
        every { contentResolver.query(photoUri, any(), null, null, null) } returns cursor
        every { cursor.moveToFirst() } returns true
        every { cursor.getColumnIndex(DocumentsContract.Document.COLUMN_LAST_MODIFIED) } returns 0
        every { cursor.isNull(0) } returns false
        every { cursor.getLong(0) } returns 1_600_000_000_000L

        stampSourceModifiedTime(stagedFile, contentResolver, photoUri)

        assertEquals(1_600_000_000_000L, stagedFile.lastModified())
    }

    @Test
    fun `staged copy is left alone when the source reports no date`() {
        val stagedFile = temporaryFolder.newFile("photo.jpg")
        val copiedAtMillis = stagedFile.lastModified()
        every { contentResolver.query(photoUri, any(), null, null, null) } returns null

        stampSourceModifiedTime(stagedFile, contentResolver, photoUri)

        assertTrue(stagedFile.exists())
        assertEquals(copiedAtMillis, stagedFile.lastModified())
    }
}
