package systemmonitor

import (
	"context"
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/utils"
)

type RepositoryInterface interface {
	SaveIncident(incident Incident, evidence []Evidence) error
	AttachEvidenceNearby(evidence Evidence, tolerance time.Duration) error
	HasIncidentNear(kind IncidentKind, instant time.Time, tolerance time.Duration) (bool, error)
	ListIncidents(filter IncidentFilter, page int, pageSize int) (utils.PaginationResponse[Incident], error)
	GetIncident(id int) (Incident, error)
	ListEvidence(incidentID int) ([]Evidence, error)
	SummarizeIncidents(startedFrom *time.Time, startedBefore *time.Time) ([]KindSummary, error)
	ListKindActivity() ([]KindActivity, error)
	CloseOpenIncidents(endedAt time.Time) error
	GetState() (RunState, bool, error)
	MarkRunning(aliveAt time.Time) error
	MarkStopped(stoppedAt time.Time) error
	UpdateLastEventRecordID(recordID int64) error
}

type ServiceInterface interface {
	GetStatus() (StatusDto, error)
	ListIncidents(filter IncidentFilter, page int, pageSize int) (utils.PaginationResponse[IncidentDto], error)
	GetIncident(id int) (IncidentDto, error)
	ListEvidence(incidentID int) ([]EvidenceDto, error)
	GetSummary(startedFrom *time.Time, startedBefore *time.Time) (SummaryDto, error)
}

// NotifierInterface is the part of the notifications service the monitor uses.
type NotifierInterface interface {
	GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error)
}

// NetworkProbeInterface reads the state of the host network.
type NetworkProbeInterface interface {
	ActiveInterfaceName() (string, error)
	IsLinkUp(interfaceName string) (bool, error)
	IsGatewayReachable(ctx context.Context) (bool, error)
}

// SystemLogReaderInterface reads the operating system log in ascending record order.
type SystemLogReaderInterface interface {
	ReadAfter(ctx context.Context, recordID int64) ([]SystemLogEvent, error)
	LatestRecordID(ctx context.Context) (int64, error)
	WasSuspendedBetween(ctx context.Context, start time.Time, end time.Time) (bool, error)
}
