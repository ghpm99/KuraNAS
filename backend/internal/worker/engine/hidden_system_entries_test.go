package engine

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/files"
	jobs "nas-go/api/internal/api/v1/jobs"
)

func writeHiddenSystemEntries(t *testing.T, root string) {
	t.Helper()
	for _, hiddenDir := range []string{"$RECYCLE.BIN", "System Volume Information"} {
		if err := os.MkdirAll(filepath.Join(root, hiddenDir), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(root, hiddenDir, "inside.jpg"), []byte("img"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for _, hiddenFile := range []string{"Thumbs.db", "desktop.ini", ".DS_Store"} {
		if err := os.WriteFile(filepath.Join(root, hiddenFile), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func isHiddenSystemTestPath(path string) bool {
	for _, hiddenName := range []string{"$RECYCLE.BIN", "System Volume Information", "Thumbs.db", "desktop.ini", ".DS_Store"} {
		if strings.Contains(path, hiddenName) {
			return true
		}
	}
	return false
}

func TestDiffStepSkipsHiddenSystemEntries(t *testing.T) {
	root := t.TempDir()
	mountStorageRoot(t, root)
	writeHiddenSystemEntries(t, root)
	if err := os.WriteFile(filepath.Join(root, "foto.jpg"), []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}
	persistedPaths := []string{}
	filesService := &workerFilesServiceMock{createFileFn: func(fileDto files.FileDto) (files.FileDto, error) {
		persistedPaths = append(persistedPaths, fileDto.Path)
		return fileDto, nil
	}}
	repository := newFakeJobsRepository()
	context := &WorkerContext{FilesService: filesService, JobOrchestrator: NewJobOrchestrator(repository, nil)}
	payload, _ := marshalPayload(StepFilePayload{Path: root})

	if err := executeDiffAgainstDBStep(context, jobs.StepModel{Payload: payload}); err != nil {
		t.Fatalf("diff: %v", err)
	}

	if len(repository.jobs) != 1 {
		t.Fatalf("only the photo must be enqueued, got %d jobs", len(repository.jobs))
	}
	for _, step := range repository.steps {
		stepPayload, _ := decodeStepPayload(step.Payload)
		if isHiddenSystemTestPath(stepPayload.Path) {
			t.Fatalf("hidden system entry must not be enqueued: %q", stepPayload.Path)
		}
	}
	for _, persistedPath := range persistedPaths {
		if isHiddenSystemTestPath(persistedPath) {
			t.Fatalf("hidden system folder must not get a row: %q", persistedPath)
		}
	}
}

func TestRecursiveWatcherIgnoresHiddenSystemEntries(t *testing.T) {
	root := t.TempDir()
	watcher, err := newRecursiveWatcher(root, nil)
	if err != nil {
		t.Fatalf("newRecursiveWatcher: %v", err)
	}
	defer watcher.Close()

	writeHiddenSystemEntries(t, root)
	photoPath := filepath.Join(root, "foto.jpg")
	if err := os.WriteFile(photoPath, []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}

	seen := collectEventsUntil(t, watcher, map[string]bool{photoPath: true}, 2*time.Second)
	if !seen[photoPath] {
		t.Fatalf("the photo event must arrive, saw %v", seen)
	}
	extra := collectEventsUntil(t, watcher, map[string]bool{"never": true}, 300*time.Millisecond)
	for path := range seen {
		if isHiddenSystemTestPath(path) {
			t.Fatalf("hidden system entry must not be emitted: %q", path)
		}
	}
	for path := range extra {
		if isHiddenSystemTestPath(path) {
			t.Fatalf("hidden system entry must not be emitted: %q", path)
		}
	}
}

func TestRecursiveWatcherDoesNotWatchExistingHiddenSystemFolders(t *testing.T) {
	root := t.TempDir()
	writeHiddenSystemEntries(t, root)
	watcher, err := newRecursiveWatcher(root, nil)
	if err != nil {
		t.Fatalf("newRecursiveWatcher: %v", err)
	}
	defer watcher.Close()

	for _, watchedPath := range watcher.watcher.WatchList() {
		if isHiddenSystemTestPath(watchedPath) {
			t.Fatalf("hidden system folder must not be watched: %q", watchedPath)
		}
	}
}
