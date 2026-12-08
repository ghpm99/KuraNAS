package updater

import (
	"errors"
	"io/fs"
)

var errUpdateExtractFailed = errors.New("update package could not be extracted")

// failureTranslationKey classifies an extract/apply error into the i18n key
// describing why the update failed. The second result is false when the error
// has no specific reason.
func failureTranslationKey(err error) (string, bool) {
	switch {
	case isDiskFullError(err):
		return "ERROR_UPDATE_DISK_FULL", true
	case errors.Is(err, errUpdateExtractFailed):
		return "ERROR_UPDATE_EXTRACT", true
	case errors.Is(err, fs.ErrPermission):
		return "ERROR_UPDATE_PERMISSION", true
	}
	return "", false
}
