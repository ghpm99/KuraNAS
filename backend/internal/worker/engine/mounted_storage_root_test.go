package engine

import (
	"os"
	"testing"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
)

func mountStorageRoot(t *testing.T, rootPath string) {
	t.Helper()
	if err := os.MkdirAll(rootPath, 0o755); err != nil {
		t.Fatalf("create storage root %q: %v", rootPath, err)
	}
	if err := storagevolume.InitializeRoot(rootPath); err != nil {
		t.Fatalf("mark storage root %q: %v", rootPath, err)
	}
	registerStorageRoot(t, rootPath)
}

func registerStorageRoot(t *testing.T, rootPath string) {
	t.Helper()
	roots.Set([]roots.Root{{ID: 1, Path: rootPath, Label: "Test", Enabled: true}})
	t.Cleanup(roots.Reset)
}
