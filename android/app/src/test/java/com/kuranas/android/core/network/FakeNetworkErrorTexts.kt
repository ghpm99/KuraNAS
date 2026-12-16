package com.kuranas.android.core.network

object FakeNetworkErrorTexts : NetworkErrorTexts {
    const val NO_CONNECTION = "no-connection-text"
    const val UNEXPECTED = "unexpected-text"

    fun httpErrorText(statusCode: Int) = "http-$statusCode-text"

    override fun httpError(statusCode: Int): String = httpErrorText(statusCode)
    override fun noConnection(): String = NO_CONNECTION
    override fun unexpectedError(): String = UNEXPECTED
}
