//go:build !windows

package systemmonitor

import (
	"context"
	"net/netip"
	"os"
	"syscall"
)

const (
	errConnectionRefused = syscall.ECONNREFUSED
	linuxRouteTablePath  = "/proc/net/route"
)

var diskFailureCodes = map[syscall.Errno]bool{
	syscall.EIO:   true,
	syscall.ENXIO: true,
	syscall.EROFS: true,
}

func lookUpDefaultGateway(context.Context) (netip.Addr, error) {
	routeTable, err := os.ReadFile(linuxRouteTablePath)
	if err != nil {
		return netip.Addr{}, err
	}
	return parseLinuxDefaultGateway(string(routeTable))
}

func newSystemLogReader() SystemLogReaderInterface {
	return nil
}
