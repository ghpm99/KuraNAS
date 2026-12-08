package updater

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type applyFixture struct {
	installDir   string
	extractedDir string
	binaryName   string
}

func newApplyFixture(t *testing.T) applyFixture {
	t.Helper()
	resetUpdaterOSFns()
	t.Cleanup(resetUpdaterOSFns)

	rootDir := t.TempDir()
	fixture := applyFixture{
		installDir:   filepath.Join(rootDir, "install"),
		extractedDir: filepath.Join(rootDir, "extracted"),
		binaryName:   "kuranas",
	}
	if runtime.GOOS == "windows" {
		fixture.binaryName = "kuranas.exe"
	}

	writeTestFile(t, filepath.Join(fixture.installDir, fixture.binaryName), "old-bin")
	writeTestFile(t, filepath.Join(fixture.extractedDir, fixture.binaryName), "new-bin")
	for _, dirName := range []string{"dist", "icons", "translations", "scripts"} {
		writeTestFile(t, filepath.Join(fixture.installDir, dirName, "file.txt"), "old-"+dirName)
		writeTestFile(t, filepath.Join(fixture.extractedDir, dirName, "file.txt"), "new-"+dirName)
	}
	writeTestFile(t, filepath.Join(fixture.installDir, "scripts", ".venv", "python"), "python-bin")

	osExecutableFunc = func() (string, error) { return filepath.Join(fixture.installDir, fixture.binaryName), nil }
	evalSymlinksFunc = func(path string) (string, error) { return path, nil }
	return fixture
}

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path, expected string) {
	t.Helper()
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("expected %s to exist: %v", path, err)
	}
	if string(content) != expected {
		t.Fatalf("%s: expected %q, got %q", path, expected, content)
	}
}

func assertNoLeftovers(t *testing.T, installDir string) {
	t.Helper()
	entries, err := os.ReadDir(installDir)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if strings.HasSuffix(name, stagedDirSuffix) || strings.HasSuffix(name, previousDirSuffix) {
			t.Fatalf("unexpected leftover %s", name)
		}
	}
}

func assertInstallUntouched(t *testing.T, fixture applyFixture) {
	t.Helper()
	assertFileContent(t, filepath.Join(fixture.installDir, fixture.binaryName), "old-bin")
	for _, dirName := range []string{"dist", "icons", "translations", "scripts"} {
		assertFileContent(t, filepath.Join(fixture.installDir, dirName, "file.txt"), "old-"+dirName)
	}
	assertFileContent(t, filepath.Join(fixture.installDir, "scripts", ".venv", "python"), "python-bin")
	assertNoLeftovers(t, fixture.installDir)
	if pathExists(filepath.Join(fixture.installDir, fixture.binaryName+".old")) {
		t.Fatalf("unexpected leftover binary .old")
	}
}

func TestApplyFullUpdateSuccessSwapsEverythingAndKeepsVenv(t *testing.T) {
	fixture := newApplyFixture(t)

	if err := applyFullUpdate(fixture.extractedDir); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	assertFileContent(t, filepath.Join(fixture.installDir, fixture.binaryName), "new-bin")
	for _, dirName := range []string{"dist", "icons", "translations", "scripts"} {
		assertFileContent(t, filepath.Join(fixture.installDir, dirName, "file.txt"), "new-"+dirName)
	}
	assertFileContent(t, filepath.Join(fixture.installDir, "scripts", ".venv", "python"), "python-bin")
	assertNoLeftovers(t, fixture.installDir)
}

func TestApplyFullUpdateInstallsDirMissingFromInstallation(t *testing.T) {
	fixture := newApplyFixture(t)
	writeTestFile(t, filepath.Join(fixture.extractedDir, "downloads", "file.txt"), "new-downloads")

	if err := applyFullUpdate(fixture.extractedDir); err != nil {
		t.Fatalf("expected success, got %v", err)
	}

	assertFileContent(t, filepath.Join(fixture.installDir, "downloads", "file.txt"), "new-downloads")
	assertNoLeftovers(t, fixture.installDir)
}

