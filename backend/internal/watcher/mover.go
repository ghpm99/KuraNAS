package watcher

import (
	"errors"
	"fmt"
	"io"
	"nas-go/api/internal/roots"
	"os"
	"path/filepath"
	"strconv"
)

var errLibraryRootUnavailable = errors.New("library root unavailable")

func MoveToLibrary(file ScannedFile, libraryPath string) (string, error) {
	if _, isAvailable := roots.AvailableOwnerOf(libraryPath); !isAvailable {
		return "", fmt.Errorf("%w: %s", errLibraryRootUnavailable, libraryPath)
	}
	targetDir := filepath.Join(libraryPath, filepath.Dir(file.RelativePath))
	if err := os.MkdirAll(targetDir, 0755); err != nil {
		return "", fmt.Errorf("create library path: %w", err)
	}

	targetPath, err := resolveFileConflict(filepath.Join(targetDir, filepath.Base(file.SourcePath)))
	if err != nil {
		return "", err
	}

	if err := moveFile(file.SourcePath, targetPath); err != nil {
		return "", err
	}

	return targetPath, nil
}

func resolveFileConflict(targetPath string) (string, error) {
	dir := filepath.Dir(targetPath)
	name := filepath.Base(targetPath)
	ext := filepath.Ext(name)
	base := name[:len(name)-len(ext)]

	candidate := targetPath
	for idx := 1; ; idx++ {
		_, err := os.Stat(candidate)
		if errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
		if err != nil {
			return "", fmt.Errorf("resolve conflict stat: %w", err)
		}
		candidate = filepath.Join(dir, base+"_"+strconv.Itoa(idx)+ext)
	}
}

const partialCopyPattern = ".watch-import-*.part"

var errIncompleteCopy = errors.New("incomplete copy")

var renameWithinVolume = os.Rename

func moveFile(sourcePath string, targetPath string) error {
	if err := renameWithinVolume(sourcePath, targetPath); err == nil {
		return nil
	}

	partialPath, err := copyToPartial(sourcePath, filepath.Dir(targetPath))
	if err != nil {
		return err
	}
	if err := os.Rename(partialPath, targetPath); err != nil {
		os.Remove(partialPath)
		return fmt.Errorf("rename partial copy: %w", err)
	}
	if err := os.Remove(sourcePath); err != nil {
		return fmt.Errorf("remove source file: %w", err)
	}
	return nil
}

func copyToPartial(sourcePath string, targetDir string) (string, error) {
	source, err := os.Open(sourcePath)
	if err != nil {
		return "", fmt.Errorf("open source file: %w", err)
	}
	defer source.Close()

	sourceInfo, err := source.Stat()
	if err != nil {
		return "", fmt.Errorf("stat source file: %w", err)
	}

	partial, err := os.CreateTemp(targetDir, partialCopyPattern)
	if err != nil {
		return "", fmt.Errorf("create partial copy: %w", err)
	}
	partialPath := partial.Name()
	copiedBytes, copyErr := io.Copy(partial, source)
	closeErr := partial.Close()
	verifyErr := verifyCopy(copiedBytes, sourceInfo.Size(), copyErr, closeErr)
	if verifyErr != nil {
		os.Remove(partialPath)
		return "", verifyErr
	}
	return partialPath, nil
}

func verifyCopy(copiedBytes int64, sourceSize int64, copyErr error, closeErr error) error {
	if copyErr != nil {
		return fmt.Errorf("copy file: %w", copyErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close partial copy: %w", closeErr)
	}
	if copiedBytes != sourceSize {
		return fmt.Errorf("%w: copied %d of %d bytes", errIncompleteCopy, copiedBytes, sourceSize)
	}
	return nil
}
