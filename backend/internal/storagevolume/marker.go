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

const MarkerFileName = ".kuranas-volume"

var ErrVolumeUnavailable = errors.New("storagevolume: volume is unavailable")

// IsPresent reports whether baseDir exists, is a directory and holds the marker.
func IsPresent(baseDir string) bool {
	if !isDirectory(baseDir) {
		return false
	}
	markerInfo, err := os.Stat(filepath.Join(baseDir, MarkerFileName))
	return err == nil && markerInfo.Mode().IsRegular()
}

// Initialize writes the marker into an existing baseDir. It never creates
// baseDir; a missing or unwritable folder yields ErrVolumeUnavailable.
func Initialize(baseDir string) error {
	if !isDirectory(baseDir) {
		return fmt.Errorf("%w: %q is not an existing directory", ErrVolumeUnavailable, baseDir)
	}
	if err := writeMarker(baseDir); err != nil {
		return fmt.Errorf("%w: %v", ErrVolumeUnavailable, err)
	}
	return nil
}

// Require adopts a legacy folder (see AdoptLegacy) and then demands that the
// volume is present, returning ErrVolumeUnavailable otherwise.
func Require(baseDir string, legacyContentNames ...string) error {
	if err := AdoptLegacy(baseDir, legacyContentNames...); err != nil {
		return err
	}
	if !IsPresent(baseDir) {
		return fmt.Errorf("%w: %q", ErrVolumeUnavailable, baseDir)
	}
	return nil
}

// AdoptLegacy writes the marker into a folder created before markers existed:
// it exists, has no marker and already holds KuraNAS content. With no
// legacyContentNames any entry counts as content; otherwise only entries with
// those names do. An empty folder is never adopted.
func AdoptLegacy(baseDir string, legacyContentNames ...string) error {
	if !isDirectory(baseDir) || IsPresent(baseDir) {
		return nil
	}
	if !hasLegacyContent(baseDir, legacyContentNames) {
		return nil
	}
	if err := writeMarker(baseDir); err != nil {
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
		if entry.Name() == MarkerFileName {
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

func writeMarker(baseDir string) error {
	return os.WriteFile(filepath.Join(baseDir, MarkerFileName), []byte("kuranas\n"), 0o644)
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
