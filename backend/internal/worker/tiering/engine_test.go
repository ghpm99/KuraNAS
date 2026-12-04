package tiering

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"nas-go/api/internal/roots"
	"nas-go/api/internal/storagevolume"
	"nas-go/api/internal/worker/runfailure"
)

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}
}

func TestRun_DemotesIdleFile(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "Documentos", "a.txt")
	cold := filepath.Join(dir, "cold", "root", "Documentos", "a.txt")
	writeFile(t, hot, "hello cold tier")

	var recorded string
	setPhysical := func(fileID int, physicalPath string) error {
		if fileID != 7 {
			t.Fatalf("unexpected fileID %d", fileID)
		}
		recorded = physicalPath
		return nil
	}

	stats, _ := Run(coldVolume(t, dir), nil, []Demotion{
		{FileID: 7, HotPath: hot, ColdPath: cold},
	}, setPhysical)

	if stats.Demoted != 1 || stats.Failures != 0 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if recorded != cold {
		t.Fatalf("physical_path recorded as %q, want %q", recorded, cold)
	}
	if _, err := os.Stat(hot); !os.IsNotExist(err) {
		t.Fatalf("hot copy should be gone, stat err = %v", err)
	}
	got, err := os.ReadFile(cold)
	if err != nil || string(got) != "hello cold tier" {
		t.Fatalf("cold copy content = %q, err = %v", got, err)
	}
}

func TestRun_PromotesFileBackToHot(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "Documentos", "a.txt")
	cold := filepath.Join(dir, "cold", "root", "Documentos", "a.txt")
	writeFile(t, cold, "warm me up")

	cleared := false
	setPhysical := func(fileID int, physicalPath string) error {
		if physicalPath != "" {
			t.Fatalf("promotion should clear physical_path, got %q", physicalPath)
		}
		cleared = true
		return nil
	}

	stats, _ := Run(coldVolume(t, dir), []Promotion{
		{FileID: 3, HotPath: hot, ColdPath: cold},
	}, nil, setPhysical)

	if stats.Promoted != 1 || stats.Failures != 0 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if !cleared {
		t.Fatal("physical_path was not cleared")
	}
	if _, err := os.Stat(cold); !os.IsNotExist(err) {
		t.Fatalf("cold copy should be gone, stat err = %v", err)
	}
	got, err := os.ReadFile(hot)
	if err != nil || string(got) != "warm me up" {
		t.Fatalf("hot copy content = %q, err = %v", got, err)
	}
}

// A DB failure mid-demotion must keep the hot copy intact (the source of
// truth): the cold copy may linger, but the file is never lost.
func TestRun_DemotionDbFailureKeepsHotCopy(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	cold := filepath.Join(dir, "cold", "a.txt")
	writeFile(t, hot, "do not lose me")

	setPhysical := func(int, string) error { return errors.New("db down") }

	stats, _ := Run(coldVolume(t, dir), nil, []Demotion{
		{FileID: 1, HotPath: hot, ColdPath: cold},
	}, setPhysical)

	if stats.Demoted != 0 || stats.Failures != 1 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if got, err := os.ReadFile(hot); err != nil || string(got) != "do not lose me" {
		t.Fatalf("hot copy must survive a db failure, content = %q, err = %v", got, err)
	}
}

func TestRun_MissingSourceCountsAsFailure(t *testing.T) {
	dir := t.TempDir()
	stats, _ := Run(coldVolume(t, dir), nil, []Demotion{
		{FileID: 1, HotPath: filepath.Join(dir, "nope.txt"), ColdPath: filepath.Join(dir, "cold", "nope.txt")},
	}, func(int, string) error { return nil })

	if stats.Failures != 1 || stats.Demoted != 0 {
		t.Fatalf("unexpected stats %+v", stats)
	}
}

// A DB failure mid-promotion must keep the cold copy intact: the file is never
// lost, only left on the cold tier.
func TestRun_PromotionDbFailureKeepsColdCopy(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	cold := filepath.Join(dir, "cold", "a.txt")
	writeFile(t, cold, "still cold")

	setPhysical := func(int, string) error { return errors.New("db down") }

	stats, _ := Run(coldVolume(t, dir), []Promotion{
		{FileID: 1, HotPath: hot, ColdPath: cold},
	}, nil, setPhysical)

	if stats.Promoted != 0 || stats.Failures != 1 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if got, err := os.ReadFile(cold); err != nil || string(got) != "still cold" {
		t.Fatalf("cold copy must survive a db failure, content = %q err = %v", got, err)
	}
}

func TestValidateColdDir(t *testing.T) {
	roots := []string{"/mnt/dados"}

	if err := ValidateColdDir("", roots); err == nil {
		t.Fatal("empty cold dir must be rejected")
	}
	if err := ValidateColdDir("relativo", roots); err == nil {
		t.Fatal("relative cold dir must be rejected")
	}
	if err := ValidateColdDir("/mnt/dados/cold", roots); err == nil {
		t.Fatal("cold dir inside a root must be rejected")
	}
	if err := ValidateColdDir("/mnt/dados", roots); err == nil {
		t.Fatal("cold dir equal to a root must be rejected")
	}
	if err := ValidateColdDir("/mnt/cold", roots); err != nil {
		t.Fatalf("valid cold dir rejected: %v", err)
	}
}

