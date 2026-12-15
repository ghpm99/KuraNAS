package com.kuranas.android.feature.documents.ui

import java.text.Normalizer

private const val ELLIPSIS = "…"
private val COMBINING_MARKS = Regex("\\p{Mn}+")
private val WHITESPACE_RUN = Regex("\\s+")

internal fun formatDocumentSnippet(rawSnippet: String?): String? {
    val snippetText = rawSnippet.orEmpty().replace(WHITESPACE_RUN, " ").trim()
    if (snippetText.isEmpty()) return null
    return "$ELLIPSIS$snippetText$ELLIPSIS"
}

private fun foldForSearch(text: String): String =
    COMBINING_MARKS.replace(Normalizer.normalize(text, Normalizer.Form.NFD), "").lowercase()

internal fun searchTermsOf(query: String): List<String> =
    foldForSearch(query).split(WHITESPACE_RUN).filter { it.isNotEmpty() }

internal fun searchMatchRanges(text: String, terms: List<String>): List<IntRange> {
    if (text.isEmpty() || terms.isEmpty()) return emptyList()
    val foldedText = StringBuilder()
    val originalIndexByFoldedOffset = mutableListOf<Int>()
    text.forEachIndexed { originalIndex, character ->
        val foldedCharacter = foldForSearch(character.toString())
        repeat(foldedCharacter.length) { originalIndexByFoldedOffset.add(originalIndex) }
        foldedText.append(foldedCharacter)
    }
    val isMatched = BooleanArray(text.length)
    terms.forEach { term ->
        var matchStart = foldedText.indexOf(term)
        while (matchStart >= 0) {
            (matchStart until matchStart + term.length).forEach { isMatched[originalIndexByFoldedOffset[it]] = true }
            matchStart = foldedText.indexOf(term, matchStart + term.length)
        }
    }
    return matchedRuns(isMatched)
}

private fun matchedRuns(isMatched: BooleanArray): List<IntRange> {
    val runs = mutableListOf<IntRange>()
    var runStart = -1
    isMatched.forEachIndexed { index, matched ->
        if (matched && runStart < 0) runStart = index
        if (!matched && runStart >= 0) {
            runs.add(runStart until index)
            runStart = -1
        }
    }
    if (runStart >= 0) runs.add(runStart until isMatched.size)
    return runs
}
