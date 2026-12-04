package files

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	queries "nas-go/api/pkg/database/queries/files"
	"nas-go/api/pkg/utils"
)

// Disk → database synchronization for file operations. After a disk operation
// succeeds, these update the affected home_file rows in the same transaction so
// an immediate read reflects the new state; the async rescan stays as a safety
// net, not the primary sync mechanism.

// UpdateDescendantPaths rewrites the path prefix of every descendant of a
// moved/renamed directory (the directory's own row is updated separately).
// Returns the number of affected rows.
func (r *Repository) UpdateDescendantPaths(transaction *sql.Tx, oldPath string, newPath string) (int64, error) {
	result, err := transaction.Exec(
		queries.UpdateDescendantPathsQuery,
		oldPath,
		newPath,
		oldPath+string(filepath.Separator),
	)
	if err != nil {
		return 0, fmt.Errorf("UpdateDescendantPaths: %w", err)
	}
	return result.RowsAffected()
}

// DeleteFileByID hard-deletes a single home_file row. Unlike the soft-delete
// subtree flow, this physically removes the record; it exists for rolling back
// a pre-registered stub row (e.g. a capture promotion whose move failed) and
// must not be used for user-initiated deletions (those go through trash).
func (r *Repository) DeleteFileByID(transaction *sql.Tx, id int) error {
	if _, err := transaction.Exec(queries.DeleteFileByIDQuery, id); err != nil {
		return fmt.Errorf("DeleteFileByID: %w", err)
	}
	return nil
}

// MarkDeletedSubtree soft-deletes the row at path and every descendant row.
// Returns the number of affected rows.
func (r *Repository) MarkDeletedSubtree(transaction *sql.Tx, path string, deletedAt time.Time) (int64, error) {
	result, err := transaction.Exec(
		queries.MarkDeletedSubtreeQuery,
		path,
		deletedAt,
		path+string(filepath.Separator),
	)
	if err != nil {
		return 0, fmt.Errorf("MarkDeletedSubtree: %w", err)
	}
	return result.RowsAffected()
}

// RestoreSubtree revives the soft-deleted row at path and every descendant
// row — the inverse of MarkDeletedSubtree. Returns the number of affected rows.
func (r *Repository) RestoreSubtree(transaction *sql.Tx, path string) (int64, error) {
	result, err := transaction.Exec(
		queries.RestoreSubtreeQuery,
		path,
		path+string(filepath.Separator),
	)
	if err != nil {
		return 0, fmt.Errorf("RestoreSubtree: %w", err)
	}
	return result.RowsAffected()
}

// DeleteDeletedSubtree hard-deletes the soft-deleted row at path and every
// soft-deleted descendant row. Returns the number of removed rows.
func (r *Repository) DeleteDeletedSubtree(transaction *sql.Tx, path string) (int64, error) {
	result, err := transaction.Exec(
		queries.DeleteDeletedSubtreeQuery,
		path,
		path+string(filepath.Separator),
	)
	if err != nil {
		return 0, fmt.Errorf("DeleteDeletedSubtree: %w", err)
	}
	return result.RowsAffected()
}

// logSyncFailure records a failed disk→database sync. The disk operation
// already succeeded and stays authoritative; the pending ScanDirTask
// reconciles the rows later, so the operation still reports success.
func (s *Service) logSyncFailure(operation string, path string, err error) {
	log.Printf("%s: database sync failed for %q (rescan will reconcile): %v", operation, path, err)
}

// syncMovedRows updates the moved/renamed row and, when it is a directory,
// rewrites the path prefix of every descendant — all in one transaction.
func (s *Service) syncMovedRows(file FileDto, destinationPath string) error {
	return s.syncMovedRowsRehomingCold(file, destinationPath, nil)
}

func (s *Service) syncMovedRowsAcrossRoots(file FileDto, destinationPath string, coldDescendants []FileModel) error {
	file.PhysicalPath = ""
	return s.syncMovedRowsRehomingCold(file, destinationPath, coldDescendants)
}

