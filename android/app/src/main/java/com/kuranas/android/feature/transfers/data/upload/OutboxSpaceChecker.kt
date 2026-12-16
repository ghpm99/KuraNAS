package com.kuranas.android.feature.transfers.data.upload

import java.io.File

const val OUTBOX_SAFETY_MARGIN_BYTES = 50L * 1024 * 1024

class InsufficientDeviceSpaceException(
    val fileName: String,
    val requiredBytes: Long,
    val availableBytes: Long,
) : Exception("Not enough space to stage $fileName: required $requiredBytes, available $availableBytes")

/** Decide se o aparelho tem espaço livre para copiar um arquivo para a caixa de saída, mantendo uma margem de segurança. */
class OutboxSpaceChecker(
    private val usableSpaceOf: (File) -> Long = { directory -> directory.usableSpace },
    private val safetyMarginBytes: Long = OUTBOX_SAFETY_MARGIN_BYTES,
) {

    /** Lança [InsufficientDeviceSpaceException] quando o tamanho é conhecido e não cabe em [storageDirectory]; tamanho desconhecido (<= 0) não bloqueia. */
    fun requireRoomFor(fileName: String, sizeBytes: Long, storageDirectory: File) {
        if (sizeBytes <= 0) return
        val availableBytes = usableSpaceOf(storageDirectory)
        val requiredBytes = sizeBytes + safetyMarginBytes
        if (availableBytes < requiredBytes) throw InsufficientDeviceSpaceException(fileName, requiredBytes, availableBytes)
    }
}
