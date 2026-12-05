package storagepaths

import (
	"errors"
	"path/filepath"
	"testing"

	"nas-go/api/internal/storagepath"
)

func providerOf(areas ...storagepath.Area) storagepath.AreasProvider {
	return func() ([]storagepath.Area, error) { return areas, nil }
}

func TestCheckPathAcceptsFreeFolderForEveryKind(t *testing.T) {
	freeFolder := t.TempDir()
	service := NewService(providerOf(storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: t.TempDir(), Label: "main"}))

	for _, kind := range []string{"storage_root", "cold_tier", "backup_destination", "watch_folder"} {
		if err := service.CheckPath(freeFolder, kind); err != nil {
			t.Fatalf("%s: expected usable, got %v", kind, err)
		}
	}
}

func TestCheckPathReportsFolderReasons(t *testing.T) {
	service := NewService(providerOf())

	if err := service.CheckPath("", "cold_tier"); !errors.Is(err, storagepath.ErrPathEmpty) {
		t.Fatalf("empty: %v", err)
	}
	if err := service.CheckPath(filepath.Join(t.TempDir(), "missing"), "cold_tier"); !errors.Is(err, storagepath.ErrPathMissing) {
		t.Fatalf("missing: %v", err)
	}
}

func TestCheckPathIgnoresOnlyTheAreaOfItsOwnKind(t *testing.T) {
	coldFolder := t.TempDir()
	service := NewService(providerOf(storagepath.Area{Kind: storagepath.AreaColdTier, Path: coldFolder}))

	if err := service.CheckPath(coldFolder, "cold_tier"); err != nil {
		t.Fatalf("re-checking the configured cold tier must pass, got %v", err)
	}
	var overlap *storagepath.OverlapError
	if err := service.CheckPath(coldFolder, "backup_destination"); !errors.As(err, &overlap) || overlap.Area.Kind != storagepath.AreaColdTier {
		t.Fatalf("backup on the cold tier must overlap it, got %v", err)
	}
	if err := service.CheckPath(coldFolder, "storage_root"); !errors.As(err, &overlap) {
		t.Fatalf("root on the cold tier must overlap it, got %v", err)
	}
}

func TestCheckPathComparesNewRootAgainstExistingRoots(t *testing.T) {
	existingRoot := t.TempDir()
	service := NewService(providerOf(storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: existingRoot, Label: "main"}))

	if err := service.CheckPath(existingRoot, "storage_root"); !errors.Is(err, storagepath.ErrPathOverlap) {
		t.Fatalf("an existing root path must conflict, got %v", err)
	}
}

func TestCheckPathRejectsUnknownKind(t *testing.T) {
	if err := NewService(providerOf()).CheckPath(t.TempDir(), "music"); !errors.Is(err, ErrUnknownAreaKind) {
		t.Fatalf("expected ErrUnknownAreaKind, got %v", err)
	}
}

func TestCheckPathForWatchFolderRefusesEveryOtherArea(t *testing.T) {
	existingWatchFolder := t.TempDir()
	rootFolder := t.TempDir()
	service := NewService(providerOf(
		storagepath.Area{Kind: storagepath.AreaWatchFolder, Path: existingWatchFolder},
		storagepath.Area{Kind: storagepath.AreaStorageRoot, Path: rootFolder, Label: "main"},
	))

	var overlap *storagepath.OverlapError
	if err := service.CheckPath(existingWatchFolder, "watch_folder"); !errors.As(err, &overlap) || overlap.Area.Kind != storagepath.AreaWatchFolder {
		t.Fatalf("an existing watch folder must conflict, got %v", err)
	}
	if err := service.CheckPath(rootFolder, "watch_folder"); !errors.As(err, &overlap) || overlap.Area.Kind != storagepath.AreaStorageRoot {
		t.Fatalf("a watch folder on a root must conflict, got %v", err)
	}
}
