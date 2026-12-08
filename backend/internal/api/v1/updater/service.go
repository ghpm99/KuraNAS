package updater

import (
	"archive/zip"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"nas-go/api/api"
	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

const systemUpdateGroupKeyPrefix = "system-update-"

const githubReleaseURL = "https://api.github.com/repos/ghpm99/KuraNAS/releases/latest"

// errReleaseNotFound signals that GitHub has no published release for the repo
// (HTTP 404). This is not a server error: it means there is simply nothing to
// update to, so callers can report "up to date" instead of failing.
var errReleaseNotFound = errors.New("no published release found")

var (
	fetchLatestReleaseFunc = fetchLatestRelease
	getAssetNameFunc       = getAssetName
	downloadFileFunc       = downloadFile
	extractAllFunc         = extractAll
	applyFullUpdateFunc    = applyFullUpdate
	osExecutableFunc       = os.Executable
	evalSymlinksFunc       = filepath.EvalSymlinks
	osRenameFunc           = os.Rename
	osRemoveAllFunc        = os.RemoveAll
	osMkdirAllFunc         = os.MkdirAll
	runtimeGOOS            = runtime.GOOS

	apiHTTPClient      = &http.Client{Timeout: 30 * time.Second}
	downloadHTTPClient = &http.Client{Timeout: 10 * time.Minute}
)

type Notifier interface {
	GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error)
}

type Service struct {
	shutdownFn func()
	notifier   Notifier

	notifiedVersionMutex sync.Mutex
	lastNotifiedVersion  string
}

func NewService() *Service {
	return &Service{}
}

func (s *Service) RestartsAfterApply() bool {
	return s.shutdownFn != nil
}

func (s *Service) SetShutdownFn(fn func()) {
	s.shutdownFn = fn
}

func (s *Service) SetNotifier(notifier Notifier) {
	s.notifier = notifier
}

func (s *Service) markVersionAsNotified(version string) bool {
	s.notifiedVersionMutex.Lock()
	defer s.notifiedVersionMutex.Unlock()
	if s.lastNotifiedVersion == version {
		return false
	}
	s.lastNotifiedVersion = version
	return true
}

func (s *Service) notifyUpdateAvailable(latestVersion string) {
	if s.notifier == nil {
		return
	}
	if !s.markVersionAsNotified(latestVersion) {
		return
	}
	_, err := s.notifier.GroupOrCreate(notifications.CreateNotificationDto{
		Type:     string(notifications.NotificationTypeInfo),
		Title:    i18n.GetMessage("SYSTEM_UPDATE_NOTIF_TITLE"),
		Message:  i18n.Translate("SYSTEM_UPDATE_NOTIF_MESSAGE", latestVersion),
		GroupKey: systemUpdateGroupKeyPrefix + latestVersion,
		Target:   notifications.ScreenTargetOrNil(notifications.NotificationScreenUpdate),
	})
	if err != nil {
		applog.Warn("updater: could not raise update notification", "version", latestVersion, "error", err.Error())
	}
}

func (s *Service) CheckForUpdate() (UpdateStatusDto, error) {
	release, err := fetchLatestReleaseFunc()
	if err != nil {
		if errors.Is(err, errReleaseNotFound) {
			return UpdateStatusDto{
				CurrentVersion:  api.Version,
				UpdateAvailable: false,
			}, nil
		}
		return UpdateStatusDto{}, fmt.Errorf("failed to fetch latest release: %w", err)
	}

	latestVersion := strings.TrimPrefix(release.TagName, "v")
	currentVersion := strings.TrimPrefix(api.Version, "v")

	updateAvailable := compareVersions(currentVersion, latestVersion) < 0

	assetName := getAssetNameFunc()
	var assetSize int64
	for _, asset := range release.Assets {
		if asset.Name == assetName {
			assetSize = asset.Size
			break
		}
	}

	if updateAvailable {
		s.notifyUpdateAvailable(latestVersion)
	}

	return UpdateStatusDto{
		CurrentVersion:  api.Version,
		LatestVersion:   release.TagName,
		UpdateAvailable: updateAvailable,
		ReleaseURL:      release.HTMLURL,
		ReleaseDate:     release.PublishedAt,
		ReleaseNotes:    release.Body,
		AssetName:       assetName,
		AssetSize:       assetSize,
	}, nil
}

