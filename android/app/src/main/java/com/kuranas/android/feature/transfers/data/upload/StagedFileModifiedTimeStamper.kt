package com.kuranas.android.feature.transfers.data.upload

import android.content.ContentResolver
import android.net.Uri
import java.io.File

/** Gives [stagedFile] the modification time that [sourceUri] reports, when it reports one. */
fun stampSourceModifiedTime(stagedFile: File, contentResolver: ContentResolver, sourceUri: Uri) {
    val sourceModifiedAtMillis = resolveModifiedAtMillis(contentResolver, sourceUri) ?: return
    stagedFile.setLastModified(sourceModifiedAtMillis)
}
