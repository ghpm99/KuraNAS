package com.kuranas.android.feature.transfers.data.upload

import android.content.ContentResolver
import android.net.Uri
import android.provider.DocumentsContract
import android.provider.MediaStore

private const val MILLIS_PER_SECOND = 1000L

private data class ModifiedTimeColumn(val name: String, val millisPerUnit: Long)

private val MODIFIED_TIME_COLUMNS = listOf(
    ModifiedTimeColumn(DocumentsContract.Document.COLUMN_LAST_MODIFIED, 1L),
    ModifiedTimeColumn(MediaStore.MediaColumns.DATE_MODIFIED, MILLIS_PER_SECOND),
    ModifiedTimeColumn(MediaStore.MediaColumns.DATE_TAKEN, 1L),
)

/**
 * Returns the original modification time of [uri] in epoch milliseconds, trying the documents
 * provider column, then MediaStore date modified (seconds) and date taken. Returns null when the
 * provider reports no positive value; never throws.
 */
fun resolveModifiedAtMillis(contentResolver: ContentResolver, uri: Uri): Long? =
    MODIFIED_TIME_COLUMNS.firstNotNullOfOrNull { column ->
        queryPositiveLong(contentResolver, uri, column.name)?.let { it * column.millisPerUnit }
    }

private fun queryPositiveLong(contentResolver: ContentResolver, uri: Uri, columnName: String): Long? =
    runCatching {
        contentResolver.query(uri, arrayOf(columnName), null, null, null)?.use { cursor ->
            val columnIndex = cursor.getColumnIndex(columnName)
            if (columnIndex < 0 || !cursor.moveToFirst() || cursor.isNull(columnIndex)) return@use null
            cursor.getLong(columnIndex).takeIf { it > 0 }
        }
    }.getOrNull()
