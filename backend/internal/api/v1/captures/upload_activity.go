package captures

import (
	"errors"
	"os"
	"time"
)

// HasUploadActivitySince reports whether any capture upload session was
// updated at or after since. Unreadable sessions and invalid ids are ignored;
// a missing staging directory means no activity.
func (s *Service) HasUploadActivitySince(since time.Time) (bool, error) {
	sessionEntries, err := os.ReadDir(s.captureUploadRootDir())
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
		session, loadErr := s.loadCaptureUploadSession(sessionEntry.Name())
		if loadErr != nil {
			continue
		}
		if !session.LastUpdatedAt.Before(since) {
			return true, nil
		}
	}
	return false, nil
}
