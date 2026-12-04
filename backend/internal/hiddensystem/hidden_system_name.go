// Package hiddensystem recognizes the operating-system bookkeeping entries
// that are never user content and are kept out of indexing, watching and
// watch-folder imports.
package hiddensystem

import (
	"path/filepath"
	"strings"
)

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

// HasHiddenSystemSegment reports whether any folder or file name along path is
// an operating-system bookkeeping entry, so the whole entry stays out of the index.
func HasHiddenSystemSegment(path string) bool {
	for _, segment := range strings.Split(filepath.ToSlash(filepath.Clean(path)), "/") {
		if IsHiddenSystemName(segment) {
			return true
		}
	}
	return false
}
