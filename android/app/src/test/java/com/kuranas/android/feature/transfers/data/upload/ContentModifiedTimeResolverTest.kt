package com.kuranas.android.feature.transfers.data.upload

import android.content.ContentResolver
import android.database.Cursor
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.MediaStore
import io.mockk.every
import io.mockk.mockk
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ContentModifiedTimeResolverTest {

    private val contentResolver = mockk<ContentResolver>()
    private val photoUri = mockk<Uri>()

    private val documentsColumn = DocumentsContract.Document.COLUMN_LAST_MODIFIED
    private val dateModifiedColumn = MediaStore.MediaColumns.DATE_MODIFIED
    private val dateTakenColumn = MediaStore.MediaColumns.DATE_TAKEN

    private fun providerAnswering(columnName: String, reportedValue: Long) {
        val cursor = mockk<Cursor>(relaxed = true)
        every { contentResolver.query(photoUri, match { it.contentEquals(arrayOf(columnName)) }, null, null, null) } returns cursor
        every { cursor.moveToFirst() } returns true
        every { cursor.getColumnIndex(columnName) } returns 0
        every { cursor.isNull(0) } returns false
        every { cursor.getLong(0) } returns reportedValue
    }

    private fun providerWithoutColumn(columnName: String) {
        every { contentResolver.query(photoUri, match { it.contentEquals(arrayOf(columnName)) }, null, null, null) } returns null
    }

    private fun providerRejectingColumn(columnName: String) {
        every {
            contentResolver.query(photoUri, match { it.contentEquals(arrayOf(columnName)) }, null, null, null)
        } throws IllegalArgumentException(columnName)
    }

    private fun providerWithCursorMissingColumn(columnName: String) {
        val cursor = mockk<Cursor>(relaxed = true)
        every { contentResolver.query(photoUri, match { it.contentEquals(arrayOf(columnName)) }, null, null, null) } returns cursor
        every { cursor.moveToFirst() } returns true
        every { cursor.getColumnIndex(columnName) } returns -1
    }

    @Test
    fun `uses the documents last modified column in milliseconds`() {
        providerAnswering(documentsColumn, 1_700_000_000_123L)

        assertEquals(1_700_000_000_123L, resolveModifiedAtMillis(contentResolver, photoUri))
    }

    @Test
    fun `converts media store date modified from seconds to milliseconds`() {
        providerWithCursorMissingColumn(documentsColumn)
        providerAnswering(dateModifiedColumn, 1_700_000_000L)

        assertEquals(1_700_000_000_000L, resolveModifiedAtMillis(contentResolver, photoUri))
    }

    @Test
    fun `falls back to date taken when only it is present`() {
        providerWithoutColumn(documentsColumn)
        providerWithoutColumn(dateModifiedColumn)
        providerAnswering(dateTakenColumn, 1_650_000_000_500L)

        assertEquals(1_650_000_000_500L, resolveModifiedAtMillis(contentResolver, photoUri))
    }

    @Test
    fun `falls through providers that reject an unknown column`() {
        providerRejectingColumn(documentsColumn)
        providerAnswering(dateModifiedColumn, 1_700_000_000L)

        assertEquals(1_700_000_000_000L, resolveModifiedAtMillis(contentResolver, photoUri))
    }

    @Test
    fun `returns null when no column reports a date`() {
        providerRejectingColumn(documentsColumn)
        providerWithoutColumn(dateModifiedColumn)
        providerWithCursorMissingColumn(dateTakenColumn)

        assertNull(resolveModifiedAtMillis(contentResolver, photoUri))
    }

    @Test
    fun `ignores zero and negative values`() {
        providerAnswering(documentsColumn, 0L)
        providerAnswering(dateModifiedColumn, -5L)
        providerAnswering(dateTakenColumn, 0L)

        assertNull(resolveModifiedAtMillis(contentResolver, photoUri))
    }
}
