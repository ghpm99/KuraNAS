package watcher

import (
	"errors"
	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
	"os"
	"path/filepath"
	"testing"
)

func registerAvailableRoot(t *testing.T) string {
	t.Helper()
	rootDir := t.TempDir()
	if err := storagevolume.InitializeRoot(rootDir); err != nil {
		t.Fatalf("initialize root marker: %v", err)
	}
	roots.Set([]roots.Root{{ID: 1, Path: rootDir, Label: "Principal", Enabled: true}})
	t.Cleanup(roots.Reset)
	return rootDir
}

func TestMoveToLibraryMovesAndRenamesOnConflict(t *testing.T) {
	sourceDir := t.TempDir()
	libraryDir := registerAvailableRoot(t)

	sourcePath := filepath.Join(sourceDir, "example.jpg")
	if err := os.WriteFile(sourcePath, []byte("payload"), 0644); err != nil {
		t.Fatalf("write source file: %v", err)
	}
	if err := os.WriteFile(filepath.Join(libraryDir, "example.jpg"), []byte("existing"), 0644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}

	movedPath, err := MoveToLibrary(ScannedFile{SourcePath: sourcePath}, libraryDir)
	if err != nil {
		t.Fatalf("MoveToLibrary returned error: %v", err)
	}

	if movedPath == filepath.Join(libraryDir, "example.jpg") {
		t.Fatalf("expected conflict suffix in destination path, got %s", movedPath)
	}
	if _, err := os.Stat(movedPath); err != nil {
		t.Fatalf("expected moved file to exist: %v", err)
	}
	if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
		t.Fatalf("expected source file to be removed")
	}
}

func TestMoveToLibraryCreatesMissingLibraryDir(t *testing.T) {
	sourceDir := t.TempDir()
	libraryDir := filepath.Join(registerAvailableRoot(t), "images", "library")

	sourcePath := filepath.Join(sourceDir, "photo.jpg")
	if err := os.WriteFile(sourcePath, []byte("payload"), 0644); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	movedPath, err := MoveToLibrary(ScannedFile{SourcePath: sourcePath}, libraryDir)
	if err != nil {
		t.Fatalf("MoveToLibrary returned error: %v", err)
	}
	if movedPath != filepath.Join(libraryDir, "photo.jpg") {
		t.Fatalf("expected destination without suffix, got %s", movedPath)
	}
	if _, err := os.Stat(movedPath); err != nil {
		t.Fatalf("expected moved file to exist: %v", err)
	}
}

func TestResolveFileConflictWalksUntilFreeName(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "doc.txt")
	for _, name := range []string{"doc.txt", "doc_1.txt"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	resolved, err := resolveFileConflict(target)
	if err != nil {
		t.Fatalf("resolveFileConflict returned error: %v", err)
	}
	if resolved != filepath.Join(dir, "doc_2.txt") {
		t.Fatalf("expected doc_2.txt, got %s", resolved)
	}
}

func TestMoveToLibraryKeepsFileWhenLibraryRootIsDisconnected(t *testing.T) {
	sourceDir := t.TempDir()
	disconnectedRoot := filepath.Join(t.TempDir(), "unplugged-drive")
	roots.Set([]roots.Root{{ID: 2, Path: disconnectedRoot, Label: "Externo", Enabled: true}})
	t.Cleanup(roots.Reset)
	libraryDir := filepath.Join(disconnectedRoot, "Imagens")

	sourcePath := filepath.Join(sourceDir, "photo.jpg")
	if err := os.WriteFile(sourcePath, []byte("payload"), 0644); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	_, err := MoveToLibrary(ScannedFile{SourcePath: sourcePath}, libraryDir)
	if !errors.Is(err, errLibraryRootUnavailable) {
		t.Fatalf("expected library root unavailable error, got %v", err)
	}
	if _, statErr := os.Stat(sourcePath); statErr != nil {
		t.Fatalf("the file must stay in the watch folder: %v", statErr)
	}
	if _, statErr := os.Stat(disconnectedRoot); !os.IsNotExist(statErr) {
		t.Fatalf("no folder may be created on the disconnected volume")
	}
}

