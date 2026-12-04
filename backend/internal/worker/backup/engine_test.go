package backup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/internal/worker/runfailure"
)

func writeFile(t *testing.T, path string, content string, mtime time.Time) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
	if !mtime.IsZero() {
		if err := os.Chtimes(path, mtime, mtime); err != nil {
			t.Fatalf("chtimes: %v", err)
		}
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(content)
}

func setup(t *testing.T) (Root, string) {
	t.Helper()
	source := t.TempDir()
	dest := t.TempDir()
	if err := storagevolume.Initialize(dest); err != nil {
		t.Fatalf("mark destination: %v", err)
	}
	if err := storagevolume.InitializeRoot(source); err != nil {
		t.Fatalf("mark source root: %v", err)
	}
	return Root{Label: "Casa", Path: source}, dest
}

func TestRunCopiesNewFilesAndStamps(t *testing.T) {
	root, dest := setup(t)
	mtime := time.Now().Add(-time.Hour)
	writeFile(t, filepath.Join(root.Path, "docs", "a.txt"), "conteudo-a", mtime)
	writeFile(t, filepath.Join(root.Path, "b.txt"), "conteudo-b", mtime)

	var stamped []string
	stats, err := Run(Options{
		Roots:         []Root{root},
		Destination:   dest,
		RetentionDays: 30,
		Stamp: func(sourcePath string, at time.Time) error {
			stamped = append(stamped, sourcePath)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if stats.Copied != 2 || stats.Failures != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	copied := readFile(t, filepath.Join(dest, CurrentDirName, "Casa", "docs", "a.txt"))
	if copied != "conteudo-a" {
		t.Fatalf("unexpected copy content: %q", copied)
	}
	if len(stamped) != 2 {
		t.Fatalf("expected 2 stamps, got %v", stamped)
	}
}

func TestRunSkipsUnchangedFiles(t *testing.T) {
	root, dest := setup(t)
	mtime := time.Now().Add(-time.Hour)
	writeFile(t, filepath.Join(root.Path, "a.txt"), "same", mtime)

	if _, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30}); err != nil {
		t.Fatalf("first run: %v", err)
	}

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if stats.Copied != 0 || stats.Scanned != 1 {
		t.Fatalf("expected incremental skip, got %+v", stats)
	}
}

func TestRunVersionsChangedFiles(t *testing.T) {
	root, dest := setup(t)
	old := time.Now().Add(-2 * time.Hour)
	writeFile(t, filepath.Join(root.Path, "a.txt"), "versao-1", old)

	if _, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30}); err != nil {
		t.Fatalf("first run: %v", err)
	}

	writeFile(t, filepath.Join(root.Path, "a.txt"), "versao-2-maior", time.Now())
	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if stats.Copied != 1 || stats.Versioned != 1 {
		t.Fatalf("unexpected stats: %+v", stats)
	}

	current := readFile(t, filepath.Join(dest, CurrentDirName, "Casa", "a.txt"))
	if current != "versao-2-maior" {
		t.Fatalf("current copy not updated: %q", current)
	}

	versions := collectFiles(t, filepath.Join(dest, VersionsDirName))
	if len(versions) != 1 || readFile(t, versions[0]) != "versao-1" {
		t.Fatalf("previous version not preserved: %v", versions)
	}
}

func TestRunVersionsDeletedFiles(t *testing.T) {
	root, dest := setup(t)
	writeFile(t, filepath.Join(root.Path, "morto.txt"), "ainda-recuperavel", time.Now().Add(-time.Hour))

	if _, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30}); err != nil {
		t.Fatalf("first run: %v", err)
	}

	if err := os.Remove(filepath.Join(root.Path, "morto.txt")); err != nil {
		t.Fatalf("remove source: %v", err)
	}

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("second run: %v", err)
	}
	if stats.Versioned != 1 {
		t.Fatalf("expected deleted file versioned, got %+v", stats)
	}

	if _, statErr := os.Stat(filepath.Join(dest, CurrentDirName, "Casa", "morto.txt")); !os.IsNotExist(statErr) {
		t.Fatal("deleted file still present in current/")
	}
	versions := collectFiles(t, filepath.Join(dest, VersionsDirName))
	if len(versions) != 1 || readFile(t, versions[0]) != "ainda-recuperavel" {
		t.Fatalf("deleted file not recoverable: %v", versions)
	}
}

