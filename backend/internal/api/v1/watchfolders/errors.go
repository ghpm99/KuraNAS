package watchfolders

import "errors"

var (
	ErrPathAlreadyWatched      = errors.New("watch folder path already watched")
	ErrPathOverlapsWatchFolder = errors.New("watch folder path overlaps another watch folder")
	ErrWatchFolderNotFound     = errors.New("watch folder not found")
	ErrInvalidWatchFolderID    = errors.New("invalid watch folder id")
)
