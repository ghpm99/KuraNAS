package storageroots

import "errors"

var (
	// ErrRootNotFound — id not registered.
	ErrRootNotFound = errors.New("storage root not found")
	// ErrInvalidRootPath — the root could not be initialized on disk.
	ErrInvalidRootPath = errors.New("invalid storage root path")
	// ErrDuplicateRoot — path or label already registered.
	ErrDuplicateRoot = errors.New("storage root already registered")
	// ErrInvalidRootLabel — empty or path-like label.
	ErrInvalidRootLabel = errors.New("invalid storage root label")
	// ErrPrimaryRootImmutable — the seeded primary root cannot be disabled/removed.
	ErrPrimaryRootImmutable = errors.New("the primary storage root cannot be disabled or removed")
)

// ErrRootUnavailable — the root's disk is not connected, the folder is gone or its volume cannot be read.
var ErrRootUnavailable = errors.New("storage root unavailable")
