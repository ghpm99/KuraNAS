package watcher

import (
	"path/filepath"
	"testing"
	"time"
)

type manualClock struct{ current time.Time }

func (clock *manualClock) now() time.Time { return clock.current }

func (clock *manualClock) advance(duration time.Duration) {
	clock.current = clock.current.Add(duration)
}

func newTrackerWithClock() (*fileStabilityTracker, *manualClock) {
	clock := &manualClock{current: time.Date(2026, 12, 4, 10, 0, 0, 0, time.UTC)}
	tracker := newFileStabilityTracker()
	tracker.now = clock.now
	return tracker, clock
}

func TestStabilityTrackerFirstSightingIsNeverStable(t *testing.T) {
	tracker, _ := newTrackerWithClock()
	if tracker.isStable("/watch/a.jpg", 10, time.Unix(100, 0)) {
		t.Fatalf("a file seen for the first time must wait for the stability window")
	}
}

func TestStabilityTrackerUnchangedAfterWindowIsStable(t *testing.T) {
	tracker, clock := newTrackerWithClock()
	modTime := time.Unix(100, 0)
	tracker.isStable("/watch/a.jpg", 10, modTime)

	clock.advance(9 * time.Second)
	if tracker.isStable("/watch/a.jpg", 10, modTime) {
		t.Fatalf("unchanged for less than 10 s must not be stable")
	}
	clock.advance(time.Second)
	if !tracker.isStable("/watch/a.jpg", 10, modTime) {
		t.Fatalf("unchanged for 10 s must be stable")
	}
}

func TestStabilityTrackerGrowingFileRestartsWindow(t *testing.T) {
	tracker, clock := newTrackerWithClock()
	modTime := time.Unix(100, 0)
	tracker.isStable("/watch/big.mp4", 10, modTime)

	clock.advance(time.Minute)
	if tracker.isStable("/watch/big.mp4", 20, modTime.Add(time.Minute)) {
		t.Fatalf("a file still growing must not be stable")
	}
	clock.advance(5 * time.Second)
	if tracker.isStable("/watch/big.mp4", 20, modTime.Add(time.Minute)) {
		t.Fatalf("the window restarts after the last change")
	}
	clock.advance(5 * time.Second)
	if !tracker.isStable("/watch/big.mp4", 20, modTime.Add(time.Minute)) {
		t.Fatalf("10 s after the last change the file is stable")
	}
}

func TestStabilityTrackerForgetsOnlyUnseenPathsOfTheFolder(t *testing.T) {
	tracker, _ := newTrackerWithClock()
	watchedFolder := filepath.Join("/watch", "camera")
	keptPath := filepath.Join(watchedFolder, "kept.jpg")
	gonePath := filepath.Join(watchedFolder, "gone.jpg")
	otherFolderPath := filepath.Join("/watch", "other", "x.jpg")
	for _, path := range []string{keptPath, gonePath, otherFolderPath} {
		tracker.isStable(path, 1, time.Unix(1, 0))
	}

	tracker.forgetUnder(watchedFolder, map[string]bool{keptPath: true})

	if _, isTracked := tracker.observations[gonePath]; isTracked {
		t.Fatalf("a path no longer present in the folder must be forgotten")
	}
	if _, isTracked := tracker.observations[keptPath]; !isTracked {
		t.Fatalf("a path still present must keep its observation")
	}
	if _, isTracked := tracker.observations[otherFolderPath]; !isTracked {
		t.Fatalf("paths of other watch folders must be untouched")
	}
}
