package com.kuranas.android.feature.diary.data

import com.kuranas.android.core.network.AppResult
import kotlinx.coroutines.test.runTest
import kotlinx.serialization.json.Json
import kotlinx.serialization.json.JsonNull
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.int
import kotlinx.serialization.json.jsonObject
import kotlinx.serialization.json.jsonPrimitive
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

class DiaryRepositoryTest {

    private val server = MockWebServer()
    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        explicitNulls = false
    }
    private lateinit var repository: DiaryRepository

    @Before
    fun setUp() {
        server.start()
        val api = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(DiaryApi::class.java)
        repository = DiaryRepository(api)
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    private fun activityJson(id: Int, endedAt: String?) =
        """{"id":$id,"name":"Study","description":"Kotlin","start_time":"2026-06-11T08:00:00-03:00",
            "end_time":"legacy","ended_at":${endedAt?.let { "\"$it\"" } ?: "null"},"duration":120}"""

    private fun requestBody(): JsonObject = json.parseToJsonElement(server.takeRequest().body.readUtf8()).jsonObject

    @Test
    fun `getActivities without dates asks only for page and page size`() = runTest {
        server.enqueue(MockResponse().setBody("""{"items":[],"pagination":{"page":1,"page_size":50,"has_next":false,"has_prev":false}}"""))

        repository.getActivities(page = 1)

        assertEquals("/api/v1/diary/?page=1&page_size=50", server.takeRequest().path)
    }

    @Test
    fun `getActivities sends the date range and reads running and ended activities`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                """{"items":[${activityJson(1, "2026-06-11T09:00:00-03:00")},${activityJson(2, null)}],
                    "pagination":{"page":2,"page_size":50,"has_next":true,"has_prev":true}}""",
            ),
        )

        val result = repository.getActivities(page = 2, dateFrom = "2026-06-01", dateTo = "2026-06-30")

        assertEquals(
            "/api/v1/diary/?page=2&page_size=50&date_from=2026-06-01&date_to=2026-06-30",
            server.takeRequest().path,
        )
        val page = (result as AppResult.Success).data
        assertTrue(page.hasNext)
        assertEquals(
            DiaryEntryDto(1, "Study", "Kotlin", "2026-06-11T08:00:00-03:00", "2026-06-11T09:00:00-03:00", 120),
            page.items[0],
        )
        assertFalse(page.items[0].isRunning)
        assertNull(page.items[1].endedAt)
        assertTrue(page.items[1].isRunning)
    }

    @Test
    fun `getActivities survives an empty object body`() = runTest {
        server.enqueue(MockResponse().setBody("{}"))

        val result = repository.getActivities(page = 1)

        assertTrue(result is AppResult.Success)
        assertTrue((result as AppResult.Success).data.items.isEmpty())
    }

    @Test
    fun `getSummary sends the date and reads the activities breakdown`() = runTest {
        server.enqueue(
            MockResponse().setBody(
                """{"date":"2026-06-11","total_activities":3,"total_time_spent_seconds":900,
                    "longest_activity":{"name":"Study","duration_seconds":600,"duration_formatted":"10m"},
                    "activities":[{"name":"Study","duration_seconds":600,"occurrences":2},
                                  {"name":"Walk","duration_seconds":300,"occurrences":1}]}""",
            ),
        )

        val result = repository.getSummary("2026-06-11")

        assertEquals("/api/v1/diary/summary?date=2026-06-11", server.takeRequest().path)
        val summary = (result as AppResult.Success).data
        assertEquals(3, summary.totalActivities)
        assertEquals(900, summary.totalTimeSpentSeconds)
        assertEquals("Study", summary.longestActivity?.name)
        assertEquals(
            listOf(ActivityTimeSpentDto("Study", 600, 2), ActivityTimeSpentDto("Walk", 300, 1)),
            summary.activities,
        )
    }

    @Test
    fun `getSummary without a date sends no query and tolerates missing activities`() = runTest {
        server.enqueue(MockResponse().setBody("""{"date":"2026-06-11"}"""))

        val result = repository.getSummary()

        assertEquals("/api/v1/diary/summary", server.takeRequest().path)
        assertTrue((result as AppResult.Success).data.activities.isEmpty())
    }

    @Test
    fun `createActivity posts name and description as json`() = runTest {
        server.enqueue(MockResponse().setBody(activityJson(5, null)))

        val result = repository.createActivity("Study", "Kotlin")

        val request = server.takeRequest()
        assertEquals("POST", request.method)
        assertEquals("/api/v1/diary/", request.path)
        val body = json.parseToJsonElement(request.body.readUtf8()).jsonObject
        assertEquals("Study", body.getValue("name").jsonPrimitive.content)
        assertEquals("Kotlin", body.getValue("description").jsonPrimitive.content)
        assertEquals(5, (result as AppResult.Success).data.id)
    }

    @Test
    fun `repeatActivity posts the id to copy`() = runTest {
        server.enqueue(MockResponse().setBody(activityJson(9, null)))

        repository.repeatActivity(4)

        val request = server.takeRequest()
        assertEquals("POST", request.method)
        assertEquals("/api/v1/diary/copy", request.path)
        val body = json.parseToJsonElement(request.body.readUtf8()).jsonObject
        assertEquals(4, body.getValue("id").jsonPrimitive.int)
    }

    @Test
    fun `editActivity puts the four fields as json`() = runTest {
        server.enqueue(MockResponse().setBody(activityJson(7, "2026-06-11T09:00:00-03:00")))

        val result = repository.editActivity(7, "Study", "Kotlin", "2026-06-11T08:00:00-03:00", "2026-06-11T09:00:00-03:00")

        val request = server.takeRequest()
        assertEquals("PUT", request.method)
        assertEquals("/api/v1/diary/7", request.path)
        assertTrue(request.getHeader("Content-Type")!!.startsWith("application/json"))
        val body = json.parseToJsonElement(request.body.readUtf8()).jsonObject
        assertEquals("Study", body.getValue("name").jsonPrimitive.content)
        assertEquals("Kotlin", body.getValue("description").jsonPrimitive.content)
        assertEquals("2026-06-11T08:00:00-03:00", body.getValue("start_time").jsonPrimitive.content)
        assertEquals("2026-06-11T09:00:00-03:00", body.getValue("ended_at").jsonPrimitive.content)
        assertTrue(result is AppResult.Success)
    }

    @Test
    fun `editActivity of a running activity leaves ended_at absent`() = runTest {
        server.enqueue(MockResponse().setBody(activityJson(7, null)))

        repository.editActivity(7, "Study", "Kotlin", "2026-06-11T08:00:00-03:00", null)

        val body = requestBody()
        assertTrue(body["ended_at"] == null || body["ended_at"] == JsonNull)
        assertEquals("Study", body.getValue("name").jsonPrimitive.content)
    }

    @Test
    fun `stopRunningActivity posts to stop and returns the finished activity`() = runTest {
        server.enqueue(MockResponse().setBody(activityJson(3, "2026-06-11T09:00:00-03:00")))

        val result = repository.stopRunningActivity()

        val request = server.takeRequest()
        assertEquals("POST", request.method)
        assertEquals("/api/v1/diary/stop", request.path)
        assertFalse((result as AppResult.Success).data.isRunning)
    }

    @Test
    fun `stopRunningActivity surfaces the server message on conflict`() = runTest {
        server.enqueue(MockResponse().setResponseCode(409).setBody("""{"error":"No activity running"}"""))

        val result = repository.stopRunningActivity()

        assertEquals("No activity running", (result as AppResult.Error).message)
    }

    @Test
    fun `deleteActivity succeeds on 204`() = runTest {
        server.enqueue(MockResponse().setResponseCode(204))

        val result = repository.deleteActivity(7)

        val request = server.takeRequest()
        assertEquals("DELETE", request.method)
        assertEquals("/api/v1/diary/7", request.path)
        assertTrue(result is AppResult.Success)
    }

    @Test
    fun `deleteActivity surfaces the server message on 404`() = runTest {
        server.enqueue(MockResponse().setResponseCode(404).setBody("""{"error":"Activity not found"}"""))

        val result = repository.deleteActivity(7)

        assertEquals("Activity not found", (result as AppResult.Error).message)
    }
}
