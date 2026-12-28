package systemmonitor

import (
	"context"
	"sync"
	"time"

	"nas-go/api/internal/roots"
	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"

	"github.com/gin-gonic/gin"
)

const aliveMarkInterval = 30 * time.Second

// Monitor runs every detector and owns what they recorded.
type Monitor struct {
	Service *Service
	Handler *Handler

	repository   RepositoryInterface
	recorder     *Recorder
	sources      *sourceRegistry
	network      *networkWatch
	disks        *diskWatch
	slowRequests *slowRequestWatch
	systemLog    *systemLogWatch
	logReader    SystemLogReaderInterface
	now          func() time.Time

	lifetime context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
	running  sync.WaitGroup
}

// NewMonitor builds the monitor of the machine KuraNAS runs on.
func NewMonitor(repository RepositoryInterface, notifier NotifierInterface) *Monitor {
	return newMonitor(repository, notifier, newHostNetworkProbe(), newSystemLogReader(), time.Now)
}

func newMonitor(repository RepositoryInterface, notifier NotifierInterface, probe NetworkProbeInterface, logReader SystemLogReaderInterface, now func() time.Time) *Monitor {
	sources := newSourceRegistry()
	recorder := newRecorder(repository, notifier, now)
	service := newService(repository, sources, now)
	lifetime, cancel := context.WithCancel(context.Background())
	return &Monitor{
		Service:      service,
		Handler:      NewHandler(service),
		repository:   repository,
		recorder:     recorder,
		sources:      sources,
		network:      newNetworkWatch(probe, recorder, sources),
		disks:        &diskWatch{recorder: recorder, now: now},
		slowRequests: newSlowRequestWatch(recorder),
		logReader:    logReader,
		now:          now,
		lifetime:     lifetime,
		cancel:       cancel,
	}
}

// Middleware measures how long the requests take to start being answered.
func (m *Monitor) Middleware() gin.HandlerFunc {
	return m.slowRequests.Middleware()
}

// ObserveRoots receives the availability of the enabled storage roots.
func (m *Monitor) ObserveRoots(available []roots.Root, missing []roots.Root) {
	m.disks.ObserveRoots(available, missing)
}

// Start looks at how the previous execution ended and turns the detectors on.
func (m *Monitor) Start() {
	previousState := m.resumeFromPreviousRun()
	m.systemLog = &systemLogWatch{
		reader:       m.logReader,
		repository:   m.repository,
		recorder:     m.recorder,
		sources:      m.sources,
		now:          m.now,
		lastRecordID: previousState.LastEventRecordID,
	}

	applog.SetErrorObserver(m.disks.ObserveError)
	m.sources.markAvailable(sourceDiskErrors)
	m.sources.markAvailable(sourceHeartbeat)
	m.runDetector("system-monitor-recorder", "", func() { m.recorder.run(m.lifetime.Done()) })
	m.runDetector("system-monitor-heartbeat", sourceHeartbeat, func() { watchHeartbeat(m.lifetime.Done(), m.recordFreeze) })
	m.runDetector("system-monitor-alive", "", func() { m.repeat(aliveMarkInterval, m.markAlive) })
	m.runDetector("system-monitor-link", sourceNetworkLink, func() {
		m.repeat(linkCheckInterval, func() { m.network.checkLink(m.now()) })
	})
	m.runDetector("system-monitor-gateway", sourceGateway, func() {
		m.repeat(gatewayCheckInterval, func() { m.network.checkGateway(m.lifetime, m.now(), m.now) })
	})
	m.startSystemLogWatch()
}

func (m *Monitor) startSystemLogWatch() {
	if m.logReader == nil {
		m.sources.markUnavailable(sourceSystemLog, "SYSTEM_MONITOR_SOURCE_WINDOWS_ONLY")
		return
	}
	m.runDetector("system-monitor-system-log", sourceSystemLog, func() {
		m.systemLog.poll(m.lifetime)
		m.repeat(systemLogReadInterval, func() {
			if !m.systemLog.isDisabled() {
				m.systemLog.poll(m.lifetime)
			}
		})
	})
}

func (m *Monitor) resumeFromPreviousRun() RunState {
	startedAt := m.now()
	previousState, hasPreviousRun, err := m.repository.GetState()
	if err != nil {
		applog.ErrorWithStack("system monitor: failed to read how the previous run ended", err)
		return RunState{}
	}
	if hasPreviousRun {
		m.closeInterruptedIncidents(previousState)
	}
	if hasPreviousRun && !previousState.IsStoppedCleanly {
		m.recorder.RecordFinished(KindUnexpectedShutdown, "", previousState.LastAliveAt, startedAt, Evidence{
			ObservedAt:  startedAt,
			Source:      evidenceSourceSelf,
			Description: i18n.GetMessage("SYSTEM_MONITOR_EVIDENCE_NO_SHUTDOWN_RECORD"),
		})
	}
	m.markAlive()
	return previousState
}

func (m *Monitor) closeInterruptedIncidents(previousState RunState) {
	if err := m.repository.CloseOpenIncidents(previousState.LastAliveAt); err != nil {
		applog.ErrorWithStack("system monitor: failed to close the incidents of the previous run", err)
	}
}

func (m *Monitor) markAlive() {
	if err := m.repository.MarkRunning(m.now()); err != nil {
		applog.Warn("system monitor: failed to record that the server is alive", "error", err.Error())
	}
}

func (m *Monitor) recordFreeze(lastBeat time.Time, resumedAt time.Time) {
	if m.logReader == nil {
		m.recorder.RecordFinished(KindFreeze, "", lastBeat, resumedAt, freezeEvidence(lastBeat, resumedAt))
		return
	}
	applog.Go("system-monitor-suspension-check", func() {
		checkCtx, cancel := context.WithTimeout(m.lifetime, systemLogReadTimeout)
		defer cancel()
		wasSuspended, err := m.logReader.WasSuspendedBetween(checkCtx, lastBeat, resumedAt)
		if err != nil {
			applog.Warn("system monitor: could not tell a freeze from a suspension", "error", err.Error())
		}
		if !wasSuspended {
			m.recorder.RecordFinished(KindFreeze, "", lastBeat, resumedAt, freezeEvidence(lastBeat, resumedAt))
		}
	})
}

func (m *Monitor) repeat(interval time.Duration, action func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			action()
		case <-m.lifetime.Done():
			return
		}
	}
}

func (m *Monitor) runDetector(name string, source sourceID, detect func()) {
	m.running.Add(1)
	go func() {
		defer m.running.Done()
		if hasPanicked := applog.RunGuarded(name, detect); hasPanicked && source != "" {
			m.sources.markUnavailable(source, "SYSTEM_MONITOR_SOURCE_READ_FAILED")
		}
	}()
}

// Stop turns the detectors off and records that this execution ended on purpose.
func (m *Monitor) Stop() {
	m.stopOnce.Do(func() {
		applog.SetErrorObserver(nil)
		m.cancel()
		m.running.Wait()
		if err := m.repository.MarkStopped(m.now()); err != nil {
			applog.Warn("system monitor: failed to record the shutdown", "error", err.Error())
		}
		m.recorder.Flush()
	})
}
