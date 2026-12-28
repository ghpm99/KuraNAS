package systemmonitor

import (
	"time"

	"nas-go/api/pkg/i18n"
	"nas-go/api/pkg/utils"
)

const recentProblemWindow = 24 * time.Hour

type monitoredComponent struct {
	id       string
	labelKey string
	kinds    []IncidentKind
	sources  []sourceID
}

var monitoredComponents = []monitoredComponent{
	{"network", "SYSTEM_MONITOR_COMPONENT_NETWORK", []IncidentKind{KindLinkDown, KindNetworkIsolated}, []sourceID{sourceNetworkLink, sourceGateway}},
	{"disks", "SYSTEM_MONITOR_COMPONENT_DISKS", []IncidentKind{KindDiskError, KindVolumeMissing}, []sourceID{sourceDiskErrors}},
	{"server", "SYSTEM_MONITOR_COMPONENT_SERVER", []IncidentKind{KindFreeze, KindUnexpectedShutdown, KindSlowRequest}, []sourceID{sourceHeartbeat}},
}

var downtimeKinds = map[IncidentKind]bool{
	KindFreeze:             true,
	KindLinkDown:           true,
	KindNetworkIsolated:    true,
	KindUnexpectedShutdown: true,
}

// Service answers what the monitor has recorded.
type Service struct {
	repository RepositoryInterface
	sources    *sourceRegistry
	now        func() time.Time
}

func newService(repository RepositoryInterface, sources *sourceRegistry, now func() time.Time) *Service {
	return &Service{repository: repository, sources: sources, now: now}
}

func (s *Service) GetStatus() (StatusDto, error) {
	state, hasState, err := s.repository.GetState()
	if err != nil {
		return StatusDto{}, err
	}
	activities, err := s.repository.ListKindActivity()
	if err != nil {
		return StatusDto{}, err
	}
	status := StatusDto{Components: s.componentStatuses(activities), Sources: s.sourceStatuses()}
	if hasState {
		status.MonitoringSince = &state.MonitoringSince
	}
	return status, nil
}

func (s *Service) componentStatuses(activities []KindActivity) []ComponentStatusDto {
	activityByKind := make(map[IncidentKind]KindActivity, len(activities))
	for _, activity := range activities {
		activityByKind[activity.Kind] = activity
	}
	statuses := make([]ComponentStatusDto, 0, len(monitoredComponents))
	for _, component := range monitoredComponents {
		statuses = append(statuses, s.componentStatus(component, activityByKind))
	}
	return statuses
}

func (s *Service) componentStatus(component monitoredComponent, activityByKind map[IncidentKind]KindActivity) ComponentStatusDto {
	status := ComponentStatusDto{ID: component.id, Label: i18n.GetMessage(component.labelKey), State: StateHealthy}
	isOngoing := false
	for _, kind := range component.kinds {
		activity, hasHappened := activityByKind[kind]
		if !hasHappened {
			continue
		}
		isOngoing = isOngoing || activity.IsOngoing
		if status.LastIncidentAt == nil || activity.LastStartedAt.After(*status.LastIncidentAt) {
			status.LastIncidentAt = &activity.LastStartedAt
		}
	}
	switch {
	case isOngoing:
		status.State = StateOngoingProblem
	case s.isAnySourceUnavailable(component.sources):
		status.State = StateUnavailable
	case status.LastIncidentAt != nil && s.now().Sub(*status.LastIncidentAt) <= recentProblemWindow:
		status.State = StateRecentProblem
	}
	return status
}

func (s *Service) isAnySourceUnavailable(ids []sourceID) bool {
	for _, id := range ids {
		if s.sources.unavailableReason(id) != "" {
			return true
		}
	}
	return false
}

func (s *Service) sourceStatuses() []SourceStatusDto {
	statuses := make([]SourceStatusDto, 0, len(allSources))
	for _, id := range allSources {
		status := SourceStatusDto{ID: string(id), Label: i18n.GetMessage(sourceLabelKeys[id]), IsAvailable: true}
		if reasonKey := s.sources.unavailableReason(id); reasonKey != "" {
			status.IsAvailable = false
			status.Reason = i18n.GetMessage(reasonKey)
		}
		statuses = append(statuses, status)
	}
	return statuses
}

func (s *Service) ListIncidents(filter IncidentFilter, page int, pageSize int) (utils.PaginationResponse[IncidentDto], error) {
	incidents, err := s.repository.ListIncidents(filter, page, pageSize)
	if err != nil {
		return utils.PaginationResponse[IncidentDto]{}, err
	}
	now := s.now()
	incidentDtos := make([]IncidentDto, 0, len(incidents.Items))
	for _, incident := range incidents.Items {
		incidentDtos = append(incidentDtos, toIncidentDto(incident, now))
	}
	return utils.PaginationResponse[IncidentDto]{Items: incidentDtos, Pagination: incidents.Pagination}, nil
}

func (s *Service) GetIncident(id int) (IncidentDto, error) {
	incident, err := s.repository.GetIncident(id)
	if err != nil {
		return IncidentDto{}, err
	}
	return toIncidentDto(incident, s.now()), nil
}

func (s *Service) ListEvidence(incidentID int) ([]EvidenceDto, error) {
	evidence, err := s.repository.ListEvidence(incidentID)
	if err != nil {
		return nil, err
	}
	evidenceDtos := make([]EvidenceDto, 0, len(evidence))
	for _, item := range evidence {
		evidenceDtos = append(evidenceDtos, EvidenceDto(item))
	}
	return evidenceDtos, nil
}

func (s *Service) GetSummary(startedFrom *time.Time, startedBefore *time.Time) (SummaryDto, error) {
	kindSummaries, err := s.repository.SummarizeIncidents(startedFrom, startedBefore)
	if err != nil {
		return SummaryDto{}, err
	}
	summary := SummaryDto{Kinds: make([]KindSummaryDto, 0, len(kindSummaries))}
	downtime := time.Duration(0)
	for _, kindSummary := range kindSummaries {
		summary.Kinds = append(summary.Kinds, KindSummaryDto{
			Kind:          string(kindSummary.Kind),
			KindLabel:     kindLabel(kindSummary.Kind),
			IncidentCount: kindSummary.IncidentCount,
		})
		if downtimeKinds[kindSummary.Kind] {
			downtime += kindSummary.TotalDuration
		}
	}
	summary.DowntimeMs = downtime.Milliseconds()
	summary.DowntimeLabel = durationText(downtime)
	return summary, nil
}
