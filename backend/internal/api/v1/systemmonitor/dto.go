package systemmonitor

import (
	"time"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
)

type ComponentState string

const (
	StateHealthy        ComponentState = "healthy"
	StateOngoingProblem ComponentState = "ongoing_problem"
	StateRecentProblem  ComponentState = "recent_problem"
	StateUnavailable    ComponentState = "unavailable"
)

type StatusDto struct {
	MonitoringSince *time.Time           `json:"monitoring_since"`
	Components      []ComponentStatusDto `json:"components"`
	Sources         []SourceStatusDto    `json:"sources"`
}

type ComponentStatusDto struct {
	ID             string         `json:"id"`
	Label          string         `json:"label"`
	State          ComponentState `json:"state"`
	LastIncidentAt *time.Time     `json:"last_incident_at"`
}

type SourceStatusDto struct {
	ID          string `json:"id"`
	Label       string `json:"label"`
	IsAvailable bool   `json:"is_available"`
	Reason      string `json:"reason"`
}

type IncidentDto struct {
	ID              int        `json:"id"`
	Kind            string     `json:"kind"`
	KindLabel       string     `json:"kind_label"`
	Severity        string     `json:"severity"`
	SeverityLabel   string     `json:"severity_label"`
	Component       string     `json:"component"`
	Title           string     `json:"title"`
	StartedAt       time.Time  `json:"started_at"`
	EndedAt         *time.Time `json:"ended_at"`
	DurationMs      int64      `json:"duration_ms"`
	DurationLabel   string     `json:"duration_label"`
	OccurrenceCount int        `json:"occurrence_count"`
}

type EvidenceDto struct {
	ObservedAt  time.Time `json:"observed_at"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	RawText     string    `json:"raw_text"`
}

type SummaryDto struct {
	Kinds         []KindSummaryDto `json:"kinds"`
	DowntimeMs    int64            `json:"downtime_ms"`
	DowntimeLabel string           `json:"downtime_label"`
}

type KindSummaryDto struct {
	Kind          string `json:"kind"`
	KindLabel     string `json:"kind_label"`
	IncidentCount int    `json:"incident_count"`
}

type IncidentListDto = utils.PaginationResponse[IncidentDto]

func toIncidentDto(incident Incident, now time.Time) IncidentDto {
	duration := incident.durationAt(now)
	return IncidentDto{
		ID:              incident.ID,
		Kind:            string(incident.Kind),
		KindLabel:       kindLabel(incident.Kind),
		Severity:        string(incident.Severity()),
		SeverityLabel:   i18n.GetMessage(severityLabelKeys[incident.Severity()]),
		Component:       incident.Component,
		Title:           incidentTitle(incident, now),
		StartedAt:       incident.StartedAt,
		EndedAt:         incident.EndedAt,
		DurationMs:      duration.Milliseconds(),
		DurationLabel:   durationText(duration),
		OccurrenceCount: incident.OccurrenceCount,
	}
}

func kindLabel(kind IncidentKind) string {
	return i18n.GetMessage(kindLabelKeys[kind])
}

var severityLabelKeys = map[Severity]string{
	SeverityInfo:     "SYSTEM_MONITOR_SEVERITY_INFO",
	SeverityWarning:  "SYSTEM_MONITOR_SEVERITY_WARNING",
	SeverityCritical: "SYSTEM_MONITOR_SEVERITY_CRITICAL",
}

var kindLabelKeys = map[IncidentKind]string{
	KindFreeze:             "SYSTEM_MONITOR_KIND_FREEZE",
	KindLinkDown:           "SYSTEM_MONITOR_KIND_LINK_DOWN",
	KindNetworkIsolated:    "SYSTEM_MONITOR_KIND_NETWORK_ISOLATED",
	KindDiskError:          "SYSTEM_MONITOR_KIND_DISK_ERROR",
	KindVolumeMissing:      "SYSTEM_MONITOR_KIND_VOLUME_MISSING",
	KindSlowRequest:        "SYSTEM_MONITOR_KIND_SLOW_REQUEST",
	KindUnexpectedShutdown: "SYSTEM_MONITOR_KIND_UNEXPECTED_SHUTDOWN",
}

var sourceLabelKeys = map[sourceID]string{
	sourceHeartbeat:   "SYSTEM_MONITOR_SOURCE_HEARTBEAT",
	sourceNetworkLink: "SYSTEM_MONITOR_SOURCE_NETWORK_LINK",
	sourceGateway:     "SYSTEM_MONITOR_SOURCE_GATEWAY",
	sourceDiskErrors:  "SYSTEM_MONITOR_SOURCE_DISK_ERRORS",
	sourceSystemLog:   "SYSTEM_MONITOR_SOURCE_SYSTEM_LOG",
}
