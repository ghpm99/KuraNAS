package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nas-go/api/internal/api/v1/files"
	jobs "nas-go/api/internal/api/v1/jobs"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/pkg/utils"
)

type unavailableRootCase struct {
	name string
	path string
}

func unavailableRootCases(t *testing.T) []unavailableRootCase {
	t.Helper()
	emptyMountPoint := t.TempDir()
	missingRoot := filepath.Join(t.TempDir(), "gone")
	notADirectory := filepath.Join(t.TempDir(), "file.txt")
	if err := os.WriteFile(notADirectory, []byte("x"), 0o644); err != nil {
		t.Fatalf("write file: %v", err)
	}
	roots.Set([]roots.Root{
		{ID: 1, Path: emptyMountPoint, Label: "Vazio", Enabled: true},
		{ID: 2, Path: missingRoot, Label: "Ausente", Enabled: true},
		{ID: 3, Path: notADirectory, Label: "Arquivo", Enabled: true},
	})
	t.Cleanup(roots.Reset)
	return []unavailableRootCase{
		{"empty mount point", emptyMountPoint},
		{"missing folder", missingRoot},
		{"not a directory", notADirectory},
	}
}

func TestMarkDeletedStepSkipsUnavailableRootWithoutTouchingRows(t *testing.T) {
	for _, tc := range unavailableRootCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			listed := false
			updated := false
			filesService := &workerFilesServiceMock{
				getByPathPrefixFn: func(prefix string, page int, pageSize int) (utils.PaginationResponse[files.FileDto], error) {
					listed = true
					return utils.PaginationResponse[files.FileDto]{}, nil
				},
				updateFileFn: func(file files.FileDto) (bool, error) {
					updated = true
					return true, nil
				},
			}
			payload, _ := marshalPayload(StepFilePayload{Path: tc.path})

			err := executeMarkDeletedStep(&WorkerContext{FilesService: filesService}, jobs.StepModel{Payload: payload})

			if !errors.Is(err, ErrStepSkipped) {
				t.Fatalf("expected ErrStepSkipped, got %v", err)
			}
			if listed || updated {
				t.Fatalf("unavailable root must not be listed or updated (listed=%v updated=%v)", listed, updated)
			}
		})
	}
}

func TestDiffStepSkipsUnavailableRootWithoutWalking(t *testing.T) {
	for _, tc := range unavailableRootCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			statLookups := 0
			filesService := &workerFilesServiceMock{
				getFileStatByPathFn: func(path string) (files.FileStat, bool, error) {
					statLookups++
					return files.FileStat{}, false, nil
				},
			}
			repository := newFakeJobsRepository()
			context := &WorkerContext{FilesService: filesService, JobOrchestrator: NewJobOrchestrator(repository, nil)}
			payload, _ := marshalPayload(StepFilePayload{Path: tc.path})

			err := executeDiffAgainstDBStep(context, jobs.StepModel{Payload: payload})

			if !errors.Is(err, ErrStepSkipped) {
				t.Fatalf("expected ErrStepSkipped, got %v", err)
			}
			if statLookups != 0 || len(repository.jobs) != 0 {
				t.Fatalf("unavailable root must not be walked (lookups=%d jobs=%d)", statLookups, len(repository.jobs))
			}
		})
	}
}

func TestScanStepSkipsUnavailableRoot(t *testing.T) {
	for _, tc := range unavailableRootCases(t) {
		t.Run(tc.name, func(t *testing.T) {
			payload, _ := marshalPayload(StepFilePayload{Path: tc.path})

			err := executeScanFilesystemStep(&WorkerContext{}, jobs.StepModel{Payload: payload})

			if !errors.Is(err, ErrStepSkipped) {
				t.Fatalf("expected ErrStepSkipped, got %v", err)
			}
		})
	}
}

func TestDiffStepDoesNotEnqueueMarkerFiles(t *testing.T) {
	root := t.TempDir()
	mountStorageRoot(t, root)
	if err := os.WriteFile(filepath.Join(root, storagevolume.MarkerFileName), []byte("kuranas\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "foto.jpg"), []byte("img"), 0o644); err != nil {
		t.Fatal(err)
	}
	filesService := &workerFilesServiceMock{}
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
		if storagevolume.IsMarkerFile(filepath.Base(stepPayload.Path)) {
			t.Fatalf("marker file must not be enqueued: %q", stepPayload.Path)
		}
	}
}

func TestDispatchWatcherChangesIgnoresMarkerFiles(t *testing.T) {
	root := t.TempDir()
	mountStorageRoot(t, root)
	presentMarker := filepath.Join(root, storagevolume.RootMarkerFileName)
	removedMarker := filepath.Join(root, storagevolume.MarkerFileName)
	repository := newFakeJobsRepository()
	context := &WorkerContext{JobOrchestrator: NewJobOrchestrator(repository, nil)}

	dispatchWatcherChanges(context, root, []string{presentMarker, removedMarker})

	if len(repository.jobs) != 0 {
		t.Fatalf("marker changes must not enqueue jobs, got %d", len(repository.jobs))
	}
}
