// Package hiddensystem recognizes the operating-system bookkeeping entries
// that are never user content and are kept out of indexing, watching and
// watch-folder imports.
package hiddensystem

import "strings"

var hiddenSystemNames = map[string]bool{
	"desktop.ini":               true,
	"thumbs.db":                 true,
	".ds_store":                 true,
	"$recycle.bin":              true,
	"system volume information": true,
}

// IsHiddenSystemName reports whether a file or folder base name is an
// operating-system bookkeeping entry, ignoring letter case.
func IsHiddenSystemName(baseName string) bool {
	return hiddenSystemNames[strings.ToLower(baseName)]
}
