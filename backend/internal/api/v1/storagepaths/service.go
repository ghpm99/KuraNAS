package storagepaths

import (
	"errors"

	"nas-go/api/internal/storagepath"
)

// ErrUnknownAreaKind flags a kind that is not one of the storage area kinds.
var ErrUnknownAreaKind = errors.New("storagepaths: unknown area kind")

type Service struct {
	areasProvider storagepath.AreasProvider
}

func NewService(areasProvider storagepath.AreasProvider) *Service {
	return &Service{areasProvider: areasProvider}
}

// CheckPath validates candidatePath as a new area of the given kind: the
// folder checks of storagepath.CheckFolder, then overlap with every other
// configured area. Returns nil when the path is usable.
func (s *Service) CheckPath(candidatePath string, kind string) error {
	areaKind, err := parseAreaKind(kind)
	if err != nil {
		return err
	}
	cleanPath, err := storagepath.CheckFolder(candidatePath)
	if err != nil {
		return err
	}
	return storagepath.CheckNoOverlap(cleanPath, s.areasProvider, kindExcludedFromOverlap(areaKind))
}

func parseAreaKind(kind string) (storagepath.AreaKind, error) {
	switch storagepath.AreaKind(kind) {
	case storagepath.AreaStorageRoot, storagepath.AreaColdTier, storagepath.AreaBackupDestination, storagepath.AreaWatchFolder:
		return storagepath.AreaKind(kind), nil
	}
	return "", ErrUnknownAreaKind
}

func kindExcludedFromOverlap(areaKind storagepath.AreaKind) storagepath.AreaKind {
	if areaKind == storagepath.AreaStorageRoot || areaKind == storagepath.AreaWatchFolder {
		return ""
	}
	return areaKind
}
