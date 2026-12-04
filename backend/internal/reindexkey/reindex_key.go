// Package reindexkey builds the scope keys that identify a reindex job, so the
// indexing endpoint and the storage roots domain deduplicate the same job.
package reindexkey

import "fmt"

// All is the key of a reindex covering every enabled root.
const All = "all"

// ForRoot is the key of a reindex of one storage root.
func ForRoot(rootID int) string {
	return fmt.Sprintf("root:%d", rootID)
}

// ForFolder is the key of a reindex of one indexed folder.
func ForFolder(folderID int) string {
	return fmt.Sprintf("folder:%d", folderID)
}
