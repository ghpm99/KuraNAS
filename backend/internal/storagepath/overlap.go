package storagepath

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"
)

type AreaKind string

const (
	AreaStorageRoot       AreaKind = "storage_root"
	AreaColdTier          AreaKind = "cold_tier"
	AreaBackupDestination AreaKind = "backup_destination"
	AreaWatchFolder       AreaKind = "watch_folder"
)

var pathsIgnoreCase = runtime.GOOS == "windows"

// Area is one configured storage location. Label is only set for storage roots.
type Area struct {
	Kind  AreaKind
	Path  string
	Label string
}

// AreasProvider returns every storage area currently configured, enabled or not.
type AreasProvider func() ([]Area, error)

// ErrPathOverlap matches any *OverlapError through errors.Is.
var ErrPathOverlap = errors.New("storage path overlaps another storage area")

type OverlapError struct {
	Area Area
}

func (overlap *OverlapError) Error() string {
	return ErrPathOverlap.Error()
}

func (overlap *OverlapError) Is(target error) bool {
	return target == ErrPathOverlap
}

// FindOverlap returns the first area whose path equals, contains or is
// contained by candidatePath. Areas with an empty path are ignored.
func FindOverlap(candidatePath string, areas []Area) (Area, bool) {
	cleanCandidate := filepath.Clean(candidatePath)
	for _, area := range areas {
		if strings.TrimSpace(area.Path) == "" {
			continue
		}
		cleanArea := filepath.Clean(area.Path)
		if isSameOrInside(cleanCandidate, cleanArea) || isSameOrInside(cleanArea, cleanCandidate) {
			return area, true
		}
	}
	return Area{}, false
}

// IsSamePath reports whether both paths name the same folder, ignoring letter
// case on file systems that do (Windows).
func IsSamePath(firstPath string, secondPath string) bool {
	return comparablePath(firstPath) == comparablePath(secondPath)
}

func comparablePath(path string) string {
	cleanPath := filepath.Clean(path)
	if pathsIgnoreCase {
		return strings.ToLower(cleanPath)
	}
	return cleanPath
}

func isSameOrInside(path string, ancestor string) bool {
	comparableChild := comparablePath(path)
	comparableAncestor := comparablePath(ancestor)
	if comparableChild == comparableAncestor {
		return true
	}
	separator := string(filepath.Separator)
	prefix := strings.TrimSuffix(comparableAncestor, separator) + separator
	return strings.HasPrefix(comparableChild, prefix)
}

// CheckNoOverlap loads the areas from provider, drops those of the excluded
// kind and returns an *OverlapError when candidatePath collides with one of
// the rest. A nil provider means there is nothing to compare against.
func CheckNoOverlap(candidatePath string, provider AreasProvider, excludedKind AreaKind) error {
	if provider == nil {
		return nil
	}
	areas, err := provider()
	if err != nil {
		return err
	}
	otherAreas := make([]Area, 0, len(areas))
	for _, area := range areas {
		if area.Kind != excludedKind {
			otherAreas = append(otherAreas, area)
		}
	}
	if conflicting, hasOverlap := FindOverlap(candidatePath, otherAreas); hasOverlap {
		return &OverlapError{Area: conflicting}
	}
	return nil
}
