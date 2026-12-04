// Package runfailure classifies why one item of a backup or tiering run failed
// and bounds how many failures a run keeps for display.
package runfailure

import (
	"errors"
	"io/fs"
	"syscall"

	"nas-go/api/internal/storagevolume"
)

const (
	ReasonNoSpace          = "RUN_FAILURE_REASON_NO_SPACE"
	ReasonPermissionDenied = "RUN_FAILURE_REASON_PERMISSION_DENIED"
	ReasonMissing          = "RUN_FAILURE_REASON_MISSING"
	ReasonChecksum         = "RUN_FAILURE_REASON_CHECKSUM"
	ReasonUnavailable      = "RUN_FAILURE_REASON_UNAVAILABLE"
	ReasonUnknown          = "RUN_FAILURE_REASON_UNKNOWN"
)

// MaxFailedItems caps how many FailedItem entries one run keeps; the full
// count stays in the run's Failures counter.
const MaxFailedItems = 50

// ErrChecksumMismatch marks a copy whose written bytes differ from the source.
var ErrChecksumMismatch = errors.New("checksum mismatch after copy")

// FailedItem is one path a run could not process and the i18n key of why.
type FailedItem struct {
	Path      string `json:"path"`
	ReasonKey string `json:"reason_key"`
}

// ReasonKeyFor maps an error to the i18n key describing why an item failed.
func ReasonKeyFor(err error) string {
	switch {
	case errors.Is(err, storagevolume.ErrVolumeUnavailable):
		return ReasonUnavailable
	case errors.Is(err, syscall.ENOSPC):
		return ReasonNoSpace
	case errors.Is(err, fs.ErrPermission):
		return ReasonPermissionDenied
	case errors.Is(err, fs.ErrNotExist):
		return ReasonMissing
	case errors.Is(err, ErrChecksumMismatch):
		return ReasonChecksum
	default:
		return ReasonUnknown
	}
}

// Append adds a failed item unless the cap is already reached.
func Append(failedItems []FailedItem, path string, err error) []FailedItem {
	if len(failedItems) >= MaxFailedItems {
		return failedItems
	}
	return append(failedItems, FailedItem{Path: path, ReasonKey: ReasonKeyFor(err)})
}
