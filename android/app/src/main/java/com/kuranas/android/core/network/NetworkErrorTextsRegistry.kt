package com.kuranas.android.core.network

object NetworkErrorTextsRegistry {

    @Volatile
    private var installedTexts: NetworkErrorTexts? = null

    fun install(texts: NetworkErrorTexts) {
        installedTexts = texts
    }

    fun current(): NetworkErrorTexts =
        checkNotNull(installedTexts) { "NetworkErrorTexts not installed" }
}
