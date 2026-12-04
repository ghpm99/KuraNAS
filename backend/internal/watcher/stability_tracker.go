package watcher

import (
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const stableFileWindow = 10 * time.Second

type fileObservation struct {
	size       int64
	modTime    time.Time
	observedAt time.Time
}

type fileStabilityTracker struct {
	mu           sync.Mutex
	observations map[string]fileObservation
	stableAfter  time.Duration
	now          func() time.Time
}

func newFileStabilityTracker() *fileStabilityTracker {
	return &fileStabilityTracker{
		observations: make(map[string]fileObservation),
		stableAfter:  stableFileWindow,
		now:          time.Now,
	}
}

func (tracker *fileStabilityTracker) isStable(path string, size int64, modTime time.Time) bool {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	currentTime := tracker.now()
	previous, wasObserved := tracker.observations[path]
	isUnchanged := wasObserved && previous.size == size && previous.modTime.Equal(modTime)
	if !isUnchanged {
		tracker.observations[path] = fileObservation{size: size, modTime: modTime, observedAt: currentTime}
		return false
	}
	return currentTime.Sub(previous.observedAt) >= tracker.stableAfter
}

func (tracker *fileStabilityTracker) forgetUnder(folderPath string, seenPaths map[string]bool) {
	tracker.mu.Lock()
	defer tracker.mu.Unlock()

	folderPrefix := filepath.Clean(folderPath) + string(filepath.Separator)
	for path := range tracker.observations {
		if strings.HasPrefix(path, folderPrefix) && !seenPaths[path] {
			delete(tracker.observations, path)
		}
	}
}
