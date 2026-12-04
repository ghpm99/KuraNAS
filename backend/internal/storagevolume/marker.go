// Package storagevolume guards the external folders KuraNAS writes to (the
// backup destination and the cold tier). A folder only counts as present when
// it carries the marker file, so an unmounted mount point, which exists as an
// empty directory on the system disk, is never mistaken for the real volume.
package storagevolume

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const (
	MarkerFileName     = ".kuranas-volume"
	RootMarkerFileName = ".kuranas-root"
)

var ErrVolumeUnavailable = errors.New("storagevolume: volume is unavailable")

// IsPresent reports whether baseDir exists, is a directory and holds the marker.
func IsPresent(baseDir string) bool {
	return isMarked(baseDir, MarkerFileName)
}

// IsInsidePresentVolume reports whether some folder above path holds the
// volume marker, that is, whether path lives on a connected KuraNAS volume.
func IsInsidePresentVolume(path string) bool {
	for folder := filepath.Dir(path); ; folder = filepath.Dir(folder) {
		if IsPresent(folder) {
			return true
		}
		if filepath.Dir(folder) == folder {
			return false
		}
	}
}

// IsRootPresent reports whether rootDir exists, is a directory and holds the
// storage root marker.
func IsRootPresent(rootDir string) bool {
	return isMarked(rootDir, RootMarkerFileName)
}

// IsMarkerFile reports whether name is one of the KuraNAS marker file names.
func IsMarkerFile(name string) bool {
	return name == MarkerFileName || name == RootMarkerFileName
}

func isMarked(baseDir string, markerName string) bool {
	if !isDirectory(baseDir) {
		return false
	}
	markerInfo, err := os.Stat(filepath.Join(baseDir, markerName))
	return err == nil && markerInfo.Mode().IsRegular()
}

// Initialize writes the marker into an existing baseDir. It never creates
// baseDir; a missing or unwritable folder yields ErrVolumeUnavailable.
func Initialize(baseDir string) error {
	return initializeMarker(baseDir, MarkerFileName)
}

// InitializeRoot writes the root marker into an existing rootDir. It never
// creates rootDir; a missing or unwritable folder yields ErrVolumeUnavailable.
func InitializeRoot(rootDir string) error {
	return initializeMarker(rootDir, RootMarkerFileName)
}

func initializeMarker(baseDir string, markerName string) error {
	if !isDirectory(baseDir) {
		return fmt.Errorf("%w: %q is not an existing directory", ErrVolumeUnavailable, baseDir)
	}
	if err := writeMarker(baseDir, markerName); err != nil {
		return fmt.Errorf("%w: %v", ErrVolumeUnavailable, err)
	}
	return nil
}

// Require adopts a legacy folder (see AdoptLegacy) and then demands that the
// volume is present, returning ErrVolumeUnavailable otherwise.
func Require(baseDir string, legacyContentNames ...string) error {
	return requireMarker(baseDir, MarkerFileName, legacyContentNames)
}

// RequireRoot adopts a legacy storage root (existing, unmarked, with any
// content) and then demands the root marker, returning ErrVolumeUnavailable
// otherwise. An empty folder is never adopted.
func RequireRoot(rootDir string) error {
	return requireMarker(rootDir, RootMarkerFileName, nil)
}

func requireMarker(baseDir string, markerName string, legacyContentNames []string) error {
	if err := adoptLegacy(baseDir, markerName, legacyContentNames); err != nil {
		return err
	}
	if !isMarked(baseDir, markerName) {
		return fmt.Errorf("%w: %q", ErrVolumeUnavailable, baseDir)
	}
	return nil
}

// AdoptLegacy writes the marker into a folder created before markers existed:
// it exists, has no marker and already holds KuraNAS content. With no
// legacyContentNames any entry counts as content; otherwise only entries with
// those names do. An empty folder is never adopted.
func AdoptLegacy(baseDir string, legacyContentNames ...string) error {
	return adoptLegacy(baseDir, MarkerFileName, legacyContentNames)
}

func adoptLegacy(baseDir string, markerName string, legacyContentNames []string) error {
	if !isDirectory(baseDir) || isMarked(baseDir, markerName) {
		return nil
	}
	if !hasLegacyContent(baseDir, legacyContentNames) {
		return nil
	}
	if err := writeMarker(baseDir, markerName); err != nil {
		return fmt.Errorf("%w: %v", ErrVolumeUnavailable, err)
	}
	return nil
}

func hasLegacyContent(baseDir string, legacyContentNames []string) bool {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		return false
	}
	for _, entry := range entries {
		if IsMarkerFile(entry.Name()) {
			continue
		}
		if len(legacyContentNames) == 0 {
			return true
		}
		for _, name := range legacyContentNames {
			if entry.Name() == name {
				return true
			}
		}
	}
	return false
}

func writeMarker(baseDir string, markerName string) error {
	return os.WriteFile(filepath.Join(baseDir, markerName), []byte("kuranas\n"), 0o644)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
