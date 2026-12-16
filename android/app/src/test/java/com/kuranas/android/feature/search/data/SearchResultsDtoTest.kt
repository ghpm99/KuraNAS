package com.kuranas.android.feature.search.data

import com.kuranas.android.core.network.PageDto
import kotlinx.serialization.json.Json
import org.junit.Assert.assertEquals
import org.junit.Test

class SearchResultsDtoTest {

    private val json = Json { ignoreUnknownKeys = true }

    @Test
    fun `tracks become playable music and are counted once`() {
        val payload = """
            {"query":"time","files":[],"tracks":[
              {"file_id":7,"title":"Time","artist":"Pink Floyd","album":"The Dark Side","duration":413.5,"path":"/Music/time.mp3"}
            ]}
        """.trimIndent()

        val results = json.decodeFromString<SearchResultsDto>(payload)

        assertEquals(listOf("7"), results.music.map { it.id })
        assertEquals("Time", results.music.single().name)
        assertEquals("audio/mp3", results.music.single().mimeType)
        assertEquals(1, results.total)
    }

    @Test
    fun `payload without tracks and images keeps decoding`() {
        val results = json.decodeFromString<SearchResultsDto>("""{"query":"x","files":[{"id":1,"name":"a.txt","format":".txt"}]}""")

        assertEquals(1, results.files.size)
        assertEquals(0, results.music.size)
    }

    @Test
    fun `images stay listed with files`() {
        val results = json.decodeFromString<SearchResultsDto>("""{"images":[{"id":3,"name":"p.jpg","format":".jpg"}]}""")

        assertEquals(listOf("3"), results.files.map { it.id })
    }

    @Test
    fun `files search page decodes the real paginated shape`() {
        val payload = """
            {"items":[{"id":109,"name":"relatorio-001.txt","path":"/p/relatorio-001.txt","parent_path":"/p","type":2,"format":".txt","size":12,
              "updated_at":"2026-11-16T21:22:47.051255-03:00","deleted_at":{"Value":"0001-01-01T00:00:00Z","HasValue":false},
              "starred":true,"tier":"hot","metadata":null}],
             "pagination":{"page":1,"page_size":30,"has_next":true,"has_prev":false}}
        """.trimIndent()

        val page = json.decodeFromString<PageDto<SearchFileDto>>(payload)

        assertEquals("109", page.items.single().id)
        assertEquals(".txt", page.items.single().format)
        assertEquals(true, page.pagination.hasNext)
    }
}
