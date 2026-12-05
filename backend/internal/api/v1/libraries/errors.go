package libraries

import "errors"

var (
	ErrInvalidCategory  = errors.New("invalid library category")
	ErrPathOutsideRoots = errors.New("path must be inside an enabled storage root")
	ErrPathNotExists    = errors.New("the specified path does not exist")
)
