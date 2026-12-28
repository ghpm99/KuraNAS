package systemmonitor

import (
	"fmt"
	"io/fs"
	"os"
	"syscall"
	"testing"

	"nas-go/api/internal/roots"
)

func diskFailureCode(t *testing.T) syscall.Errno {
	t.Helper()
	for code := range diskFailureCodes {
		return code
	}
	t.Fatal("no disk failure code")
	return 0
}

func TestDiskWatchRecordsOnlyDiskFailures(t *testing.T) {
	fixture := newRecorderFixture(t)
	watch := &diskWatch{recorder: fixture.recorder, now: fixture.clock.now}
	watch.ObserveError(&fs.PathError{Op: "open", Path: "/photos/a.jpg", Err: syscall.ENOENT})
	watch.ObserveError(&fs.PathError{Op: "open", Path: "/photos/a.jpg", Err: syscall.EACCES})
	watch.ObserveError(diskFailureCode(t))
	fixture.recorder.Flush()
	if saved := fixture.repository.saved(KindDiskError); len(saved) != 0 {
		t.Fatalf("missing files are not disk errors, got %d", len(saved))
	}

	watch.ObserveError(fmt.Errorf("thumbnail: %w", &fs.PathError{Op: "read", Path: "/photos/a.jpg", Err: diskFailureCode(t)}))
	watch.ObserveError(&os.LinkError{Op: "rename", Old: "/photos/a", New: "/photos/b", Err: diskFailureCode(t)})
	fixture.recorder.Flush()
	saved := fixture.repository.saved(KindDiskError)
	if len(saved) != 1 || saved[0].incident.OccurrenceCount != 2 {
		t.Fatalf("expected one grouped incident, got %+v", saved)
	}
}

func TestDiskWatchFollowsMissingVolumes(t *testing.T) {
	fixture := newRecorderFixture(t)
	watch := &diskWatch{recorder: fixture.recorder, now: fixture.clock.now}
	photos := roots.Root{Label: "Fotos", Path: "/photos"}
	watch.ObserveRoots(nil, []roots.Root{photos})
	watch.ObserveRoots(nil, []roots.Root{photos})
	fixture.recorder.Flush()
	saved := fixture.repository.saved(KindVolumeMissing)
	if len(saved) != 1 || saved[0].incident.EndedAt != nil || len(fixture.notifier.sent) != 1 {
		t.Fatalf("expected one ongoing incident and one notification, got %+v", saved)
	}

	watch.ObserveRoots([]roots.Root{photos}, nil)
	fixture.recorder.Flush()
	if saved := fixture.repository.saved(KindVolumeMissing); saved[0].incident.EndedAt == nil {
		t.Fatal("the incident should end when the volume returns")
	}
}
