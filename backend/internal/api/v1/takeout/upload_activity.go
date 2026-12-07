package takeout

import (
	"errors"
	"os"
	"time"
)

// HasUploadActivitySince reports whether any in-progress Takeout upload
// session was updated at or after since. Completed and unreadable sessions are
// ignored; a missing sessions directory means no activity.
func (s *Service) HasUploadActivitySince(since time.Time) (bool, error) {
	sessionEntries, err := os.ReadDir(UploadSessionsRootDir())
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, sessionEntry := range sessionEntries {
		if !sessionEntry.IsDir() {
			continue
		}
		session, loadErr := s.loadTakeoutUploadSession(sessionEntry.Name())
		if loadErr != nil || session.isCompleted() {
			continue
		}
		if !session.LastUpdatedAt.Before(since) {
			return true, nil
		}
	}
	return false, nil
}