func (s *Service) DownloadAndApply() error {
	release, err := fetchLatestReleaseFunc()
	if err != nil {
		return fmt.Errorf("failed to fetch latest release: %w", err)
	}

	assetName := getAssetNameFunc()
	downloadURL, expectedSize, found := findAssetURL(release, assetName)
	if !found {
		return fmt.Errorf("no matching asset found for %s", assetName)
	}

	tmpDir := filepath.Join(os.TempDir(), "kuranas-update")
	if err := os.MkdirAll(tmpDir, 0755); err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(tmpDir)

	zipPath, err := downloadVerifiedPackage(release, assetName, downloadURL, expectedSize, tmpDir)
	if err != nil {
		logUpdateRefusal(err)
		return err
	}

	extractDir := filepath.Join(tmpDir, "extracted")
	if err := extractAllFunc(zipPath, extractDir); err != nil {
		return fmt.Errorf("failed to extract update: %w", err)
	}

	if err := applyFullUpdateFunc(extractDir); err != nil {
		return fmt.Errorf("failed to apply update: %w", err)
	}

	if s.shutdownFn != nil {
		time.AfterFunc(2*time.Second, s.shutdownFn)
	}

	return nil
}

func downloadVerifiedPackage(release GitHubRelease, assetName, downloadURL string, expectedSize int64, tmpDir string) (string, error) {
	expectedChecksum, err := fetchExpectedChecksum(release, assetName, tmpDir)
	if err != nil {
		return "", fmt.Errorf("failed to obtain update checksum: %w", err)
	}

	zipPath := filepath.Join(tmpDir, assetName)
	if err := downloadFileFunc(downloadURL, zipPath, maxUpdatePackageBytes); err != nil {
		return "", fmt.Errorf("failed to download update: %w", err)
	}

	info, err := os.Stat(zipPath)
	if err != nil {
		return "", fmt.Errorf("failed to stat downloaded file: %w", err)
	}
	if info.Size() != expectedSize {
		return "", fmt.Errorf("downloaded file size mismatch: expected %d, got %d", expectedSize, info.Size())
	}

	if err := verifyPackageChecksum(zipPath, expectedChecksum); err != nil {
		return "", fmt.Errorf("failed to verify update package: %w", err)
	}
	return zipPath, nil
}

func logUpdateRefusal(err error) {
	for _, refusal := range []error{errChecksumMissing, errChecksumNoEntry, errChecksumMismatch, errPackageTooLarge} {
		if errors.Is(err, refusal) {
			applog.Error("update refused", "reason", refusal.Error())
			return
		}
	}
}

func fetchLatestRelease() (GitHubRelease, error) {
	req, err := http.NewRequest("GET", githubReleaseURL, nil)
	if err != nil {
		return GitHubRelease{}, err
	}
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "KuraNAS-Updater")

	resp, err := apiHTTPClient.Do(req)
	if err != nil {
		return GitHubRelease{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return GitHubRelease{}, errReleaseNotFound
	}

	if resp.StatusCode != http.StatusOK {
		return GitHubRelease{}, fmt.Errorf("GitHub API returned status %d", resp.StatusCode)
	}

	var release GitHubRelease
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return GitHubRelease{}, err
	}

	return release, nil
}

func getAssetName() string {
	if runtimeGOOS == "windows" {
		return "kuranas-windows.zip"
	}
	return "kuranas-linux.zip"
}

