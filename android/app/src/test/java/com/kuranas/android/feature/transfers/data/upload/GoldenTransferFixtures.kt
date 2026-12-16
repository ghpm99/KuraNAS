package com.kuranas.android.feature.transfers.data.upload

object GoldenTransferFixtures {

    private const val CAPTURED_CHUNK_SIZE = 2097152
    private const val CAPTURED_CHUNK_RECEIVED_SIZE = 14
    private const val CAPTURED_STATUS_SIZE = 14

    val allFixtureNames = listOf(
        "upload_init_new_session",
        "upload_init_already_exists",
        "upload_init_insufficient_space",
        "upload_chunk_accepted",
        "upload_chunk_offset_mismatch",
        "upload_chunk_failed",
        "upload_status_session",
        "upload_session_not_found",
        "upload_complete_created",
        "error_file_not_found",
    )

    fun load(fixtureName: String): String {
        val resourcePath = "golden/transfers/$fixtureName.json"
        val stream = checkNotNull(javaClass.classLoader?.getResourceAsStream(resourcePath)) {
            "Golden fixture not found: $resourcePath"
        }
        return stream.use { it.readBytes().toString(Charsets.UTF_8) }
    }

    fun initNewSessionWithChunkSize(chunkSize: Int): String =
        load("upload_init_new_session").replaceCapturedField("\"chunk_size\":$CAPTURED_CHUNK_SIZE", "\"chunk_size\":$chunkSize")

    fun initAlreadyExistsWithChunkSize(chunkSize: Int): String =
        load("upload_init_already_exists").replaceCapturedField("\"chunk_size\":$CAPTURED_CHUNK_SIZE", "\"chunk_size\":$chunkSize")

    fun chunkAcceptedWithReceivedSize(receivedSize: Int): String =
        load("upload_chunk_accepted")
            .replaceCapturedField("\"received_size\":$CAPTURED_CHUNK_RECEIVED_SIZE", "\"received_size\":$receivedSize")

    fun statusSessionWithSize(totalSize: Int): String =
        load("upload_status_session").replaceCapturedField("\"size\":$CAPTURED_STATUS_SIZE", "\"size\":$totalSize")

    private fun String.replaceCapturedField(capturedField: String, replacementField: String): String {
        require(contains(capturedField)) { "Golden fixture no longer contains $capturedField" }
        return replace(capturedField, replacementField)
    }
}
