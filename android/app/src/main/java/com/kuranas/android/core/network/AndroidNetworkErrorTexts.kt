package com.kuranas.android.core.network

import android.content.Context
import com.kuranas.android.R
import dagger.hilt.android.qualifiers.ApplicationContext
import javax.inject.Inject
import javax.inject.Singleton

@Singleton
class AndroidNetworkErrorTexts @Inject constructor(
    @ApplicationContext private val context: Context,
) : NetworkErrorTexts {
    override fun httpError(statusCode: Int): String = context.getString(R.string.network_error_http, statusCode)
    override fun noConnection(): String = context.getString(R.string.network_error_no_connection)
    override fun unexpectedError(): String = context.getString(R.string.network_error_unexpected)
}