// compareVersions compares two dot-separated version strings (without the "v"
// prefix). It supports both legacy 3-segment SemVer ("1.2.3") and the new
// 4-segment CalVer4 ("26.1.2.3") tags simultaneously.
//
// A tag with more segments is always considered newer than one with fewer, so
// any CalVer4 tag wins over any legacy SemVer tag (the migration is monotonic
// forward). When both have the same number of segments they are compared
// segment by segment. Returns -1 if a < b, 0 if a == b, 1 if a > b.
// Non-numeric versions (e.g. "dev") are treated as the oldest possible.
func compareVersions(a, b string) int {
	aParts := parseVersion(a)
	bParts := parseVersion(b)

	if len(aParts) != len(bParts) {
		if len(aParts) < len(bParts) {
			return -1
		}
		return 1
	}

	for i := range aParts {
		if aParts[i] < bParts[i] {
			return -1
		}
		if aParts[i] > bParts[i] {
			return 1
		}
	}
	return 0
}

// parseVersion splits a version into its numeric segments, preserving how many
// there are (3 for SemVer, 4 for CalVer4) so compareVersions can rank schemes.
// A version that is not purely numeric (e.g. "dev") collapses to a single 0
// segment, which compares older than any real release of either scheme.
func parseVersion(version string) []int {
	segments := strings.Split(version, ".")
	parts := make([]int, len(segments))
	for i, seg := range segments {
		n, err := strconv.Atoi(seg)
		if err != nil {
			return []int{0}
		}
		parts[i] = n
	}
	return parts
}

func downloadFile(url, dest string, maxBytes int64) error {
	resp, err := downloadHTTPClient.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download returned status %d", resp.StatusCode)
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()

	writtenBytes, err := io.Copy(out, io.LimitReader(resp.Body, maxBytes+1))
	if err != nil {
		return err
	}
	if writtenBytes > maxBytes {
		out.Close()
		os.Remove(dest)
		return errPackageTooLarge
	}
	return nil
}

// extractAll extracts all files from the zip archive into destDir.
// It handles both Linux zips (with build/ prefix) and Windows zips (no prefix).
// It includes zip-slip protection.
func extractAll(zipPath, destDir string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	prefix := detectZipPrefix(r.File)

	for _, f := range r.File {
		name := f.Name

		if prefix != "" {
			name = strings.TrimPrefix(name, prefix)
			if name == "" {
				continue
			}
		}

		targetPath := filepath.Join(destDir, filepath.FromSlash(name))

		if !strings.HasPrefix(filepath.Clean(targetPath), filepath.Clean(destDir)+string(os.PathSeparator)) {
			return fmt.Errorf("zip-slip detected: %s", f.Name)
		}

		if f.FileInfo().IsDir() {
			if err := osMkdirAllFunc(targetPath, 0755); err != nil {
				return fmt.Errorf("failed to create directory %s: %w", targetPath, err)
			}
			continue
		}

		if err := osMkdirAllFunc(filepath.Dir(targetPath), 0755); err != nil {
			return fmt.Errorf("failed to create parent directory for %s: %w", targetPath, err)
		}

		if err := extractFile(f, targetPath); err != nil {
			return fmt.Errorf("failed to extract %s: %w", f.Name, err)
		}
	}

	return nil
}

// detectZipPrefix checks if all files in the zip share a common top-level directory prefix
// (e.g. "build/"). Returns the prefix to strip, or empty string if no common prefix.
func detectZipPrefix(files []*zip.File) string {
	if len(files) == 0 {
		return ""
	}

	var firstDir string
	for _, f := range files {
		parts := strings.SplitN(filepath.ToSlash(f.Name), "/", 2)
		if len(parts) < 2 {
			return ""
		}
		dir := parts[0] + "/"
		if firstDir == "" {
			firstDir = dir
		} else if dir != firstDir {
			return ""
		}
	}

	return firstDir
}

func extractFile(f *zip.File, targetPath string) error {
	rc, err := f.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, rc)
	return err
}

