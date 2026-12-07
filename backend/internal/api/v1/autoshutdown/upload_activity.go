package autoshutdown

import (
	"errors"
	"time"
)

const postponedUploadKey = "AUTO_SHUTDOWN_POSTPONED_UPLOAD"

// RecentUploadActivityWindow is how recent an upload session's last activity
// must be for the upload to count as in progress.
const RecentUploadActivityWindow = 2 * time.Minute

// UploadActivityChecker reports whether an upload domain had activity at or
// after since.
type UploadActivityChecker func(since time.Time) (bool, error)

// UploadActivity is the ActivitySource that reports file uploads with recent
// activity across the upload domains.
type UploadActivity struct {
	checkers []UploadActivityChecker
	window   time.Duration
}

func NewUploadActivity(window time.Duration, checkers ...UploadActivityChecker) *UploadActivity {
	return &UploadActivity{checkers: checkers, window: window}
}

// ActiveReasonKey is active when any checker finds activity within the window.
// A checker error is returned only when no checker found activity.
func (a *UploadActivity) ActiveReasonKey(now time.Time) (string, bool, error) {
	since := now.Add(-a.window)
	var checkerErrors []error
	for _, checker := range a.checkers {
		isActive, err := checker(since)
		if err != nil {
			checkerErrors = append(checkerErrors, err)
			continue
		}
		if isActive {
			return postponedUploadKey, true, nil
		}
	}
	return "", false, errors.Join(checkerErrors...)
}
