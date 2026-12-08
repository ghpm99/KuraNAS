package app

import "strings"

const systemdStoppingState = "stopping"

// IsSystemdStoppingState reports whether the output of `systemctl
// is-system-running` says the host is shutting down.
func IsSystemdStoppingState(systemctlOutput string) bool {
	return strings.TrimSpace(systemctlOutput) == systemdStoppingState
}
