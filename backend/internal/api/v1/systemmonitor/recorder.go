package systemmonitor

import (
	"slices"
	"sync"
	"time"

	"nas-go/api/pkg/applog"
)

const (
	pendingWriteRetryInterval = 10 * time.Second
	repeatWindow              = 5 * time.Minute
)

type incidentSubject struct {
	kind      IncidentKind
	component string
}

type pendingWrite struct {
	incident  Incident
	evidence  []Evidence
	needsLog  bool
	needsSave bool
	hasAlert  bool
}

// Recorder keeps the incidents in memory and writes them to the file log and to
// the database from its own goroutine, so a detector never waits for a disk or
// for the database. A failed write stays pending and is retried.
type Recorder struct {
	repository RepositoryInterface
	alerts     *alertPolicy
	now        func() time.Time
	wakeUp     chan struct{}
	writing    sync.Mutex

	mu           sync.Mutex
	ongoing      map[incidentSubject]Incident
	repeating    map[incidentSubject]Incident
	pendingByKey map[string]pendingWrite
	lastFreeze   Incident
}

func newRecorder(repository RepositoryInterface, notifier NotifierInterface, now func() time.Time) *Recorder {
	return &Recorder{
		repository:   repository,
		alerts:       newAlertPolicy(notifier, now),
		now:          now,
		wakeUp:       make(chan struct{}, 1),
		ongoing:      make(map[incidentSubject]Incident),
		repeating:    make(map[incidentSubject]Incident),
		pendingByKey: make(map[string]pendingWrite),
	}
}

// Open starts an incident unless the same one is already ongoing.
func (r *Recorder) Open(kind IncidentKind, component string, startedAt time.Time, evidence ...Evidence) {
	r.mu.Lock()
	defer r.mu.Unlock()

	subject := incidentSubject{kind, component}
	if _, isOngoing := r.ongoing[subject]; isOngoing {
		return
	}
	incident := Incident{Kind: kind, Component: component, StartedAt: startedAt, OccurrenceCount: 1}
	r.ongoing[subject] = incident
	r.enqueue(pendingWrite{incident: incident, evidence: evidence, needsLog: true, hasAlert: true})
}

// Close ends the ongoing incident of that kind and component, if there is one.
func (r *Recorder) Close(kind IncidentKind, component string, endedAt time.Time) {
	r.mu.Lock()
	defer r.mu.Unlock()

	subject := incidentSubject{kind, component}
	incident, isOngoing := r.ongoing[subject]
	if !isOngoing {
		return
	}
	delete(r.ongoing, subject)
	incident.EndedAt = &endedAt
	r.enqueue(pendingWrite{incident: incident, needsLog: true})
}

// OngoingComponents lists the components with an ongoing incident of that kind.
func (r *Recorder) OngoingComponents(kind IncidentKind) []string {
	r.mu.Lock()
	defer r.mu.Unlock()

	components := []string{}
	for subject := range r.ongoing {
		if subject.kind == kind {
			components = append(components, subject.component)
		}
	}
	return components
}

// RecordFinished stores an incident that was only noticed after it ended.
func (r *Recorder) RecordFinished(kind IncidentKind, component string, startedAt time.Time, endedAt time.Time, evidence ...Evidence) {
	r.mu.Lock()
	defer r.mu.Unlock()

	incident := Incident{Kind: kind, Component: component, StartedAt: startedAt, EndedAt: &endedAt, OccurrenceCount: 1}
	if kind == KindFreeze {
		r.lastFreeze = incident
	}
	r.enqueue(pendingWrite{incident: incident, evidence: evidence, needsLog: true, hasAlert: true})
}

// RecordRepeatable stores an occurrence, joining it to the previous one of the
// same component when both are within the repeat window.
func (r *Recorder) RecordRepeatable(kind IncidentKind, component string, startedAt time.Time, endedAt time.Time, evidence ...Evidence) {
	r.mu.Lock()
	defer r.mu.Unlock()

	subject := incidentSubject{kind, component}
	incident, hasPrevious := r.repeating[subject]
	isRepeat := hasPrevious && startedAt.Sub(*incident.EndedAt) <= repeatWindow && !startedAt.Before(incident.StartedAt)
	if !isRepeat {
		incident = Incident{Kind: kind, Component: component, StartedAt: startedAt}
	}
	incident.OccurrenceCount++
	incident.EndedAt = &endedAt
	incident.PeakDuration = max(incident.PeakDuration, endedAt.Sub(startedAt))
	r.repeating[subject] = incident
	r.enqueue(pendingWrite{incident: incident, evidence: evidence, needsLog: !isRepeat, hasAlert: !isRepeat})
}

