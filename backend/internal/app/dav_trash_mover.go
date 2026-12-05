package app

import (
	"database/sql"
	"errors"
	"os"
	"path/filepath"

	"nas-go/api/internal/api/v1/files"
	"nas-go/api/internal/api/v1/trash"
)

type indexedFileResolver interface {
	GetFileByNameAndPath(name string, path string) (files.FileDto, error)
	DeleteFileFromDisk(id int, permanent bool) error
}

// davTrashMover sends WebDAV deletes to the trash. Indexed entries go through
// the files service (soft-deleting rows, handling tiered copies); entries the
// scan has not indexed yet go straight to the trash bin. Directories not yet
// indexed are registered with size 0.
type davTrashMover struct {
	indexedFiles indexedFileResolver
	trashBin     trash.ServiceInterface
}

func newDavTrashMover(indexedFiles indexedFileResolver, trashBin trash.ServiceInterface) davTrashMover {
	return davTrashMover{indexedFiles: indexedFiles, trashBin: trashBin}
}

func (mover davTrashMover) MoveToTrash(absolutePath string) error {
	indexedFile, err := mover.indexedFiles.GetFileByNameAndPath(filepath.Base(absolutePath), absolutePath)
	if err == nil {
		return mover.indexedFiles.DeleteFileFromDisk(indexedFile.ID, false)
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}
	return mover.trashUnindexedEntry(absolutePath)
}

func (mover davTrashMover) trashUnindexedEntry(absolutePath string) error {
	entryInfo, err := os.Lstat(absolutePath)
	if err != nil {
		return err
	}
	var entrySize int64
	if !entryInfo.IsDir() {
		entrySize = entryInfo.Size()
	}
	return mover.trashBin.MoveToTrash(absolutePath, entrySize)
}
