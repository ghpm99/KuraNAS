//go:build windows

package systemmonitor

import (
	"context"
	"net/netip"
	"os/exec"
	"syscall"

	"golang.org/x/sys/windows"
)

const errConnectionRefused = windows.WSAECONNREFUSED

var diskFailureCodes = map[syscall.Errno]bool{
	syscall.Errno(windows.ERROR_NOT_READY):            true,
	syscall.Errno(windows.ERROR_CRC):                  true,
	syscall.Errno(windows.ERROR_SECTOR_NOT_FOUND):     true,
	syscall.Errno(windows.ERROR_WRITE_FAULT):          true,
	syscall.Errno(windows.ERROR_READ_FAULT):           true,
	syscall.Errno(windows.ERROR_GEN_FAILURE):          true,
	syscall.Errno(windows.ERROR_SEM_TIMEOUT):          true,
	syscall.Errno(windows.ERROR_IO_DEVICE):            true,
	syscall.Errno(windows.ERROR_DEVICE_NOT_CONNECTED): true,
	syscall.Errno(windows.ERROR_FILE_CORRUPT):         true,
	syscall.Errno(windows.ERROR_DISK_CORRUPT):         true,
}

func lookUpDefaultGateway(ctx context.Context) (netip.Addr, error) {
	routeTable, err := exec.CommandContext(ctx, "route", "print", "-4", "0.0.0.0").Output()
	if err != nil {
		return netip.Addr{}, err
	}
	return parseWindowsDefaultGateway(string(routeTable))
}

func newSystemLogReader() SystemLogReaderInterface {
	return &windowsLogReader{runQuery: func(ctx context.Context, arguments ...string) ([]byte, error) {
		return exec.CommandContext(ctx, "wevtutil", arguments...).Output()
	}}
}
