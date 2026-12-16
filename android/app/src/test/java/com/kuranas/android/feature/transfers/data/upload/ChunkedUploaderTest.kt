package com.kuranas.android.feature.transfers.data.upload

import retrofit2.converter.kotlinx.serialization.asConverterFactory
import kotlinx.coroutines.test.runTest
import com.kuranas.android.core.network.NetworkModule
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonObject
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import okhttp3.mockwebserver.RecordedRequest
import okhttp3.mockwebserver.SocketPolicy
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit

class ChunkedUploaderTest {

    private class InMemoryUploadSource(
        private val content: ByteArray,
        private val isMissing: Boolean = false,
    ) : UploadSource {
        override suspend fun sizeBytes(): Long = if (isMissing) throw UploadSourceUnavailableException() else content.size.toLong()
        override suspend fun modifiedAtMillis(): Long? = 1_700_000_000_000
        override suspend fun sha256Hex(): String = "abc123"
        override suspend fun readChunk(offset: Long, length: Int): ByteArray =
            content.copyOfRange(offset.toInt(), offset.toInt() + length)
    }

    private val server = MockWebServer()
    private lateinit var uploader: ChunkedUploader
    private val progressEvents = mutableListOf<Pair<String, Long>>()
    private val progressListener = UploadProgressListener { uploadId, receivedBytes ->
        progressEvents += uploadId to receivedBytes
    }
    private val openGate = UploadChunkGate { }
    private val content = ByteArray(10) { it.toByte() }
    private val freshRequest = UploadRequest(uploadId = null, targetFolderId = 7, displayName = "photo.jpg")

    @Before
    fun setUp() {
        server.start()
        val json = NetworkModule.provideJson()
        val retrofit = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
        uploader = ChunkedUploader(retrofit.create(TransferUploadApi::class.java))
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    private fun json(code: Int, body: String) =
        MockResponse().setResponseCode(code).setHeader("Content-Type", "application/json").setBody(body)

    private fun initResponse(chunkSize: Int = 4) =
        json(201, GoldenTransferFixtures.initNewSessionWithChunkSize(chunkSize))

    private fun chunkResponse(receivedSize: Int) =
        json(200, GoldenTransferFixtures.chunkAcceptedWithReceivedSize(receivedSize))

    private fun completeResponse() = json(201, GoldenTransferFixtures.load("upload_complete_created"))

    private fun chunkOffsets(requests: List<RecordedRequest>): List<String> =
        requests.filter { it.path == "/api/v1/files/upload/chunk" }.map { request ->
            val body = request.body.clone().readUtf8()
            Regex("name=\"offset\"[^\\r]*\\r\\n(?:[^\\r]+\\r\\n)*\\r\\n(\\d+)").find(body)!!.groupValues[1]
        }

    private fun drain(count: Int): List<RecordedRequest> = List(count) { server.takeRequest() }

    @Test
    fun freshUploadSendsChunksAtIncreasingOffsetsAndCompletes() = runTest {
        server.enqueue(initResponse())
        server.enqueue(chunkResponse(4))
        server.enqueue(chunkResponse(8))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.Completed, outcome)
        val requests = drain(5)
        assertEquals(listOf("0", "4", "8"), chunkOffsets(requests))
        val initBody = requests[0].body.readUtf8()
        assertTrue(initBody, initBody.contains("\"checksum\":\"abc123\""))
        assertTrue(initBody, initBody.contains("\"on_conflict\":\"rename\""))
        assertTrue(initBody, initBody.contains("\"target_folder_id\":7"))
        assertTrue(initBody, initBody.contains("\"modified_at\":\"2023-11-14T22:13:20Z\""))
        assertEquals("/api/v1/files/upload/complete", requests[4].path)
        assertEquals(GOLDEN_UPLOAD_ID to 10L, progressEvents.last())
    }

    @Test
    fun initSendsRelativePathWhenSet() = runTest {
        server.enqueue(initResponse(chunkSize = 10))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        uploader.upload(
            InMemoryUploadSource(content),
            freshRequest.copy(relativePath = "Fotos/Celular/2026/11"),
            progressListener,
            openGate,
        )

        val initBody = server.takeRequest().body.readUtf8()
        assertTrue(initBody, initBody.contains("\"relative_path\":\"Fotos/Celular/2026/11\""))
    }

    @Test
    fun initOmitsRelativePathWhenNull() = runTest {
        server.enqueue(initResponse(chunkSize = 10))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        val initBody = server.takeRequest().body.readUtf8()
        assertTrue(initBody, !initBody.contains("relative_path"))
    }

    @Test
    fun resumeWithSavedUploadIdContinuesFromServerReceivedSize() = runTest {
        server.enqueue(json(200, GoldenTransferFixtures.statusSessionWithSize(10)))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        val outcome = uploader.upload(
            InMemoryUploadSource(content),
            freshRequest.copy(uploadId = GOLDEN_UPLOAD_ID),
            progressListener,
            openGate,
        )

        assertEquals(UploadOutcome.Completed, outcome)
        val requests = drain(3)
        assertEquals("/api/v1/files/upload/$GOLDEN_UPLOAD_ID", requests[0].path)
        assertEquals(listOf("4"), chunkOffsets(requests))
        assertEquals(GOLDEN_UPLOAD_ID to 4L, progressEvents.first())
    }

