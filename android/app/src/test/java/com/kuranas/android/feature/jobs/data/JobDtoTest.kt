package com.kuranas.android.feature.jobs.data

import com.kuranas.android.core.network.AppResult
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.mockwebserver.MockResponse
import okhttp3.mockwebserver.MockWebServer
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import retrofit2.Retrofit
import retrofit2.converter.kotlinx.serialization.asConverterFactory

class JobDtoTest {

    private val server = MockWebServer()
    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        explicitNulls = false
    }
    private lateinit var repository: JobsRepository

    @Before
    fun setUp() {
        server.start()
        val api = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(JobsApi::class.java)
        repository = JobsRepository(api)
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    @Test
    fun `page with labels and partial_fail status deserializes and requests page size 20`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                """{"items":[{"id":7,"type":"scan","type_label":"Varredura","target_label":"/data/fotos","retryable":true,""" +
                    """"status":"partial_fail","progress":{"progress":40},"created_at":"2026-12-03T10:00:00Z",""" +
                    """"ended_at":"2026-12-03T10:05:00Z","last_error":"falhou"}],""" +
                    """"pagination":{"page":2,"page_size":20,"has_next":true,"has_prev":true}}""",
            ),
        )

        val outcome = repository.getJobs(2) as AppResult.Success

        val job = outcome.data.items.single()
        assertEquals("Varredura", job.typeLabel)
        assertEquals("Varredura", job.title)
        assertEquals("/data/fotos", job.targetLabel)
        assertTrue(job.retryable)
        assertEquals("partial_fail", job.status)
        assertEquals(0.4f, job.progress, 0.001f)
        assertEquals("falhou", job.error)
        assertTrue(outcome.data.hasNext)
        assertEquals("/api/v1/jobs?page=2&page_size=20", server.takeRequest().path)
    }

    @Test
    fun `empty payload deserializes with defaults`() {
        val job = json.decodeFromString<JobDto>("{}")

        assertEquals(0, job.id)
        assertEquals("", job.title)
        assertEquals("", job.targetLabel)
        assertEquals("", job.status)
        assertFalse(job.retryable)
        assertFalse(job.cancelRequested)
        assertNull(job.endedAt)
        assertNull(job.error)
    }

    @Test
    fun `title falls back to the raw type when the label is empty`() {
        assertEquals("scan", json.decodeFromString<JobDto>("""{"type":"scan"}""").title)
    }

    @Test
    fun `steps deserialize with type_label and last_error and request the steps path`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                """[{"id":3,"job_id":7,"type":"scan_files","type_label":"Ler arquivos","status":"failed",""" +
                    """"attempts":2,"max_attempts":3,"last_error":"disco indisponível","started_at":"2026-12-03T10:00:00Z"}]""",
            ),
        )

        val outcome = repository.getJobSteps(7) as AppResult.Success

        val step = outcome.data.single()
        assertEquals("Ler arquivos", step.typeLabel)
        assertEquals("Ler arquivos", step.title)
        assertEquals("failed", step.status)
        assertEquals(2, step.attempts)
        assertEquals(3, step.maxAttempts)
        assertEquals("disco indisponível", step.error)
        assertEquals("/api/v1/jobs/7/steps", server.takeRequest().path)
    }

    @Test
    fun `empty step payload deserializes with defaults`() {
        val step = json.decodeFromString<JobStepDto>("{}")

        assertEquals("", step.typeLabel)
        assertEquals("", step.title)
        assertEquals(0, step.maxAttempts)
        assertNull(step.error)
        assertNull(step.startedAt)
        assertNull(step.endedAt)
    }
}
