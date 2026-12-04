package storagepath

import (
	"errors"
	"net/http"

	"nas-go/api/pkg/i18n"
)

// ResponseFor maps a storage path validation error to its HTTP status and
// translated message. isStoragePathError is false for any other error.
func ResponseFor(err error) (status int, message string, isStoragePathError bool) {
	var overlap *OverlapError
	if errors.As(err, &overlap) {
		return http.StatusConflict, overlapMessage(overlap.Area), true
	}
	switch {
	case errors.Is(err, ErrPathEmpty):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_EMPTY"), true
	case errors.Is(err, ErrPathRelative):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_RELATIVE"), true
	case errors.Is(err, ErrPathMissing):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_MISSING"), true
	case errors.Is(err, ErrPathNotDirectory):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_NOT_DIRECTORY"), true
	case errors.Is(err, ErrPathNotReadable):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_NOT_READABLE"), true
	case errors.Is(err, ErrPathNotWritable):
		return http.StatusBadRequest, i18n.GetMessage("STORAGE_PATH_NOT_WRITABLE"), true
	}
	return 0, "", false
}

func overlapMessage(area Area) string {
	switch area.Kind {
	case AreaColdTier:
		return i18n.GetMessage("STORAGE_PATH_OVERLAPS_COLD_TIER")
	case AreaBackupDestination:
		return i18n.GetMessage("STORAGE_PATH_OVERLAPS_BACKUP_DESTINATION")
	case AreaWatchFolder:
		return i18n.GetMessage("STORAGE_PATH_OVERLAPS_WATCH_FOLDER")
	}
	return i18n.Translate("STORAGE_PATH_OVERLAPS_ROOT", area.Label)
}