    @Test
    fun offsetConflictRealignsToReceivedSizeFromBody() = runTest {
        server.enqueue(initResponse(chunkSize = 5))
        server.enqueue(json(409, GoldenTransferFixtures.load("upload_chunk_offset_mismatch")))
        server.enqueue(chunkResponse(7))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.Completed, outcome)
        assertEquals(listOf("0", "2", "7"), chunkOffsets(drain(5)))
    }

    @Test
    fun alreadyExistsShortCircuitsWithoutSendingChunks() = runTest {
        server.enqueue(json(201, GoldenTransferFixtures.initAlreadyExistsWithChunkSize(4)))

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.AlreadyExisted, outcome)
        assertEquals(1, server.requestCount)
    }

    @Test
    fun missingSessionOnResumeReinitializesFromZero() = runTest {
        server.enqueue(json(404, GoldenTransferFixtures.load("upload_session_not_found")))
        server.enqueue(initResponse(chunkSize = 10))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        val outcome = uploader.upload(
            InMemoryUploadSource(content),
            freshRequest.copy(uploadId = "stale"),
            progressListener,
            openGate,
        )

        assertEquals(UploadOutcome.Completed, outcome)
        val requests = drain(4)
        assertEquals("/api/v1/files/upload/init", requests[1].path)
        assertEquals(listOf("0"), chunkOffsets(requests))
    }

    @Test
    fun missingSessionOnChunkReinitializesOnce() = runTest {
        server.enqueue(initResponse(chunkSize = 10))
        server.enqueue(json(404, GoldenTransferFixtures.load("upload_session_not_found")))
        server.enqueue(initResponse(chunkSize = 10))
        server.enqueue(chunkResponse(10))
        server.enqueue(completeResponse())

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.Completed, outcome)
        assertEquals(5, server.requestCount)
    }

    @Test
    fun droppedConnectionIsConnectionLost() = runTest {
        server.enqueue(MockResponse().setSocketPolicy(SocketPolicy.DISCONNECT_AT_START))

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.ConnectionLost, outcome)
    }

    @Test
    fun serverErrorIsConnectionLost() = runTest {
        server.enqueue(json(503, GoldenTransferFixtures.load("upload_chunk_failed")))

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.ConnectionLost, outcome)
    }

    @Test
    fun insufficientStorageOnInitIsRejectedWithServerMessage() = runTest {
        server.enqueue(json(507, GoldenTransferFixtures.load("upload_init_insufficient_space")))

        val outcome = uploader.upload(InMemoryUploadSource(content), freshRequest, progressListener, openGate)

        assertEquals(UploadOutcome.Rejected("Espaço livre insuficiente no destino para este arquivo"), outcome)
    }

    @Test
    fun unavailableSourceIsSourceMissingWithoutCallingServer() = runTest {
        val outcome = uploader.upload(
            InMemoryUploadSource(content, isMissing = true),
            freshRequest,
            progressListener,
            openGate,
        )

        assertEquals(UploadOutcome.SourceMissing, outcome)
        assertEquals(0, server.requestCount)
    }

    @Test
    fun goldenFixturesDecodeWithProductionJsonConfig() {
        val productionJson = NetworkModule.provideJson()
        val newSession = productionJson.decodeFromString<UploadInitResponse>(GoldenTransferFixtures.load("upload_init_new_session"))
        val existing = productionJson.decodeFromString<UploadInitResponse>(GoldenTransferFixtures.load("upload_init_already_exists"))
        val chunk = productionJson.decodeFromString<UploadChunkResponse>(GoldenTransferFixtures.load("upload_chunk_accepted"))
        val mismatch = productionJson.decodeFromString<UploadOffsetMismatchBody>(GoldenTransferFixtures.load("upload_chunk_offset_mismatch"))
        val status = productionJson.decodeFromString<UploadStatusResponse>(GoldenTransferFixtures.load("upload_status_session"))
        val completed = productionJson.decodeFromString<UploadCompleteResponse>(GoldenTransferFixtures.load("upload_complete_created"))

        assertEquals(GOLDEN_UPLOAD_ID, newSession.uploadId)
        assertEquals(2097152L, newSession.chunkSize)
        assertEquals(0L, newSession.receivedSize)
        assertFalse(newSession.resumed)
        assertFalse(newSession.alreadyExists)
        assertTrue(existing.alreadyExists)
        assertNull(existing.uploadId)
        assertEquals(14L, chunk.receivedSize)
        assertEquals(2L, mismatch.receivedSize)
        assertEquals("A posição da parte difere do que o servidor já recebeu", mismatch.error)
        assertEquals(GOLDEN_UPLOAD_ID, status.uploadId)
        assertEquals(4L, status.receivedSize)
        assertEquals("/Imagens/teste-lacuna16.txt", completed.file?.path)
        assertEquals("uploaded", completed.file?.status)
        assertEquals(7334, completed.jobId)
    }

    @Test
    fun everyGoldenFixtureIsWellFormedJson() {
        GoldenTransferFixtures.allFixtureNames.forEach { fixtureName ->
            val parsed = Json.parseToJsonElement(GoldenTransferFixtures.load(fixtureName))
            assertTrue(fixtureName, parsed is JsonObject)
        }
    }

    private companion object {
        const val GOLDEN_UPLOAD_ID = "85a340a15871c473d33ce46db01f4231"
    }
}
