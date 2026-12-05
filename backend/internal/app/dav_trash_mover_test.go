package app

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/trash"
)

type fakeIndexedFiles struct {
	filesByPath   map[string]files.FileDto
	lookupError   error
	deletedIDs    []int
	deletedForced []bool
}

func (fake *fakeIndexedFiles) GetFileByNameAndPath(name string, path string) (files.FileDto, error) {
	if fake.lookupError != nil {
		return files.FileDto{}, fake.lookupError
	}
	indexedFile, found := fake.filesByPath[path]
	if !found {
		return files.FileDto{}, sql.ErrNoRows
	}
	return indexedFile, nil
}

func (fake *fakeIndexedFiles) DeleteFileFromDisk(id int, permanent bool) error {
	fake.deletedIDs = append(fake.deletedIDs, id)
	fake.deletedForced = append(fake.deletedForced, permanent)
	return nil
}

type fakeTrashBin struct {
	trash.ServiceInterface
	trashedPaths []string
	trashedSizes []int64
}

func (fake *fakeTrashBin) MoveToTrash(originalPath string, size int64) error {
	fake.trashedPaths = append(fake.trashedPaths, originalPath)
	fake.trashedSizes = append(fake.trashedSizes, size)
	return nil
}

func TestDavTrashMoverUsesFilesServiceForIndexedEntry(t *testing.T) {
	indexed := &fakeIndexedFiles{filesByPath: map[string]files.FileDto{"/data/a.txt": {ID: 7}}}
	bin := &fakeTrashBin{}

	err := newDavTrashMover(indexed, bin).MoveToTrash("/data/a.txt")

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(indexed.deletedIDs) != 1 || indexed.deletedIDs[0] != 7 || indexed.deletedForced[0] {
		t.Fatalf("expected DeleteFileFromDisk(7, false), got %v %v", indexed.deletedIDs, indexed.deletedForced)
	}
	if len(bin.trashedPaths) != 0 {
		t.Fatalf("trash bin must not be called directly, got %v", bin.trashedPaths)
	}
}

func TestDavTrashMoverFallsBackToTrashBinForUnindexedEntry(t *testing.T) {
	fixtureDir := t.TempDir()
	filePath := filepath.Join(fixtureDir, "novo.txt")
	folderPath := filepath.Join(fixtureDir, "pasta")
	if err := os.WriteFile(filePath, []byte("12345"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(folderPath, 0o755); err != nil {
		t.Fatal(err)
	}
	indexed := &fakeIndexedFiles{}
	bin := &fakeTrashBin{}
	mover := newDavTrashMover(indexed, bin)

	if err := mover.MoveToTrash(filePath); err != nil {
		t.Fatal(err)
	}
	if err := mover.MoveToTrash(folderPath); err != nil {
		t.Fatal(err)
	}

	if len(indexed.deletedIDs) != 0 {
		t.Fatalf("files service must not delete, got %v", indexed.deletedIDs)
	}
	if bin.trashedPaths[0] != filePath || bin.trashedSizes[0] != 5 {
		t.Fatalf("unexpected file trash call %v %v", bin.trashedPaths, bin.trashedSizes)
	}
	if bin.trashedPaths[1] != folderPath || bin.trashedSizes[1] != 0 {
		t.Fatalf("unexpected folder trash call %v %v", bin.trashedPaths, bin.trashedSizes)
	}
}

func TestDavTrashMoverPropagatesLookupFailure(t *testing.T) {
	lookupFailure := errors.New("db down")
	indexed := &fakeIndexedFiles{lookupError: lookupFailure}
	bin := &fakeTrashBin{}

	err := newDavTrashMover(indexed, bin).MoveToTrash("/data/a.txt")

	if !errors.Is(err, lookupFailure) {
		t.Fatalf("expected lookup failure, got %v", err)
	}
	if len(bin.trashedPaths) != 0 {
		t.Fatalf("must not trash on lookup failure")
	}
}
