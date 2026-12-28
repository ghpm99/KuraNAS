package systemmonitor

import (
	"sync"

	"nas-go/api/pkg/applog"
)

type sourceID string

const (
	sourceHeartbeat   sourceID = "heartbeat"
	sourceNetworkLink sourceID = "network_link"
	sourceGateway     sourceID = "gateway"
	sourceDiskErrors  sourceID = "disk_errors"
	sourceSystemLog   sourceID = "system_log"
)

var allSources = []sourceID{sourceHeartbeat, sourceNetworkLink, sourceGateway, sourceDiskErrors, sourceSystemLog}

// sourceRegistry knows which detectors are working, so a blind one is never
// shown as "everything is fine".
type sourceRegistry struct {
	mu                      sync.Mutex
	unavailableReasonByID   map[sourceID]string
	availableSinceStartByID map[sourceID]bool
}

func newSourceRegistry() *sourceRegistry {
	return &sourceRegistry{
		unavailableReasonByID:   make(map[sourceID]string),
		availableSinceStartByID: make(map[sourceID]bool),
	}
}

func (registry *sourceRegistry) markAvailable(id sourceID) {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	registry.availableSinceStartByID[id] = true
	delete(registry.unavailableReasonByID, id)
}

func (registry *sourceRegistry) markUnavailable(id sourceID, reasonKey string) {
	registry.mu.Lock()
	isNews := registry.unavailableReasonByID[id] != reasonKey
	registry.unavailableReasonByID[id] = reasonKey
	registry.mu.Unlock()
	if isNews {
		applog.Warn("system monitor: source unavailable", "source", string(id), "reason", reasonKey)
	}
}

func (registry *sourceRegistry) unavailableReason(id sourceID) string {
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if reasonKey, isUnavailable := registry.unavailableReasonByID[id]; isUnavailable {
		return reasonKey
	}
	if !registry.availableSinceStartByID[id] {
		return "SYSTEM_MONITOR_SOURCE_STARTING"
	}
	return ""
}