func (s *Service) syncMovedRowsRehomingCold(file FileDto, destinationPath string, coldDescendants []FileModel) error {
	oldPath := file.Path

	file.Name = filepath.Base(destinationPath)
	file.Path = destinationPath
	file.ParentPath = filepath.Dir(destinationPath)
	if file.Type == File {
		file.Format = utils.ExtensionOf(file.Name)
	}

	fileModel, err := file.ToModel()
	if err != nil {
		return err
	}

	return s.withTransaction(func(tx *sql.Tx) error {
		if _, err := s.Repository.UpdateFile(tx, fileModel); err != nil {
			return err
		}
		if file.Type != Directory {
			return nil
		}
		if _, err := s.Repository.UpdateDescendantPaths(tx, oldPath, destinationPath); err != nil {
			return err
		}
		return s.clearColdDescendantPhysicalPaths(tx, oldPath, destinationPath, coldDescendants)
	})
}

func (s *Service) clearColdDescendantPhysicalPaths(tx *sql.Tx, oldDirectoryPath string, newDirectoryPath string, coldDescendants []FileModel) error {
	for _, coldDescendant := range coldDescendants {
		coldDescendant.Path = newDirectoryPath + strings.TrimPrefix(coldDescendant.Path, oldDirectoryPath)
		coldDescendant.ParentPath = filepath.Dir(coldDescendant.Path)
		coldDescendant.PhysicalPath = sql.NullString{}
		if _, err := s.Repository.UpdateFile(tx, coldDescendant); err != nil {
			return err
		}
	}
	return nil
}

// syncDeletedRows soft-deletes the row at the removed path and its whole
// subtree, so listings stop showing them before the reconciliation scan runs.
func (s *Service) syncDeletedRows(path string) error {
	return s.withTransaction(func(tx *sql.Tx) error {
		_, err := s.Repository.MarkDeletedSubtree(tx, path, time.Now())
		return err
	})
}

// RemoveSubtreeFromIndex takes the row at path and its whole subtree out of the
// index by soft-deleting them. Nothing on disk is touched.
func (s *Service) RemoveSubtreeFromIndex(path string) error {
	return s.syncDeletedRows(path)
}

// RestoreSubtree revives the home_file rows of a subtree that came back from
// the trash, so listings show it again before the reconciliation scan runs.
func (s *Service) RestoreSubtree(path string) error {
	return s.withTransaction(func(tx *sql.Tx) error {
		_, err := s.Repository.RestoreSubtree(tx, path)
		return err
	})
}

// PurgeDeletedSubtree finishes a trash purge: the cold copies of the deleted
// descendants are removed from the cold volume (they never moved into the
// trash) and the soft-deleted home_file rows of the subtree are dropped. A cold
// copy that cannot be removed keeps its row, so the leftover stays traceable.
func (s *Service) PurgeDeletedSubtree(path string) error {
	if err := s.removeColdCopiesOfDeletedDescendants(path); err != nil {
		return err
	}
	return s.withTransaction(func(tx *sql.Tx) error {
		_, err := s.Repository.DeleteDeletedSubtree(tx, path)
		return err
	})
}

func (s *Service) removeColdCopiesOfDeletedDescendants(path string) error {
	deletedColdDescendants, err := s.listDeletedColdDescendants(path)
	if err != nil {
		return err
	}
	for _, descendant := range deletedColdDescendants {
		if err := removeColdCopy(descendant.PhysicalPath.String); err != nil {
			return fmt.Errorf("remove cold copy of %q: %w", descendant.Path, err)
		}
	}
	return nil
}

// syncPathRow inserts the row for a path just materialized on disk, reviving
// the soft-deleted row when the same path is recreated instead of duplicating it.
func (s *Service) syncPathRow(path string) error {
	info, err := os.Stat(path)
	if err != nil {
		return err
	}

	fileDto := FileDto{Path: path, ParentPath: filepath.Dir(path)}
	if err := fileDto.ParseFileInfoToFileDto(info); err != nil {
		return err
	}

	existing, err := s.GetFileByNameAndPath(fileDto.Name, fileDto.Path)
	if err == nil {
		existing.Size = fileDto.Size
		existing.UpdatedAt = fileDto.UpdatedAt
		existing.DeletedAt = utils.Optional[time.Time]{}
		_, err = s.UpdateFile(existing)
		return err
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return err
	}

	_, err = s.CreateFile(fileDto)
	return err
}