// WasFrozenDuring tells whether the latest freeze overlaps the interval.
func (r *Recorder) WasFrozenDuring(start time.Time, end time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.lastFreeze.EndedAt == nil {
		return false
	}
	return r.lastFreeze.StartedAt.Before(end) && r.lastFreeze.EndedAt.After(start)
}

func (r *Recorder) enqueue(write pendingWrite) {
	write.needsSave = true
	incidentKey := write.incident.key()
	if earlier, isPending := r.pendingByKey[incidentKey]; isPending {
		write = mergePendingWrites(earlier, write)
	}
	r.pendingByKey[incidentKey] = write
	select {
	case r.wakeUp <- struct{}{}:
	default:
	}
}

func mergePendingWrites(earlier pendingWrite, later pendingWrite) pendingWrite {
	return pendingWrite{
		incident:  later.incident,
		evidence:  append(slices.Clone(earlier.evidence), later.evidence...),
		needsLog:  earlier.needsLog || later.needsLog,
		needsSave: earlier.needsSave || later.needsSave,
		hasAlert:  earlier.hasAlert || later.hasAlert,
	}
}

func (r *Recorder) run(stop <-chan struct{}) {
	retryTicker := time.NewTicker(pendingWriteRetryInterval)
	defer retryTicker.Stop()
	for {
		select {
		case <-r.wakeUp:
		case <-retryTicker.C:
		case <-stop:
			return
		}
		r.Flush()
	}
}

// Flush writes everything that is pending, oldest first.
func (r *Recorder) Flush() {
	r.writing.Lock()
	defer r.writing.Unlock()

	for _, write := range r.takePendingWrites() {
		if remaining, isDone := r.write(write); !isDone {
			r.putBack(remaining)
		}
	}
}

func (r *Recorder) takePendingWrites() []pendingWrite {
	r.mu.Lock()
	defer r.mu.Unlock()

	writes := make([]pendingWrite, 0, len(r.pendingByKey))
	for _, write := range r.pendingByKey {
		writes = append(writes, write)
	}
	clear(r.pendingByKey)
	slices.SortFunc(writes, func(left pendingWrite, right pendingWrite) int {
		return left.incident.StartedAt.Compare(right.incident.StartedAt)
	})
	return writes
}

func (r *Recorder) putBack(write pendingWrite) {
	r.mu.Lock()
	defer r.mu.Unlock()

	incidentKey := write.incident.key()
	if later, isPending := r.pendingByKey[incidentKey]; isPending {
		write = mergePendingWrites(write, later)
	}
	r.pendingByKey[incidentKey] = write
}

func (r *Recorder) write(write pendingWrite) (pendingWrite, bool) {
	if write.needsLog {
		logIncident(write)
		write.needsLog = false
	}
	if write.needsSave {
		if err := r.repository.SaveIncident(write.incident, write.evidence); err != nil {
			applog.Warn("system monitor: incident kept in memory, database unavailable", "error", err.Error())
			return write, false
		}
		write.needsSave = false
		write.evidence = nil
	}
	if write.hasAlert {
		if err := r.alerts.alert(write.incident); err != nil {
			applog.Warn("system monitor: notification failed, will retry", "error", err.Error())
			return write, false
		}
	}
	return write, true
}

func logIncident(write pendingWrite) {
	descriptions := make([]string, 0, len(write.evidence))
	for _, evidence := range write.evidence {
		descriptions = append(descriptions, evidence.Description)
	}
	incident := write.incident
	arguments := []any{
		"kind", string(incident.Kind),
		"component", incident.Component,
		"started_at", incident.StartedAt.Format(time.RFC3339Nano),
		"evidence", descriptions,
	}
	if incident.EndedAt == nil {
		applog.Warn("system monitor: incident started", arguments...)
		return
	}
	arguments = append(arguments,
		"ended_at", incident.EndedAt.Format(time.RFC3339Nano),
		"duration_ms", incident.durationAt(*incident.EndedAt).Milliseconds())
	applog.Warn("system monitor: incident ended", arguments...)
}
