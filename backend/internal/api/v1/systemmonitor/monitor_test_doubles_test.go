package systemmonitor

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"nas-go/api/internal/api/v1/notifications"
	"nas-go/api/pkg/utils"
)

var (
	errDatabaseDown = errors.New("database down")
	testEpoch       = time.Date(2026, time.December, 28, 17, 0, 0, 0, time.UTC)
)

type savedIncident struct {
	incident Incident
	evidence []Evidence
}

type memoryRepository struct {
	mu               sync.Mutex
	isDown           bool
	savedByKey       map[string]savedIncident
	saveOrder        []string
	state            RunState
	hasState         bool
	attachedEvidence []Evidence
	hasLinkIncident  bool
	closedAt         []time.Time
	activities       []KindActivity
	summaries        []KindSummary
}

func newMemoryRepository() *memoryRepository {
	return &memoryRepository{savedByKey: map[string]savedIncident{}}
}

func (r *memoryRepository) setDown(isDown bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.isDown = isDown
}

func (r *memoryRepository) failure() error {
	if r.isDown {
		return errDatabaseDown
	}
	return nil
}

func (r *memoryRepository) SaveIncident(incident Incident, evidence []Evidence) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.isDown {
		return errDatabaseDown
	}
	incidentKey := incident.key()
	saved, isKnown := r.savedByKey[incidentKey]
	if !isKnown {
		r.saveOrder = append(r.saveOrder, incidentKey)
	}
	r.savedByKey[incidentKey] = savedIncident{incident: incident, evidence: append(saved.evidence, evidence...)}
	return nil
}

func (r *memoryRepository) saved(kind IncidentKind) []savedIncident {
	r.mu.Lock()
	defer r.mu.Unlock()
	matching := []savedIncident{}
	for _, incidentKey := range r.saveOrder {
		if r.savedByKey[incidentKey].incident.Kind == kind {
			matching = append(matching, r.savedByKey[incidentKey])
		}
	}
	return matching
}

func (r *memoryRepository) AttachEvidenceNearby(evidence Evidence, _ time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attachedEvidence = append(r.attachedEvidence, evidence)
	return r.failure()
}

func (r *memoryRepository) HasIncidentNear(IncidentKind, time.Time, time.Duration) (bool, error) {
	return r.hasLinkIncident, r.failure()
}

func (r *memoryRepository) ListIncidents(_ IncidentFilter, page int, pageSize int) (utils.PaginationResponse[Incident], error) {
	incidents := utils.PaginationResponse[Incident]{Pagination: utils.Pagination{Page: page, PageSize: pageSize}}
	for _, incidentKey := range r.saveOrder {
		incidents.Items = append(incidents.Items, r.savedByKey[incidentKey].incident)
	}
	return incidents, r.failure()
}

func (r *memoryRepository) GetIncident(id int) (Incident, error) {
	if r.isDown {
		return Incident{}, errDatabaseDown
	}
	for _, saved := range r.savedByKey {
		if saved.incident.ID == id {
			return saved.incident, nil
		}
	}
	return Incident{}, ErrIncidentNotFound
}

func (r *memoryRepository) ListEvidence(int) ([]Evidence, error) {
	return []Evidence{{ObservedAt: testEpoch, Source: "disk 7", Description: "bad block", RawText: "bad block"}}, r.failure()
}

func (r *memoryRepository) SummarizeIncidents(*time.Time, *time.Time) ([]KindSummary, error) {
	return r.summaries, r.failure()
}

func (r *memoryRepository) ListKindActivity() ([]KindActivity, error) {
	return r.activities, r.failure()
}

func (r *memoryRepository) CloseOpenIncidents(endedAt time.Time) error {
	r.closedAt = append(r.closedAt, endedAt)
	return r.failure()
}

func (r *memoryRepository) GetState() (RunState, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.state, r.hasState, r.failure()
}

func (r *memoryRepository) MarkRunning(aliveAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.LastAliveAt = aliveAt
	r.state.IsStoppedCleanly = false
	r.hasState = true
	return r.failure()
}

func (r *memoryRepository) MarkStopped(stoppedAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.state.LastAliveAt = stoppedAt
	r.state.IsStoppedCleanly = true
	return r.failure()
}

func (r *memoryRepository) UpdateLastEventRecordID(recordID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.isDown {
		return errDatabaseDown
	}
	r.state.LastEventRecordID = recordID
	return nil
}

type memoryNotifier struct {
	mu   sync.Mutex
	sent []notifications.CreateNotificationDto
	err  error
}

func (n *memoryNotifier) GroupOrCreate(dto notifications.CreateNotificationDto) (notifications.NotificationDto, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.err != nil {
		return notifications.NotificationDto{}, n.err
	}
	n.sent = append(n.sent, dto)
	return notifications.NotificationDto{}, nil
}

type scriptedProbe struct {
	mu               sync.Mutex
	interfaceName    string
	interfaceErr     error
	isLinkUp         bool
	linkErr          error
	isGatewayUp      bool
	gatewayErr       error
	onGatewayChecked func()
}

func (p *scriptedProbe) ActiveInterfaceName() (string, error) { return p.interfaceName, p.interfaceErr }
func (p *scriptedProbe) IsLinkUp(string) (bool, error)        { return p.isLinkUp, p.linkErr }
func (p *scriptedProbe) IsGatewayReachable(context.Context) (bool, error) {
	if p.onGatewayChecked != nil {
		p.onGatewayChecked()
	}
	return p.isGatewayUp, p.gatewayErr
}

type movingClock struct {
	mu      sync.Mutex
	current time.Time
}

func newMovingClock() *movingClock { return &movingClock{current: testEpoch} }

func (clock *movingClock) now() time.Time {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	return clock.current
}

func (clock *movingClock) advance(step time.Duration) time.Time {
	clock.mu.Lock()
	defer clock.mu.Unlock()
	clock.current = clock.current.Add(step)
	return clock.current
}

type recorderFixture struct {
	recorder   *Recorder
	repository *memoryRepository
	notifier   *memoryNotifier
	clock      *movingClock
}

func newRecorderFixture(t *testing.T) recorderFixture {
	t.Helper()
	repository, notifier, clock := newMemoryRepository(), &memoryNotifier{}, newMovingClock()
	return recorderFixture{newRecorder(repository, notifier, clock.now), repository, notifier, clock}
}