func TestMoveToLibraryRefusesLibraryOutsideEveryRoot(t *testing.T) {
	registerAvailableRoot(t)
	sourcePath := filepath.Join(t.TempDir(), "photo.jpg")
	if err := os.WriteFile(sourcePath, []byte("payload"), 0644); err != nil {
		t.Fatalf("write source file: %v", err)
	}

	_, err := MoveToLibrary(ScannedFile{SourcePath: sourcePath}, filepath.Join(t.TempDir(), "Imagens"))
	if !errors.Is(err, errLibraryRootUnavailable) {
		t.Fatalf("expected library root unavailable error, got %v", err)
	}
}

func forceCrossVolumeMove(t *testing.T) {
	t.Helper()
	renameWithinVolume = func(string, string) error { return errors.New("invalid cross-device link") }
	t.Cleanup(func() { renameWithinVolume = os.Rename })
}

func TestMoveFileAcrossVolumesCopiesThenRemovesSource(t *testing.T) {
	forceCrossVolumeMove(t)
	sourcePath := filepath.Join(t.TempDir(), "video.mp4")
	if err := os.WriteFile(sourcePath, []byte("full-video-payload"), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	targetDir := t.TempDir()
	targetPath := filepath.Join(targetDir, "video.mp4")

	if err := moveFile(sourcePath, targetPath); err != nil {
		t.Fatalf("moveFile returned error: %v", err)
	}

	copiedContent, err := os.ReadFile(targetPath)
	if err != nil || string(copiedContent) != "full-video-payload" {
		t.Fatalf("expected the full content at the target, got %q (%v)", copiedContent, err)
	}
	if _, err := os.Stat(sourcePath); !os.IsNotExist(err) {
		t.Fatalf("the source must be removed after a verified copy")
	}
	assertNoPartialLeft(t, targetDir)
}

func TestMoveFileAcrossVolumesKeepsSourceWhenTargetIsNotWritable(t *testing.T) {
	forceCrossVolumeMove(t)
	sourcePath := filepath.Join(t.TempDir(), "video.mp4")
	if err := os.WriteFile(sourcePath, []byte("payload"), 0644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	missingTargetDir := filepath.Join(t.TempDir(), "missing")

	if err := moveFile(sourcePath, filepath.Join(missingTargetDir, "video.mp4")); err == nil {
		t.Fatalf("expected an error when the partial copy cannot be created")
	}
	if _, err := os.Stat(sourcePath); err != nil {
		t.Fatalf("the source must stay when the copy fails: %v", err)
	}
}

func TestVerifyCopyRejectsShortCopy(t *testing.T) {
	err := verifyCopy(10, 20, nil, nil)
	if !errors.Is(err, errIncompleteCopy) {
		t.Fatalf("a copy shorter than the source must be rejected, got %v", err)
	}
}

func TestVerifyCopyReportsCopyAndCloseErrors(t *testing.T) {
	if err := verifyCopy(0, 0, errors.New("disk full"), nil); err == nil {
		t.Fatalf("a copy error must be reported")
	}
	if err := verifyCopy(0, 0, nil, errors.New("close failed")); err == nil {
		t.Fatalf("a close error must be reported")
	}
	if err := verifyCopy(5, 5, nil, nil); err != nil {
		t.Fatalf("a complete copy must pass, got %v", err)
	}
}

func assertNoPartialLeft(t *testing.T, targetDir string) {
	t.Helper()
	partialCopies, err := filepath.Glob(filepath.Join(targetDir, ".watch-import-*.part"))
	if err != nil {
		t.Fatalf("glob partial copies: %v", err)
	}
	if len(partialCopies) != 0 {
		t.Fatalf("no partial copy may remain, found %v", partialCopies)
	}
}
