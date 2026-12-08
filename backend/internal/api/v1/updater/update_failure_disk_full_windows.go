//go:build windows

package updater

import (
	"errors"
	"syscall"
)

const (
	windowsErrorHandleDiskFull syscall.Errno = 39
	windowsErrorDiskFull       syscall.Errno = 112
)

func isDiskFullError(err error) bool {
	return errors.Is(err, windowsErrorDiskFull) || errors.Is(err, windowsErrorHandleDiskFull)
}
