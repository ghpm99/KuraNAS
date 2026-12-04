package storagepath

import (
	"errors"
	"path/filepath"
	"strings"
)

type AreaKind string

const (
	AreaStorageRoot       AreaKind = "storage_root"
	AreaColdTier          AreaKind = "cold_tier"
	AreaBackupDestination AreaKind = "backup_destination"
)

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

func isSameOrInside(path string, ancestor string) bool {
	if path == ancestor {
		return true
	}
	separator := string(filepath.Separator)
	prefix := strings.TrimSuffix(ancestor, separator) + separator
	return strings.HasPrefix(path, prefix)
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
