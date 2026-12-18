package autoshutdown

import (
	"time"

	"nas-go/api/pkg/applog"
)

// DefaultDiagnoseInterval is how often the diagnoser re-evaluates the latest
// concluded occurrence.
const DefaultDiagnoseInterval = 5 * time.Minute

// Diagnoser checks, independently of the Scheduler, whether the latest
// concluded occurrence failed and notifies each failed occurrence once. It runs
// on its own goroutine so it still works when the scheduler is stuck.
type Diagnoser struct {
	service  DiagnosisInterface
	notifyFn func(message string)
	interval time.Duration
	stop     chan struct{}
	done     chan struct{}
}

// NewDiagnoser builds the diagnoser. notifyFn receives the translated verdict
// message of a failed occurrence.
func NewDiagnoser(service DiagnosisInterface, notifyFn func(message string), interval time.Duration) *Diagnoser {
	if interval <= 0 {
		interval = DefaultDiagnoseInterval
	}
	return &Diagnoser{
		service:  service,
		notifyFn: notifyFn,
		interval: interval,
		stop:     make(chan struct{}),
		done:     make(chan struct{}),
	}
}

func (d *Diagnoser) Start() {
	applog.Go("autoshutdown-diagnoser", d.run)
}

func (d *Diagnoser) Stop() {
	close(d.stop)
	<-d.done
}

func (d *Diagnoser) run() {
	defer close(d.done)

	ticker := time.NewTicker(d.interval)
	defer ticker.Stop()

	d.diagnose()
	for {
		select {
		case <-ticker.C:
			d.diagnose()
		case <-d.stop:
			return
		}
	}
}

func (d *Diagnoser) diagnose() {
	diagnosis, err := d.service.DiagnoseLastRun()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to diagnose last run", err)
		return
	}
	if !diagnosis.Verdict.IsFailure() || diagnosis.IsFailureNotified || diagnosis.Verdict.Occurrence == nil {
		return
	}
	occurrence := *diagnosis.Verdict.Occurrence
	if !diagnosis.HasRecord && !d.recordNotEvaluated(occurrence) {
		return
	}
	applog.Warn("autoshutdown: scheduled run failed", "day", occurrence.Day, "outcome", diagnosis.Verdict.Outcome)
	d.notifyFn(diagnosis.Verdict.Message())
	if err := d.service.MarkFailureNotified(occurrence.Day); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to mark failure notified", err, "day", occurrence.Day)
	}
}

func (d *Diagnoser) recordNotEvaluated(occurrence Occurrence) bool {
	if err := d.service.RecordNotEvaluatedRun(occurrence); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to record not evaluated run", err, "day", occurrence.Day)
		return false
	}
	return true
}