func TestApplyFullUpdateStagingFailureLeavesInstallationUntouched(t *testing.T) {
	fixture := newApplyFixture(t)
	copiedDirs := 0
	osMkdirAllFunc = func(path string, perm os.FileMode) error {
		if strings.HasSuffix(path, "translations"+stagedDirSuffix) {
			return errors.New("no space left")
		}
		copiedDirs++
		return os.MkdirAll(path, perm)
	}

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "failed to stage new translations") {
		t.Fatalf("expected staging error, got %v", err)
	}
	if copiedDirs == 0 {
		t.Fatalf("expected earlier dirs to have been staged")
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateStaleStagingCannotBeClearedLeavesInstallationUntouched(t *testing.T) {
	fixture := newApplyFixture(t)
	writeTestFile(t, filepath.Join(fixture.installDir, "icons"+stagedDirSuffix, "stale"), "stale")
	osRemoveAllFunc = func(path string) error {
		if strings.HasSuffix(path, "icons"+stagedDirSuffix) && pathExists(path) {
			return errors.New("cannot remove")
		}
		return os.RemoveAll(path)
	}

	if err := applyFullUpdate(fixture.extractedDir); err == nil {
		t.Fatalf("expected error")
	}
	osRemoveAllFunc = os.RemoveAll
	os.RemoveAll(filepath.Join(fixture.installDir, "icons"+stagedDirSuffix))
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateSwapFailureRestoresEarlierDirsAndBinary(t *testing.T) {
	fixture := newApplyFixture(t)
	osRenameFunc = func(source, target string) error {
		if source == filepath.Join(fixture.installDir, "translations"+stagedDirSuffix) {
			return errors.New("rename denied")
		}
		return os.Rename(source, target)
	}

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "failed to install new translations") {
		t.Fatalf("expected swap error, got %v", err)
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateScriptsSwapFailureRestoresVenv(t *testing.T) {
	fixture := newApplyFixture(t)
	osRenameFunc = func(source, target string) error {
		if source == filepath.Join(fixture.installDir, "scripts"+stagedDirSuffix) {
			return errors.New("rename denied")
		}
		return os.Rename(source, target)
	}

	if err := applyFullUpdate(fixture.extractedDir); err == nil {
		t.Fatalf("expected swap error")
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateVenvCarryFailureRestoresInstallation(t *testing.T) {
	fixture := newApplyFixture(t)
	osRenameFunc = func(source, target string) error {
		if filepath.Base(source) == venvDirName {
			return errors.New("rename denied")
		}
		return os.Rename(source, target)
	}

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "failed to carry over scripts") {
		t.Fatalf("expected venv carry error, got %v", err)
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateBinaryFailureRestoresAllDirsAndVenv(t *testing.T) {
	fixture := newApplyFixture(t)
	os.Remove(filepath.Join(fixture.extractedDir, fixture.binaryName))
	if err := os.MkdirAll(filepath.Join(fixture.extractedDir, fixture.binaryName), 0755); err != nil {
		t.Fatal(err)
	}

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "failed to copy new binary") {
		t.Fatalf("expected binary copy error, got %v", err)
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateBinaryChmodFailureRestoresEverything(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("chmod is not applied on windows")
	}
	fixture := newApplyFixture(t)
	runtimeGOOS = "linux"
	osChmodFunc = func(string, os.FileMode) error { return errors.New("chmod denied") }
	t.Cleanup(func() { osChmodFunc = os.Chmod })

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "failed to set executable permissions") {
		t.Fatalf("expected chmod error, got %v", err)
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateMissingBinaryTouchesNothing(t *testing.T) {
	fixture := newApplyFixture(t)
	os.Remove(filepath.Join(fixture.extractedDir, fixture.binaryName))

	err := applyFullUpdate(fixture.extractedDir)
	if err == nil || !strings.Contains(err.Error(), "new binary not found") {
		t.Fatalf("expected missing binary error, got %v", err)
	}
	assertInstallUntouched(t, fixture)
}

func TestApplyFullUpdateReplacesStalePreviousDirs(t *testing.T) {
	fixture := newApplyFixture(t)
	writeTestFile(t, filepath.Join(fixture.installDir, "dist"+previousDirSuffix, "stale"), "stale")

	if err := applyFullUpdate(fixture.extractedDir); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	assertNoLeftovers(t, fixture.installDir)
}

func TestApplyFullUpdateSuccessEvenWhenPreviousDirCannotBeRemoved(t *testing.T) {
	fixture := newApplyFixture(t)
	osRemoveAllFunc = func(path string) error {
		if strings.HasSuffix(path, previousDirSuffix) && pathExists(path) {
			return errors.New("busy")
		}
		return os.RemoveAll(path)
	}

	if err := applyFullUpdate(fixture.extractedDir); err != nil {
		t.Fatalf("expected success, got %v", err)
	}
	assertFileContent(t, filepath.Join(fixture.installDir, "dist", "file.txt"), "new-dist")
}

func TestRollbackBinaryWithoutOldFileKeepsCurrentBinary(t *testing.T) {
	fixture := newApplyFixture(t)

	rollbackBinary(fixture.installDir)

	assertFileContent(t, filepath.Join(fixture.installDir, fixture.binaryName), "old-bin")
}

func TestRollbackBinaryRestoresOldFile(t *testing.T) {
	fixture := newApplyFixture(t)
	installedBinary := filepath.Join(fixture.installDir, fixture.binaryName)
	writeTestFile(t, installedBinary+".old", "previous-bin")
	writeTestFile(t, installedBinary, "half-written")

	rollbackBinary(fixture.installDir)

	assertFileContent(t, installedBinary, "previous-bin")
}

func TestFailureTranslationKeyClassifiesReasons(t *testing.T) {
	cases := []struct {
		name        string
		failure     error
		expectedKey string
	}{
		{"disk full wins over extract", errors.Join(errUpdateExtractFailed, &os.PathError{Err: diskFullErrno}), "ERROR_UPDATE_DISK_FULL"},
		{"extract wins over permission", errors.Join(errUpdateExtractFailed, os.ErrPermission), "ERROR_UPDATE_EXTRACT"},
		{"permission", &os.PathError{Op: "open", Err: os.ErrPermission}, "ERROR_UPDATE_PERMISSION"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			key, isSpecific := failureTranslationKey(tc.failure)
			if !isSpecific || key != tc.expectedKey {
				t.Fatalf("expected %s, got %q (%v)", tc.expectedKey, key, isSpecific)
			}
		})
	}
	if _, isSpecific := failureTranslationKey(errors.New("other")); isSpecific {
		t.Fatalf("expected generic failure to have no specific reason")
	}
}
