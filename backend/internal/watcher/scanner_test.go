package watcher

import (
	"nas-go/api/internal/api/v1/libraries"
	"nas-go/api/internal/api/v1/trash"
	"nas-go/api/internal/api/v1/watchfolders"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScanWatchFolderFiltersByExtension(t *testing.T) {
	root := t.TempDir()
	image := filepath.Join(root, "photo.jpg")
	music := filepath.Join(root, "song.mp3")
	unknown := filepath.Join(root, "file.bin")
	if err := os.WriteFile(image, []byte("x"), 0644); err != nil {
		t.Fatalf("write image: %v", err)
	}
	if err := os.WriteFile(music, []byte("x"), 0644); err != nil {
		t.Fatalf("write music: %v", err)
	}
	if err := os.WriteFile(unknown, []byte("x"), 0644); err != nil {
		t.Fatalf("write unknown: %v", err)
	}

	lastScan := time.Now().Add(-1 * time.Minute)
	files, err := ScanWatchFolder(watchfolders.WatchFolderModel{Path: root, LastScanAt: &lastScan, Enabled: true})
	if err != nil {
		t.Fatalf("ScanWatchFolder returned error: %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}
	categories := map[libraries.LibraryCategory]bool{}
	for _, file := range files {
		categories[file.Category] = true
	}
	if !categories[libraries.LibraryCategoryImages] || !categories[libraries.LibraryCategoryMusic] {
		t.Fatalf("unexpected categories: %+v", categories)
	}
}

func TestClassifyWatchFileByCategory(t *testing.T) {
	cases := []struct {
		path     string
		expected libraries.LibraryCategory
		ok       bool
	}{
		{"a.jpg", libraries.LibraryCategoryImages, true},
		{"a.PNG", libraries.LibraryCategoryImages, true},
		{"a.mp3", libraries.LibraryCategoryMusic, true},
		{"a.mp4", libraries.LibraryCategoryVideos, true},
		{"a.pdf", libraries.LibraryCategoryDocuments, true},
		{"a.bin", "", false},
		{"noext", "", false},
	}
	for _, c := range cases {
		got, ok := classifyWatchFile(c.path)
		if ok != c.ok || got != c.expected {
			t.Fatalf("classifyWatchFile(%q) = (%q,%v), want (%q,%v)", c.path, got, ok, c.expected, c.ok)
		}
	}
}

func TestScanWatchFolderWithoutThresholdRecursesAndSorts(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "nested")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("mkdir sub: %v", err)
	}
	for _, p := range []string{filepath.Join(root, "b.mp4"), filepath.Join(root, "a.jpg"), filepath.Join(sub, "c.mp3")} {
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	files, err := ScanWatchFolder(watchfolders.WatchFolderModel{Path: root, Enabled: true})
	if err != nil {
		t.Fatalf("ScanWatchFolder returned error: %v", err)
	}
	if len(files) != 3 {
		t.Fatalf("expected 3 files (recursive), got %d", len(files))
	}
	for _, file := range files {
		if filepath.Join(root, file.RelativePath) != file.SourcePath {
			t.Fatalf("relative path %q does not resolve to %q", file.RelativePath, file.SourcePath)
		}
	}
	for i := 1; i < len(files); i++ {
		if files[i-1].SourcePath > files[i].SourcePath {
			t.Fatalf("expected sorted by path, got %s before %s", files[i-1].SourcePath, files[i].SourcePath)
		}
	}
}

func TestScanWatchFolderSkipsTrashDir(t *testing.T) {
	root := t.TempDir()
	trashDir := filepath.Join(root, trash.DirName)
	if err := os.MkdirAll(trashDir, 0755); err != nil {
		t.Fatalf("mkdir trash dir: %v", err)
	}
	for _, p := range []string{filepath.Join(root, "a.jpg"), filepath.Join(trashDir, "b.mp4")} {
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	files, err := ScanWatchFolder(watchfolders.WatchFolderModel{Path: root, Enabled: true})
	if err != nil {
		t.Fatalf("ScanWatchFolder returned error: %v", err)
	}
	if len(files) != 1 || filepath.Base(files[0].SourcePath) != "a.jpg" {
		t.Fatalf("expected only the library file, got %+v", files)
	}
}

func TestScanWatchFolderKeepsFilesOlderThanLastScan(t *testing.T) {
	root := t.TempDir()
	copiedWithOriginalDate := filepath.Join(root, "old-photo.jpg")
	if err := os.WriteFile(copiedWithOriginalDate, []byte("x"), 0644); err != nil {
		t.Fatalf("write old photo: %v", err)
	}
	originalDate := time.Now().Add(-48 * time.Hour)
	if err := os.Chtimes(copiedWithOriginalDate, originalDate, originalDate); err != nil {
		t.Fatalf("set old mtime: %v", err)
	}

	lastScan := time.Now()
	files, err := ScanWatchFolder(watchfolders.WatchFolderModel{Path: root, LastScanAt: &lastScan, Enabled: true})
	if err != nil {
		t.Fatalf("ScanWatchFolder returned error: %v", err)
	}
	if len(files) != 1 || files[0].SourcePath != copiedWithOriginalDate {
		t.Fatalf("a file dated before the last scan must still be a candidate, got %+v", files)
	}
}

func TestScanWatchFolderSkipsHiddenSystemEntries(t *testing.T) {
	root := t.TempDir()
	recycleBin := filepath.Join(root, "$RECYCLE.BIN")
	if err := os.MkdirAll(recycleBin, 0755); err != nil {
		t.Fatalf("mkdir recycle bin: %v", err)
	}
	for _, p := range []string{filepath.Join(recycleBin, "deleted.jpg"), filepath.Join(root, "Thumbs.db"), filepath.Join(root, "a.jpg")} {
		if err := os.WriteFile(p, []byte("x"), 0644); err != nil {
			t.Fatalf("write %s: %v", p, err)
		}
	}

	files, err := ScanWatchFolder(watchfolders.WatchFolderModel{Path: root, Enabled: true})
	if err != nil {
		t.Fatalf("ScanWatchFolder returned error: %v", err)
	}
	if len(files) != 1 || filepath.Base(files[0].SourcePath) != "a.jpg" {
		t.Fatalf("expected only the owner file, got %+v", files)
	}
}
