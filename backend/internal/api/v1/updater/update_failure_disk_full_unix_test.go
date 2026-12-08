//go:build !windows

package updater

import "syscall"

const diskFullErrno = syscall.ENOSPC
