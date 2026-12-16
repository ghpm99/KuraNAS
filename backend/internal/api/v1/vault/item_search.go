package vault

import (
	"strings"
	"unicode"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

func foldForSearch(text string) string {
	withoutAccents := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	folded, _, err := transform.String(withoutAccents, text)
	if err != nil {
		folded = text
	}
	return strings.ToLower(folded)
}

func doesItemMatchQuery(content ItemContent, foldedQuery string) bool {
	if foldedQuery == "" {
		return true
	}
	for _, searchableField := range []string{content.Title, content.Username, content.URL} {
		if strings.Contains(foldForSearch(searchableField), foldedQuery) {
			return true
		}
	}
	return false
}
