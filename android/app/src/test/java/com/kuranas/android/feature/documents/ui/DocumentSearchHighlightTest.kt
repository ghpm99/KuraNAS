package com.kuranas.android.feature.documents.ui

import com.kuranas.android.feature.documents.data.DocumentSearchResultDto
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class DocumentSearchHighlightTest {

    @Test
    fun `the snippet gets ellipses at both ends and collapsed whitespace`() {
        assertEquals("…cláusula de rescisão…", formatDocumentSnippet("  cláusula\n de   rescisão "))
    }

    @Test
    fun `an empty or blank snippet becomes no snippet`() {
        assertNull(formatDocumentSnippet(null))
        assertNull(formatDocumentSnippet(""))
        assertNull(formatDocumentSnippet(" \n "))
    }

    @Test
    fun `a search result carries the formatted snippet`() {
        assertEquals("…linha um…", DocumentSearchResultDto(fileId = 1, snippet = "linha um").toListItem().snippet)
    }

    @Test
    fun `terms are split by whitespace without accents or case`() {
        assertEquals(listOf("rescisao", "contrato"), searchTermsOf("  Rescisão   CONTRATO "))
        assertEquals(emptyList<String>(), searchTermsOf("   "))
    }

    @Test
    fun `every term matches ignoring accents and case and keeps the original positions`() {
        val text = "…Cláusula de RESCISÃO do contrato…"

        val ranges = searchMatchRanges(text, searchTermsOf("rescisao contrato"))

        assertEquals(listOf("RESCISÃO", "contrato"), ranges.map { text.substring(it) })
    }

    @Test
    fun `repeated and adjacent matches merge into runs`() {
        val text = "aaa ba"

        assertEquals(listOf(0..2, 5..5), searchMatchRanges(text, listOf("a")))
    }

    @Test
    fun `no text or no terms means no highlight`() {
        assertEquals(emptyList<IntRange>(), searchMatchRanges("", listOf("a")))
        assertEquals(emptyList<IntRange>(), searchMatchRanges("contrato", emptyList()))
        assertEquals(emptyList<IntRange>(), searchMatchRanges("contrato", listOf("iptu")))
    }
}
