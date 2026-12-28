package systemmonitor

import (
	"encoding/hex"
	"net/netip"
	"regexp"
	"strings"
)

var windowsDefaultRoutePattern = regexp.MustCompile(`(?m)^\s*0\.0\.0\.0\s+0\.0\.0\.0\s+(\d+\.\d+\.\d+\.\d+)\s+\d+\.\d+\.\d+\.\d+\s+\d+`)

func parseWindowsDefaultGateway(routeTable string) (netip.Addr, error) {
	match := windowsDefaultRoutePattern.FindStringSubmatch(routeTable)
	if match == nil {
		return netip.Addr{}, errNoDefaultGateway
	}
	return netip.ParseAddr(match[1])
}

func parseLinuxDefaultGateway(routeTable string) (netip.Addr, error) {
	for line := range strings.Lines(routeTable) {
		columns := strings.Fields(line)
		isDefaultRoute := len(columns) > 2 && columns[1] == "00000000"
		if !isDefaultRoute {
			continue
		}
		octets, err := hex.DecodeString(columns[2])
		if err != nil || len(octets) != 4 {
			continue
		}
		return netip.AddrFrom4([4]byte{octets[3], octets[2], octets[1], octets[0]}), nil
	}
	return netip.Addr{}, errNoDefaultGateway
}
