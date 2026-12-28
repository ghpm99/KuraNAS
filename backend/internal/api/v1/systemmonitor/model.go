// Package systemmonitor records the failures of the host machine that affect
// the use of KuraNAS: freezes, network drops, disk errors, slowness and
// unexpected shutdowns.
package systemmonitor

import (
	"errors"
	"fmt"
	"time"
)

type IncidentKind string

const (
	KindFreeze             IncidentKind = "freeze"
	KindLinkDown           IncidentKind = "link_down"
	KindNetworkIsolated    IncidentKind = "network_isolated"
	KindDiskError          IncidentKind = "disk_error"
	KindVolumeMissing      IncidentKind = "volume_missing"
	KindSlowRequest        IncidentKind = "slow_request"
	KindUnexpectedShutdown IncidentKind = "unexpected_shutdown"
)

type Severity string

const (
	SeverityInfo     Severity = "info"
	SeverityWarning  Severity = "warning"
	SeverityCritical Severity = "critical"
)

var severityByKind = map[IncidentKind]Severity{
	KindFreeze:             SeverityWarning,
	KindLinkDown:           SeverityWarning,
	KindNetworkIsolated:    SeverityWarning,
	KindDiskError:          SeverityCritical,
	KindVolumeMissing:      SeverityCritical,
	KindSlowRequest:        SeverityInfo,
	KindUnexpectedShutdown: SeverityCritical,
}

// ErrIncidentNotFound is returned when no incident has the requested id.
var ErrIncidentNotFound = errors.New("system monitor incident not found")

// Incident is one failure, with an empty EndedAt while it lasts.
type Incident struct {
	ID              int
	Kind            IncidentKind
	Component       string
	StartedAt       time.Time
	EndedAt         *time.Time
	OccurrenceCount int
	PeakDuration    time.Duration
}

func (incident Incident) Severity() Severity {
	return severityByKind[incident.Kind]
}

func (incident Incident) key() string {
	return fmt.Sprintf("%s|%s|%d", incident.Kind, incident.Component, incident.StartedAt.UnixMicro())
}

func (incident Incident) durationAt(now time.Time) time.Duration {
	if incident.EndedAt != nil {
		return incident.EndedAt.Sub(incident.StartedAt)
	}
	return now.Sub(incident.StartedAt)
}

// Evidence is the measurement or operating system event behind an incident.
type Evidence struct {
	ObservedAt  time.Time
	Source      string
	Description string
	RawText     string
}

// RunState is what the previous execution left behind.
type RunState struct {
	MonitoringSince   time.Time
	LastAliveAt       time.Time
	IsStoppedCleanly  bool
	LastEventRecordID int64
}

type IncidentFilter struct {
	Kind          IncidentKind
	Severity      Severity
	StartedFrom   *time.Time
	StartedBefore *time.Time
}

// KindSummary counts the incidents of one kind in a period.
type KindSummary struct {
	Kind          IncidentKind
	IncidentCount int
	TotalDuration time.Duration
}

// KindActivity tells when a kind last happened and whether it still lasts.
type KindActivity struct {
	Kind          IncidentKind
	IsOngoing     bool
	LastStartedAt time.Time
}
