package files

import (
	"errors"
	"os"
	"time"
)

// HasUploadActivitySince reports whether any resumable upload session recorded
// activity at or after since. Unreadable sessions and invalid ids are ignored;
// a missing sessions directory means no activity.
func HasUploadActivitySince(since time.Time) (bool, error) {
	sessionEntries, err := os.ReadDir(uploadSessionsRootDir())
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, sessionEntry := range sessionEntries {
		if !sessionEntry.IsDir() || !isValidUploadID(sessionEntry.Name()) {
			continue
		}
		session, loadErr := loadUploadSession(sessionEntry.Name())
		if loadErr != nil {
			continue
		}
		if !session.LastActivityAt.Before(since) {
			return true, nil
		}
	}
	return false, nil
}
