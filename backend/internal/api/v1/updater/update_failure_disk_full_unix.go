//go:build !windows

package updater

import (
	"errors"
	"syscall"
)

func isDiskFullError(err error) bool {
	return errors.Is(err, syscall.ENOSPC)
}
