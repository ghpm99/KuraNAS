package storagevolume

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestIsPresentRequiresDirectoryAndMarker(t *testing.T) {
	base := t.TempDir()
	if IsPresent(base) {
		t.Fatal("folder without marker must not be present")
	}
	if err := Initialize(base); err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	if !IsPresent(base) {
		t.Fatal("folder with marker must be present")
	}
	if IsPresent(filepath.Join(base, "missing")) {
		t.Fatal("missing folder must not be present")
	}
}

func TestInitializeDoesNotCreateMissingFolder(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "unmounted")
	err := Initialize(missing)
	if !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if _, statErr := os.Stat(missing); !os.IsNotExist(statErr) {
		t.Fatal("Initialize must not create the folder")
	}
}

func TestAdoptLegacyWritesMarkerWhenKnownContentExists(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := AdoptLegacy(base, "current", "_versions"); err != nil {
		t.Fatalf("AdoptLegacy: %v", err)
	}
	if !IsPresent(base) {
		t.Fatal("legacy folder must be adopted")
	}
}

func TestAdoptLegacyIgnoresUnknownContentWhenNamesGiven(t *testing.T) {
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "stranger.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AdoptLegacy(base, "current"); err != nil {
		t.Fatal(err)
	}
	if IsPresent(base) {
		t.Fatal("folder without KuraNAS content must not be adopted")
	}
}

func TestAdoptLegacyAnyEntryCountsWithoutNames(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "photos"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := AdoptLegacy(base); err != nil {
		t.Fatal(err)
	}
	if !IsPresent(base) {
		t.Fatal("folder with content must be adopted")
	}
}

func TestAdoptLegacyNeverAdoptsEmptyFolder(t *testing.T) {
	base := t.TempDir()
	if err := AdoptLegacy(base); err != nil {
		t.Fatal(err)
	}
	if IsPresent(base) {
		t.Fatal("empty mount point must not be adopted")
	}
}

func TestRequireFailsOnEmptyAndMissingFolders(t *testing.T) {
	if err := Require(t.TempDir()); !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("empty folder: expected ErrVolumeUnavailable, got %v", err)
	}
	if err := Require(filepath.Join(t.TempDir(), "missing")); !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("missing folder: expected ErrVolumeUnavailable, got %v", err)
	}
}

func TestRequireAdoptsLegacyFolder(t *testing.T) {
	base := t.TempDir()
	if err := os.Mkdir(filepath.Join(base, "_versions"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Require(base, "current", "_versions"); err != nil {
		t.Fatalf("Require: %v", err)
	}
}

func TestRootMarkerLifecycle(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "unmounted")
	if IsRootPresent(missing) {
		t.Fatal("missing folder must not be a present root")
	}
	if err := InitializeRoot(missing); !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if _, statErr := os.Stat(missing); !os.IsNotExist(statErr) {
		t.Fatal("InitializeRoot must not create the folder")
	}

	base := t.TempDir()
	if err := InitializeRoot(base); err != nil {
		t.Fatalf("InitializeRoot: %v", err)
	}
	if !IsRootPresent(base) || IsPresent(base) {
		t.Fatal("root marker must not be mistaken for the volume marker")
	}
	if err := RequireRoot(base); err != nil {
		t.Fatalf("RequireRoot with marker: %v", err)
	}
}

func TestRequireRootNeverAdoptsEmptyFolder(t *testing.T) {
	base := t.TempDir()
	if err := RequireRoot(base); !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if IsRootPresent(base) {
		t.Fatal("empty folder must not receive the marker")
	}
}

func TestRequireRootAdoptsFolderWithContent(t *testing.T) {
	base := t.TempDir()
	if err := os.WriteFile(filepath.Join(base, "foto.jpg"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RequireRoot(base); err != nil {
		t.Fatalf("RequireRoot: %v", err)
	}
	if !IsRootPresent(base) {
		t.Fatal("legacy root must be adopted")
	}
}

func TestRequireRootIgnoresVolumeMarkerAsContent(t *testing.T) {
	base := t.TempDir()
	if err := Initialize(base); err != nil {
		t.Fatal(err)
	}
	if err := RequireRoot(base); !errors.Is(err, ErrVolumeUnavailable) {
		t.Fatalf("a folder holding only markers is empty, got %v", err)
	}
}

func TestIsMarkerFile(t *testing.T) {
	if !IsMarkerFile(MarkerFileName) || !IsMarkerFile(RootMarkerFileName) {
		t.Fatal("both marker names must be recognised")
	}
	if IsMarkerFile("foto.jpg") {
		t.Fatal("regular files are not markers")
	}
}

func TestIsInsidePresentVolumeFindsMarkerAboveMissingFile(t *testing.T) {
	base := t.TempDir()
	missingFile := filepath.Join(base, "root", "album", "song.flac")
	if IsInsidePresentVolume(missingFile) {
		t.Fatal("path under a folder without marker must not be on a present volume")
	}
	if err := Initialize(base); err != nil {
		t.Fatalf("Initialize: %v", err)
	}
	if !IsInsidePresentVolume(missingFile) {
		t.Fatal("path under the marked folder must be on a present volume")
	}
}