// applyFullUpdate copies all extracted files to the installation directory.
// For the binary, it uses the rename-to-.old trick (works on Windows even while running).
// For other directories (dist, translations, scripts, icons, downloads), it replaces them in place.
// The scripts/.venv directory is preserved if it exists.
func applyFullUpdate(extractedDir string) error {
	installDir, err := getInstallDir()
	if err != nil {
		return err
	}

	if err := applyBinaryUpdate(extractedDir, installDir); err != nil {
		return err
	}

	assetDirs := []string{"dist", "icons", "translations", "scripts", "downloads"}
	for _, dir := range assetDirs {
		srcDir := filepath.Join(extractedDir, dir)
		if _, err := os.Stat(srcDir); os.IsNotExist(err) {
			continue
		}

		dstDir := filepath.Join(installDir, dir)

		if dir == "scripts" {
			if err := updateScriptsDir(srcDir, dstDir); err != nil {
				return fmt.Errorf("failed to update %s: %w", dir, err)
			}
			continue
		}

		if err := osRemoveAllFunc(dstDir); err != nil {
			return fmt.Errorf("failed to remove old %s: %w", dir, err)
		}
		if err := copyDir(srcDir, dstDir); err != nil {
			return fmt.Errorf("failed to copy new %s: %w", dir, err)
		}
	}

	return nil
}

func getInstallDir() (string, error) {
	exePath, err := osExecutableFunc()
	if err != nil {
		return "", fmt.Errorf("failed to get executable path: %w", err)
	}

	exePath, err = evalSymlinksFunc(exePath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve symlinks: %w", err)
	}

	return filepath.Dir(exePath), nil
}

func applyBinaryUpdate(extractedDir, installDir string) error {
	binaryName := "kuranas"
	if runtimeGOOS == "windows" {
		binaryName = "kuranas.exe"
	}

	newBinaryPath := filepath.Join(extractedDir, binaryName)
	if _, err := os.Stat(newBinaryPath); os.IsNotExist(err) {
		return fmt.Errorf("new binary not found in extracted files: %s", binaryName)
	}

	currentPath := filepath.Join(installDir, binaryName)
	oldPath := currentPath + ".old"

	// Remove previous .old if it exists
	os.Remove(oldPath)

	if err := osRenameFunc(currentPath, oldPath); err != nil {
		return fmt.Errorf("failed to rename current binary: %w", err)
	}

	if err := copyFile(newBinaryPath, currentPath); err != nil {
		osRenameFunc(oldPath, currentPath)
		return fmt.Errorf("failed to copy new binary: %w", err)
	}

	if runtimeGOOS != "windows" {
		if err := os.Chmod(currentPath, 0755); err != nil {
			return fmt.Errorf("failed to set executable permissions: %w", err)
		}
	}

	return nil
}

// updateScriptsDir replaces the scripts directory while preserving .venv
func updateScriptsDir(srcDir, dstDir string) error {
	venvDir := filepath.Join(dstDir, ".venv")
	venvBackup := filepath.Join(filepath.Dir(dstDir), ".venv-backup")

	hasVenv := false
	if _, err := os.Stat(venvDir); err == nil {
		hasVenv = true
		if err := osRenameFunc(venvDir, venvBackup); err != nil {
			return fmt.Errorf("failed to backup .venv: %w", err)
		}
	}

	if err := osRemoveAllFunc(dstDir); err != nil {
		if hasVenv {
			osRenameFunc(venvBackup, venvDir)
		}
		return fmt.Errorf("failed to remove old scripts: %w", err)
	}

	if err := copyDir(srcDir, dstDir); err != nil {
		if hasVenv {
			osMkdirAllFunc(dstDir, 0755)
			osRenameFunc(venvBackup, venvDir)
		}
		return fmt.Errorf("failed to copy new scripts: %w", err)
	}

	if hasVenv {
		if err := osRenameFunc(venvBackup, venvDir); err != nil {
			return fmt.Errorf("failed to restore .venv: %w", err)
		}
	}

	return nil
}

func copyFile(src, dst string) error {
	srcFile, err := os.Open(src)
	if err != nil {
		return err
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	return err
}

func copyDir(src, dst string) error {
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		relPath, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}

		targetPath := filepath.Join(dst, relPath)

		if info.IsDir() {
			return osMkdirAllFunc(targetPath, 0755)
		}

		return copyFile(path, targetPath)
	})
}
