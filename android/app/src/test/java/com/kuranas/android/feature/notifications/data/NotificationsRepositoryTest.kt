package com.kuranas.android.feature.notifications.data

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

class NotificationsRepositoryTest {

    private val server = MockWebServer()
    private val json = Json {
        ignoreUnknownKeys = true
        coerceInputValues = true
        explicitNulls = false
    }
    private lateinit var repository: NotificationsRepository

    @Before
    fun setUp() {
        server.start()
        val api = Retrofit.Builder()
            .baseUrl(server.url("/"))
            .addConverterFactory(json.asConverterFactory("application/json".toMediaType()))
            .build()
            .create(NotificationsApi::class.java)
        repository = NotificationsRepository(api)
    }

    @After
    fun tearDown() {
        server.shutdown()
    }

    private fun enqueuePage(hasNext: Boolean, cursorJson: String) {
        server.enqueue(
            MockResponse().setBody(
                """{"items":[{"id":5,"title":"t","message":"m","is_read":false,"created_at":"c","type":"info"}],""" +
                    """"pagination":{"page":1,"page_size":20,"has_next":$hasNext,"has_prev":false},"next_cursor":$cursorJson}""",
            ),
        )
    }

    @Test
    fun `envelope with a null next cursor deserializes without cursor`() {
        val page = json.decodeFromString<NotificationsPageDto>(
            """{"items":[],"pagination":{"page":1,"page_size":20,"has_next":false,"has_prev":false},"next_cursor":null}""",
        )

        assertNull(page.nextCursor)
        assertFalse(page.pagination.hasNext)
    }

    @Test
    fun `envelope with a filled next cursor keeps the timestamp string and id`() {
        val page = json.decodeFromString<NotificationsPageDto>(
            """{"items":[],"pagination":{"has_next":true},"next_cursor":{"created_at":"2026-01-02T03:04:05.123456789Z","id":42}}""",
        )

        assertEquals(NotificationCursorDto("2026-01-02T03:04:05.123456789Z", 42), page.nextCursor)
    }

    @Test
    fun `first page is requested without cursor`() = runTest {
        enqueuePage(hasNext = true, cursorJson = """{"created_at":"2026-01-02T03:04:05.123456789Z","id":5}""")

        val answer = repository.getNotifications(NotificationFilter.ALL, 1)

        val query = server.takeRequest().requestUrl!!
        assertNull(query.queryParameter("before_created_at"))
        assertNull(query.queryParameter("before_id"))
        assertNull(query.queryParameter("is_read"))
        assertTrue((answer as AppResult.Success).data.hasNext)
    }

    @Test
    fun `second page sends the cursor of the previous response`() = runTest {
        enqueuePage(hasNext = true, cursorJson = """{"created_at":"2026-01-02T03:04:05.123456789Z","id":5}""")
        enqueuePage(hasNext = false, cursorJson = "null")

        repository.getNotifications(NotificationFilter.ALL, 1)
        repository.getNotifications(NotificationFilter.ALL, 2)

        server.takeRequest()
        val secondQuery = server.takeRequest().requestUrl!!
        assertEquals("2026-01-02T03:04:05.123456789Z", secondQuery.queryParameter("before_created_at"))
        assertEquals("5", secondQuery.queryParameter("before_id"))
    }

    @Test
    fun `restarting from the first page drops the stored cursor`() = runTest {
        enqueuePage(hasNext = true, cursorJson = """{"created_at":"2026-01-02T03:04:05Z","id":5}""")
        enqueuePage(hasNext = true, cursorJson = """{"created_at":"2026-01-02T03:04:05Z","id":5}""")

        repository.getNotifications(NotificationFilter.ALL, 1)
        repository.getNotifications(NotificationFilter.UNREAD, 1)

        server.takeRequest()
        val restartQuery = server.takeRequest().requestUrl!!
        assertNull(restartQuery.queryParameter("before_created_at"))
        assertEquals("false", restartQuery.queryParameter("is_read"))
    }

    @Test
    fun `type filter is sent as type`() = runTest {
        enqueuePage(hasNext = false, cursorJson = "null")

        repository.getNotifications(NotificationFilter.WARNING, 1)

        assertEquals("warning", server.takeRequest().requestUrl!!.queryParameter("type"))
    }
}
