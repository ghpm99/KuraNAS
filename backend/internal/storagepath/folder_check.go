package storagepath

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrPathEmpty        = errors.New("storage path is empty")
	ErrPathRelative     = errors.New("storage path is not absolute")
	ErrPathMissing      = errors.New("storage path does not exist")
	ErrPathNotDirectory = errors.New("storage path is not a directory")
	ErrPathNotReadable  = errors.New("storage path is not readable")
	ErrPathNotWritable  = errors.New("storage path is not writable")
)

// CheckAbsolute trims and cleans candidate, rejecting empty and relative
// paths. It never touches the disk.
func CheckAbsolute(candidate string) (string, error) {
	trimmed := strings.TrimSpace(candidate)
	if trimmed == "" {
		return "", ErrPathEmpty
	}
	if !filepath.IsAbs(trimmed) {
		return "", ErrPathRelative
	}
	return filepath.Clean(trimmed), nil
}

// CheckFolder validates that candidate is an absolute, existing, readable and
// writable directory, and returns its cleaned path. Each failure is reported
// with its own sentinel error.
func CheckFolder(candidate string) (string, error) {
	cleanPath, err := CheckAbsolute(candidate)
	if err != nil {
		return "", err
	}

	info, err := os.Stat(cleanPath)
	if err != nil {
		return "", ErrPathMissing
	}
	if !info.IsDir() {
		return "", ErrPathNotDirectory
	}
	if _, err := os.ReadDir(cleanPath); err != nil {
		return "", ErrPathNotReadable
	}
	if err := checkWritable(cleanPath); err != nil {
		return "", ErrPathNotWritable
	}
	return cleanPath, nil
}

func checkWritable(directory string) error {
	probe, err := os.CreateTemp(directory, ".kuranas-write-check-*")
	if err != nil {
		return err
	}
	probeName := probe.Name()
	closeErr := probe.Close()
	removeErr := os.Remove(probeName)
	if closeErr != nil {
		return closeErr
	}
	return removeErr
}