func TestRunPurgesExpiredVersions(t *testing.T) {
	root, dest := setup(t)
	versionsDir := filepath.Join(dest, VersionsDirName)

	now := time.Now().UTC()
	expired := now.Add(-40 * 24 * time.Hour).Format(versionStampFmt)
	fresh := now.Add(-5 * 24 * time.Hour).Format(versionStampFmt)
	writeFile(t, filepath.Join(versionsDir, expired, "Casa", "velho.txt"), "x", time.Time{})
	writeFile(t, filepath.Join(versionsDir, fresh, "Casa", "novo.txt"), "y", time.Time{})

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if stats.Purged != 1 {
		t.Fatalf("expected 1 purge, got %+v", stats)
	}
	if _, statErr := os.Stat(filepath.Join(versionsDir, expired)); !os.IsNotExist(statErr) {
		t.Fatal("expired version dir survived the purge")
	}
	if _, statErr := os.Stat(filepath.Join(versionsDir, fresh)); statErr != nil {
		t.Fatal("fresh version dir must survive the purge")
	}
}

func TestRunSkipsConfiguredDirNames(t *testing.T) {
	root, dest := setup(t)
	writeFile(t, filepath.Join(root.Path, ".kuranas-trash", "lixo.txt"), "x", time.Time{})
	writeFile(t, filepath.Join(root.Path, "vivo.txt"), "y", time.Time{})

	stats, err := Run(Options{
		Roots:         []Root{root},
		Destination:   dest,
		RetentionDays: 30,
		SkipDirNames:  []string{".kuranas-trash"},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if stats.Copied != 1 {
		t.Fatalf("expected only the live file copied, got %+v", stats)
	}
	if _, statErr := os.Stat(filepath.Join(dest, CurrentDirName, "Casa", ".kuranas-trash")); !os.IsNotExist(statErr) {
		t.Fatal("trash dir leaked into the backup")
	}
}

func TestRunCleansLeftoverTempFiles(t *testing.T) {
	root, dest := setup(t)
	orphan := filepath.Join(dest, CurrentDirName, "Casa", tmpPrefix+"123")
	writeFile(t, orphan, "lixo de um crash", time.Time{})

	if _, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if _, statErr := os.Stat(orphan); !os.IsNotExist(statErr) {
		t.Fatal("leftover temp file survived")
	}
}

func TestValidateDestination(t *testing.T) {
	root := Root{Label: "Casa", Path: "/mnt/dados"}

	if err := ValidateDestination("", []Root{root}); err == nil {
		t.Fatal("empty destination must be rejected")
	}
	if err := ValidateDestination("relativo/backup", []Root{root}); err == nil {
		t.Fatal("relative destination must be rejected")
	}
	if err := ValidateDestination("/mnt/dados/backup", []Root{root}); err == nil {
		t.Fatal("destination inside a root must be rejected")
	}
	if err := ValidateDestination("/mnt/dados", []Root{root}); err == nil {
		t.Fatal("destination equal to a root must be rejected")
	}
	if err := ValidateDestination("/mnt/backup", []Root{root}); err != nil {
		t.Fatalf("valid destination rejected: %v", err)
	}
	if err := ValidateDestination("/mnt/dadosX", []Root{root}); err != nil {
		t.Fatalf("sibling path sharing the prefix must be accepted: %v", err)
	}
}

func TestRunCountsUnreadableFilesAsFailures(t *testing.T) {
	if os.Getuid() == 0 {
		t.Skip("running as root: permission bits are not enforced")
	}
	root, dest := setup(t)
	blocked := filepath.Join(root.Path, "sem-leitura.txt")
	writeFile(t, blocked, "segredo", time.Time{})
	if err := os.Chmod(blocked, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	defer os.Chmod(blocked, 0o644)

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run must not abort on one bad file: %v", err)
	}
	if stats.Failures != 1 || stats.Copied != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
}

func collectFiles(t *testing.T, dir string) []string {
	t.Helper()
	var found []string
	_ = filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() && !strings.HasPrefix(d.Name(), tmpPrefix) {
			found = append(found, path)
		}
		return nil
	})
	return found
}