func TestColdPathFor(t *testing.T) {
	got, err := ColdPathFor("/mnt/cold", "Casa", "/mnt/dados", "/mnt/dados/Documentos/a.txt")
	if err != nil {
		t.Fatalf("ColdPathFor: %v", err)
	}
	if got != filepath.Join("/mnt/cold", "Casa", "Documentos", "a.txt") {
		t.Fatalf("unexpected cold path %q", got)
	}

	if _, err := ColdPathFor("/mnt/cold", "Casa", "/mnt/dados", "/elsewhere/b.txt"); err == nil {
		t.Fatal("a path outside the root must be rejected")
	}
}

func TestRun_RemovesLeftoverTempFiles(t *testing.T) {
	dir := t.TempDir()
	coldDir := coldVolume(t, dir)
	leftover := filepath.Join(coldDir, "sub", tmpPrefix+"orphan")
	writeFile(t, leftover, "junk")

	Run(coldDir, nil, nil, func(int, string) error { return nil })

	if _, err := os.Stat(leftover); !os.IsNotExist(err) {
		t.Fatalf("leftover temp should be removed, stat err = %v", err)
	}
}

func coldVolume(t *testing.T, dir string) string {
	t.Helper()
	coldDir := filepath.Join(dir, "cold")
	if err := os.MkdirAll(coldDir, 0o755); err != nil {
		t.Fatalf("mkdir cold: %v", err)
	}
	if err := storagevolume.Initialize(coldDir); err != nil {
		t.Fatalf("mark cold volume: %v", err)
	}
	return coldDir
}

func TestRun_RefusesUnmarkedEmptyColdDirWithoutCopying(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	writeFile(t, hot, "keep me")
	unmountedColdDir := filepath.Join(dir, "cold")
	if err := os.Mkdir(unmountedColdDir, 0o755); err != nil {
		t.Fatal(err)
	}

	stats, err := Run(unmountedColdDir, nil, []Demotion{
		{FileID: 1, HotPath: hot, ColdPath: filepath.Join(unmountedColdDir, "root", "a.txt")},
	}, func(int, string) error { return nil })

	if !errors.Is(err, storagevolume.ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if stats.Demoted != 0 || stats.Failures != 0 {
		t.Fatalf("unexpected stats %+v", stats)
	}
	if _, statErr := os.Stat(hot); statErr != nil {
		t.Fatalf("hot file must stay intact: %v", statErr)
	}
	if _, statErr := os.Stat(filepath.Join(unmountedColdDir, "root")); !os.IsNotExist(statErr) {
		t.Fatal("nothing may be created under the unmarked cold dir")
	}
}

func TestRun_RefusesMissingColdDirWithoutCreatingIt(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	writeFile(t, hot, "keep me")
	missingColdDir := filepath.Join(dir, "cold")

	_, err := Run(missingColdDir, nil, []Demotion{
		{FileID: 1, HotPath: hot, ColdPath: filepath.Join(missingColdDir, "a.txt")},
	}, func(int, string) error { return nil })

	if !errors.Is(err, storagevolume.ErrVolumeUnavailable) {
		t.Fatalf("expected ErrVolumeUnavailable, got %v", err)
	}
	if _, statErr := os.Stat(missingColdDir); !os.IsNotExist(statErr) {
		t.Fatal("the cold dir must not be created")
	}
}

func TestRun_AdoptsLegacyColdDirWithContent(t *testing.T) {
	dir := t.TempDir()
	hot := filepath.Join(dir, "hot", "a.txt")
	writeFile(t, hot, "move me")
	legacyColdDir := filepath.Join(dir, "cold")
	writeFile(t, filepath.Join(legacyColdDir, "root", "old.txt"), "already cold")

	stats, err := Run(legacyColdDir, nil, []Demotion{
		{FileID: 1, HotPath: hot, ColdPath: filepath.Join(legacyColdDir, "root", "a.txt")},
	}, func(int, string) error { return nil })

	if err != nil || stats.Demoted != 1 {
		t.Fatalf("legacy cold dir must be adopted, stats %+v err %v", stats, err)
	}
	if !storagevolume.IsPresent(legacyColdDir) {
		t.Fatal("marker must be written on adoption")
	}
}

func TestRun_FailedMovesRecordRelativePathReasonKeyAndCapAtFifty(t *testing.T) {
	dir := t.TempDir()
	missingHotPaths := make([]Demotion, 0, runfailure.MaxFailedItems+5)
	for index := 0; index < runfailure.MaxFailedItems+5; index++ {
		missingHotPaths = append(missingHotPaths, Demotion{
			FileID:   index,
			HotPath:  filepath.Join(dir, fmt.Sprintf("nope-%d.txt", index)),
			ColdPath: filepath.Join(dir, "cold", fmt.Sprintf("nope-%d.txt", index)),
		})
	}

	stats, _ := Run(coldVolume(t, dir), nil, missingHotPaths, func(int, string) error { return nil })

	if stats.Failures != len(missingHotPaths) || len(stats.FailedItems) != runfailure.MaxFailedItems {
		t.Fatalf("failures=%d items=%d", stats.Failures, len(stats.FailedItems))
	}
	if stats.FailedItems[0].Path != roots.ToRelativePath(missingHotPaths[0].HotPath) || stats.FailedItems[0].ReasonKey != runfailure.ReasonMissing {
		t.Fatalf("unexpected first item: %+v", stats.FailedItems[0])
	}
}
