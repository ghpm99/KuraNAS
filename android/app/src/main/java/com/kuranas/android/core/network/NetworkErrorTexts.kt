package com.kuranas.android.core.network

interface NetworkErrorTexts {
    fun httpError(statusCode: Int): String
    fun noConnection(): String
    fun unexpectedError(): String
}