func newColdFile(t *testing.T, root Root, relativePath string, content string, mtime time.Time) ColdFile {
	t.Helper()
	physicalPath := filepath.Join(t.TempDir(), "cold-"+filepath.Base(relativePath))
	writeFile(t, physicalPath, content, mtime)
	return ColdFile{LogicalPath: filepath.Join(root.Path, relativePath), PhysicalPath: physicalPath}
}

func TestRunCopiesColdFileToLogicalLayoutAndStampsLogicalPath(t *testing.T) {
	root, dest := setup(t)
	coldFile := newColdFile(t, root, filepath.Join("videos", "film.mkv"), "bytes-frios", time.Now().Add(-time.Hour))

	var stamped []string
	stats, err := Run(Options{
		Roots:       []Root{root},
		ColdFiles:   []ColdFile{coldFile},
		Destination: dest,
		Stamp: func(sourcePath string, at time.Time) error {
			stamped = append(stamped, sourcePath)
			return nil
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	copied := filepath.Join(dest, CurrentDirName, root.Label, "videos", "film.mkv")
	if readFile(t, copied) != "bytes-frios" {
		t.Fatalf("cold file content not copied to the logical layout")
	}
	if stats.Copied != 1 || stats.Failures != 0 {
		t.Fatalf("unexpected stats: %+v", stats)
	}
	if len(stamped) != 1 || stamped[0] != coldFile.LogicalPath {
		t.Fatalf("expected stamp on the logical path, got %v", stamped)
	}
}

func TestRunKeepsExistingCopyOfColdFileOutOfVersionsAndSurvivesPurge(t *testing.T) {
	root, dest := setup(t)
	coldFile := newColdFile(t, root, "film.mkv", "bytes-frios", time.Now().Add(-time.Hour))
	options := Options{Roots: []Root{root}, ColdFiles: []ColdFile{coldFile}, Destination: dest, RetentionDays: 1}

	if _, err := Run(options); err != nil {
		t.Fatalf("first Run: %v", err)
	}

	options.Now = func() time.Time { return time.Now().Add(72 * time.Hour) }
	stats, err := Run(options)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}

	copied := filepath.Join(dest, CurrentDirName, root.Label, "film.mkv")
	if readFile(t, copied) != "bytes-frios" {
		t.Fatalf("copy of the cold file must stay in current/")
	}
	if stats.Versioned != 0 || stats.Copied != 0 || stats.Failures != 0 {
		t.Fatalf("cold file must not be versioned or recopied: %+v", stats)
	}
	if _, statErr := os.Stat(filepath.Join(dest, VersionsDirName)); statErr == nil {
		if versioned := collectFiles(t, filepath.Join(dest, VersionsDirName)); len(versioned) != 0 {
			t.Fatalf("nothing should be versioned, got %v", versioned)
		}
	}
}

func TestRunCountsUnavailableColdFileAsFailureAndKeepsExistingCopy(t *testing.T) {
	root, dest := setup(t)
	coldFile := newColdFile(t, root, "film.mkv", "bytes-frios", time.Now().Add(-time.Hour))
	options := Options{Roots: []Root{root}, ColdFiles: []ColdFile{coldFile}, Destination: dest}

	if _, err := Run(options); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if err := os.Remove(coldFile.PhysicalPath); err != nil {
		t.Fatalf("remove physical: %v", err)
	}

	stats, err := Run(options)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}

	copied := filepath.Join(dest, CurrentDirName, root.Label, "film.mkv")
	if readFile(t, copied) != "bytes-frios" {
		t.Fatalf("existing copy must stay intact when the cold tier is unavailable")
	}
	if stats.Failures != 1 || stats.Versioned != 0 {
		t.Fatalf("expected one failure and no versioning: %+v", stats)
	}
}

func TestRunStillVersionsFileDeletedEverywhereWhenColdFilesExist(t *testing.T) {
	root, dest := setup(t)
	coldFile := newColdFile(t, root, "film.mkv", "bytes-frios", time.Now().Add(-time.Hour))
	writeFile(t, filepath.Join(root.Path, "gone.txt"), "apagado", time.Now().Add(-time.Hour))
	options := Options{Roots: []Root{root}, ColdFiles: []ColdFile{coldFile}, Destination: dest, RetentionDays: 30}

	if _, err := Run(options); err != nil {
		t.Fatalf("first Run: %v", err)
	}
	if err := os.Remove(filepath.Join(root.Path, "gone.txt")); err != nil {
		t.Fatalf("remove: %v", err)
	}

	stats, err := Run(options)
	if err != nil {
		t.Fatalf("second Run: %v", err)
	}

	if stats.Versioned != 1 {
		t.Fatalf("expected the deleted file to be versioned: %+v", stats)
	}
	if _, statErr := os.Stat(filepath.Join(dest, CurrentDirName, root.Label, "gone.txt")); !os.IsNotExist(statErr) {
		t.Fatalf("deleted file must leave current/")
	}
	if readFile(t, filepath.Join(dest, CurrentDirName, root.Label, "film.mkv")) != "bytes-frios" {
		t.Fatalf("cold file copy must remain")
	}
}

func TestRunRefusesUnmarkedEmptyDestinationWithoutCreatingFolders(t *testing.T) {
	source := t.TempDir()
	writeFile(t, filepath.Join(source, "a.txt"), "data", time.Time{})
	unmountedDestination := t.TempDir()

	_, err := Run(Options{Roots: []Root{{Label: "Casa", Path: source}}, Destination: unmountedDestination, RetentionDays: 30})

	if !errors.Is(err, storagevolume.ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	entries, readErr := os.ReadDir(unmountedDestination)
	if readErr != nil || len(entries) != 0 {
		t.Fatalf("destination must stay empty, got %v (err %v)", entries, readErr)
	}
}

func TestRunRefusesMissingDestinationWithoutCreatingIt(t *testing.T) {
	source := t.TempDir()
	writeFile(t, filepath.Join(source, "a.txt"), "data", time.Time{})
	missingDestination := filepath.Join(t.TempDir(), "mnt", "backup")

	_, err := Run(Options{Roots: []Root{{Label: "Casa", Path: source}}, Destination: missingDestination, RetentionDays: 30})

	if !errors.Is(err, storagevolume.ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if _, statErr := os.Stat(filepath.Dir(missingDestination)); !os.IsNotExist(statErr) {
		t.Fatal("no folder may be created for a missing destination")
	}
}

func TestRunAdoptsLegacyDestinationWithCurrentFolder(t *testing.T) {
	source := t.TempDir()
	writeFile(t, filepath.Join(source, "a.txt"), "data", time.Time{})
	legacyDestination := t.TempDir()
	if err := os.Mkdir(filepath.Join(legacyDestination, CurrentDirName), 0o755); err != nil {
		t.Fatal(err)
	}

	stats, err := Run(Options{Roots: []Root{{Label: "Casa", Path: source}}, Destination: legacyDestination, RetentionDays: 30})

	if err != nil || stats.Copied != 1 {
		t.Fatalf("legacy destination must be adopted, stats %+v err %v", stats, err)
	}
	if !storagevolume.IsPresent(legacyDestination) {
		t.Fatal("marker must be written on adoption")
	}
}

func TestRunSkipsUnavailableRootCountsFailureAndKeepsItsCopies(t *testing.T) {
	availableRoot, dest := setup(t)
	unmountedRoot := Root{Label: "Externo", Path: t.TempDir()}
	writeFile(t, filepath.Join(availableRoot.Path, "ok.txt"), "ok", time.Now().Add(-time.Hour))
	existingCopy := filepath.Join(dest, CurrentDirName, unmountedRoot.Label, "foto.jpg")
	writeFile(t, existingCopy, "copia-antiga", time.Now().Add(-time.Hour))

	stats, err := Run(Options{Roots: []Root{availableRoot, unmountedRoot}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if stats.Failures != 1 || stats.Copied != 1 || stats.Versioned != 0 {
		t.Fatalf("expected one failure, one copy and no versioning: %+v", stats)
	}
	if readFile(t, existingCopy) != "copia-antiga" {
		t.Fatalf("copy of the unavailable root must stay in current/")
	}
}

func TestRunDoesNotCopyMarkerFiles(t *testing.T) {
	root, dest := setup(t)
	writeFile(t, filepath.Join(root.Path, "a.txt"), "a", time.Now().Add(-time.Hour))

	if _, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30}); err != nil {
		t.Fatalf("Run: %v", err)
	}

	markerCopy := filepath.Join(dest, CurrentDirName, root.Label, storagevolume.RootMarkerFileName)
	if _, statErr := os.Stat(markerCopy); !os.IsNotExist(statErr) {
		t.Fatalf("root marker must not be backed up")
	}
}

func linkDanglingFiles(t *testing.T, root Root, count int) []string {
	t.Helper()
	linkPaths := make([]string, 0, count)
	for index := 0; index < count; index++ {
		linkPath := filepath.Join(root.Path, fmt.Sprintf("quebrado-%03d.txt", index))
		if err := os.Symlink(filepath.Join(root.Path, "inexistente"), linkPath); err != nil {
			t.Fatalf("symlink: %v", err)
		}
		linkPaths = append(linkPaths, linkPath)
	}
	return linkPaths
}

func TestRunRecordsFailedItemWithRelativePathAndReasonKey(t *testing.T) {
	root, dest := setup(t)
	linkPaths := linkDanglingFiles(t, root, 1)

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if stats.Failures != 1 || len(stats.FailedItems) != 1 {
		t.Fatalf("expected one failure with one item: %+v", stats)
	}
	failedItem := stats.FailedItems[0]
	if failedItem.Path != roots.ToRelativePath(linkPaths[0]) {
		t.Fatalf("path = %q, want %q", failedItem.Path, roots.ToRelativePath(linkPaths[0]))
	}
	if failedItem.ReasonKey != runfailure.ReasonMissing {
		t.Fatalf("reason key = %q, want %q", failedItem.ReasonKey, runfailure.ReasonMissing)
	}
}

func TestRunCapsFailedItemsButKeepsFullFailureCount(t *testing.T) {
	root, dest := setup(t)
	totalFailures := runfailure.MaxFailedItems + 12
	linkDanglingFiles(t, root, totalFailures)

	stats, err := Run(Options{Roots: []Root{root}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if stats.Failures != totalFailures {
		t.Fatalf("failures = %d, want %d", stats.Failures, totalFailures)
	}
	if len(stats.FailedItems) != runfailure.MaxFailedItems {
		t.Fatalf("failed items = %d, want %d", len(stats.FailedItems), runfailure.MaxFailedItems)
	}
}

func TestRunRecordsUnavailableRootFailedItemWithLabel(t *testing.T) {
	availableRoot, dest := setup(t)
	unmountedRoot := Root{Label: "Externo", Path: t.TempDir()}

	stats, err := Run(Options{Roots: []Root{availableRoot, unmountedRoot}, Destination: dest, RetentionDays: 30})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}

	if len(stats.FailedItems) != 1 {
		t.Fatalf("expected one failed item: %+v", stats)
	}
	if stats.FailedItems[0].Path != "Externo" || stats.FailedItems[0].ReasonKey != runfailure.ReasonUnavailable {
		t.Fatalf("unexpected failed item: %+v", stats.FailedItems[0])
	}
}
