package autoshutdown

import (
	"time"

	"nas-go/api/pkg/applog"
	"nas-go/api/pkg/i18n"
)

// DefaultCheckInterval is the schedule-evaluation tick. One minute is enough
// because the configured time has minute granularity; the end of the warning
// period is handled by a dedicated timer so the countdown stays second-precise
// without querying the settings every second.
const DefaultCheckInterval = time.Minute

const defaultTickTimeout = 30 * time.Second

// Scheduler powers the machine off at the configured local time. At the
// configured minute it opens a warning period (shared through Countdown) and
// notifies; only when that period ends uncancelled does it issue the OS
// shutdown. A per-day guard keeps it from firing twice on the same day, which
// also makes a cancellation last until the next day.
type Scheduler struct {
	service              SchedulerInterface
	countdown            *Countdown
	shutdownFn           func() error
	notifyFn             func(graceSeconds int)
	nowFn                func() time.Time
	interval             time.Duration
	lastFired            string
	isLastFiredLoaded    bool
	activitySources      []ActivitySource
	notifyPostponedFn    func(reasonText string)
	postponedDay         string
	postponedOccurrence  Occurrence
	postponedReasonKey   string
	postponedNotifiedDay string
	runRecorder          RunRecorder
	tickTimeout          time.Duration
	graceSeconds         int
	warningStarted       chan struct{}
	stop                 chan struct{}
	done                 chan struct{}
}

// NewScheduler builds the scheduler. shutdownFn performs the immediate OS
// shutdown and is injectable so tests never power anything off; a nil
// shutdownFn falls back to the platform default. notifyFn may be nil.
func NewScheduler(service SchedulerInterface, countdown *Countdown, shutdownFn func() error, notifyFn func(graceSeconds int), interval time.Duration) *Scheduler {
	if shutdownFn == nil {
		shutdownFn = ExecuteShutdown
	}
	if interval <= 0 {
		interval = DefaultCheckInterval
	}
	return &Scheduler{
		service:        service,
		countdown:      countdown,
		shutdownFn:     shutdownFn,
		notifyFn:       notifyFn,
		nowFn:          time.Now,
		interval:       interval,
		tickTimeout:    defaultTickTimeout,
		warningStarted: make(chan struct{}, 1),
		stop:           make(chan struct{}),
		done:           make(chan struct{}),
	}
}

func (s *Scheduler) Start() {
	go s.run()
}

func (s *Scheduler) Stop() {
	close(s.stop)
	<-s.done
}

func (s *Scheduler) run() {
	defer close(s.done)

	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	var warningEnd <-chan time.Time
	for {
		select {
		case <-ticker.C:
			s.tickWatchingForBlock()
		case <-s.warningStarted:
			warningEnd = time.After(s.countdown.remaining(s.nowFn()))
		case <-warningEnd:
			warningEnd = nil
			s.shutdownIfWarningElapsed()
		case <-s.stop:
			return
		}
	}
}

// WithActivitySources makes the scheduler postpone the shutdown while any of
// the sources reports activity.
func (s *Scheduler) WithActivitySources(sources ...ActivitySource) *Scheduler {
	s.activitySources = sources
	return s
}

// WithPostponedNotifier sets the callback invoked once per day, with the
// translated reason, when the shutdown is first postponed.
func (s *Scheduler) WithPostponedNotifier(notifyPostponedFn func(reasonText string)) *Scheduler {
	s.notifyPostponedFn = notifyPostponedFn
	return s
}

// WithRunRecorder makes the scheduler record the outcome of each occurrence
// (postponed, shutdown issued, command failed, cancelled).
func (s *Scheduler) WithRunRecorder(runRecorder RunRecorder) *Scheduler {
	s.runRecorder = runRecorder
	s.countdown.SetCancelListener(func(occurrence Occurrence) {
		s.recordRun(RunRecord{Occurrence: occurrence, Outcome: recordedCancelled})
	})
	return s
}

func (s *Scheduler) recordRun(record RunRecord) {
	if s.runRecorder == nil {
		return
	}
	if err := s.runRecorder.RecordRun(record); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to record run outcome", err, "day", record.Occurrence.Day, "outcome", record.Outcome)
	}
}

func (s *Scheduler) tickWatchingForBlock() {
	watchdog := time.AfterFunc(s.tickTimeout, func() {
		applog.Error("autoshutdown: evaluation blocked", "timeout", s.tickTimeout.String())
	})
	defer watchdog.Stop()
	s.tick()
}

func (s *Scheduler) tick() {
	s.shutdownIfWarningElapsed()

	now := s.nowFn()
	today := now.Format("2006-01-02")
	s.dropPostponementFromPreviousDay(today)

	if s.postponedDay == today {
		s.reevaluatePostponement(now, today)
		return
	}

	if !s.loadLastFiredDay() {
		return
	}

	due, err := s.service.DueNow(now)
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to evaluate schedule", err)
		return
	}
	s.logEvaluation(due)
	if !due.IsDue || s.lastFired == due.Day {
		return
	}
	s.graceSeconds = due.GraceSeconds
	s.openWarningUnlessBusy(now, today, Occurrence{Day: due.Day, ScheduledAt: due.ScheduledAt})
}

func (s *Scheduler) logEvaluation(due DueShutdown) {
	if !due.IsInEvaluationWindow {
		return
	}
	arguments := []any{"day", due.Day, "is_due", due.IsDue, "last_fired", s.lastFired}
	if reason := notFiredReason(due, s.lastFired); reason != "" {
		arguments = append(arguments, "not_fired_reason", reason)
	}
	applog.Info("autoshutdown: evaluated", arguments...)
}

func notFiredReason(due DueShutdown, lastFiredDay string) string {
	if !due.IsDue {
		return "before_scheduled_time"
	}
	if lastFiredDay == due.Day {
		return "already_fired"
	}
	return ""
}

func (s *Scheduler) loadLastFiredDay() bool {
	if s.isLastFiredLoaded {
		return true
	}
	lastFiredDay, err := s.service.LastFiredDay()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to load last fired day", err)
		return false
	}
	s.lastFired = lastFiredDay
	s.isLastFiredLoaded = true
	return true
}

func (s *Scheduler) dropPostponementFromPreviousDay(today string) {
	if s.postponedDay == "" || s.postponedDay == today {
		return
	}
	s.postponedDay = ""
	s.countdown.clearPostponement()
}

func (s *Scheduler) reevaluatePostponement(now time.Time, today string) {
	isEnabled, err := s.service.IsEnabled()
	if err != nil {
		applog.ErrorWithStack("autoshutdown: failed to read enabled flag", err)
		return
	}
	if !isEnabled {
		s.postponedDay = ""
		s.countdown.clearPostponement()
		return
	}
	s.openWarningUnlessBusy(now, today, s.postponedOccurrence)
}

func (s *Scheduler) openWarningUnlessBusy(now time.Time, today string, occurrence Occurrence) {
	if reasonKey, isBusy := firstActiveReasonKey(s.activitySources, now); isBusy {
		s.postpone(reasonKey, today, occurrence)
		return
	}

	s.postponedDay = ""
	s.countdown.clearPostponement()
	s.lastFired = occurrence.Day
	s.recordFiredDay(occurrence.Day)
	s.countdown.begin(now.Add(time.Duration(s.graceSeconds)*time.Second), occurrence)
	s.signalWarningStarted()
	applog.Info("autoshutdown: warning period started", "grace_seconds", s.graceSeconds)

	if s.notifyFn != nil {
		s.notifyFn(s.graceSeconds)
	}
	s.shutdownIfWarningElapsed()
}

func (s *Scheduler) recordFiredDay(occurrenceDay string) {
	if err := s.service.RecordFiredDay(occurrenceDay); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to persist last fired day", err)
	}
}

func (s *Scheduler) postpone(reasonKey string, today string, occurrence Occurrence) {
	reasonText := i18n.GetMessage(reasonKey)
	isNewPostponement := s.postponedDay != today || s.postponedReasonKey != reasonKey
	s.postponedDay = today
	s.postponedOccurrence = occurrence
	s.postponedReasonKey = reasonKey
	s.countdown.postpone(reasonText)
	applog.Info("autoshutdown: shutdown postponed by running activity", "reason_key", reasonKey)
	if isNewPostponement {
		s.recordRun(RunRecord{Occurrence: occurrence, Outcome: recordedPostponed, ReasonKey: reasonKey})
	}

	if s.postponedNotifiedDay == today || s.notifyPostponedFn == nil {
		return
	}
	s.postponedNotifiedDay = today
	s.notifyPostponedFn(reasonText)
}

func (s *Scheduler) signalWarningStarted() {
	select {
	case s.warningStarted <- struct{}{}:
	default:
	}
}

func (s *Scheduler) shutdownIfWarningElapsed() {
	occurrence, hasElapsed := s.countdown.finishIfElapsed(s.nowFn())
	if !hasElapsed {
		return
	}
	now := s.nowFn()
	if reasonKey, isBusy := firstActiveReasonKey(s.activitySources, now); isBusy {
		s.postpone(reasonKey, now.Format(dayLayout), occurrence)
		return
	}
	s.issueShutdown(occurrence, now)
}

func (s *Scheduler) issueShutdown(occurrence Occurrence, issuedAt time.Time) {
	s.recordRun(RunRecord{Occurrence: occurrence, Outcome: recordedShutdownIssued, IssuedAt: &issuedAt})
	applog.Info("autoshutdown: warning period ended, shutting down")
	if err := s.shutdownFn(); err != nil {
		applog.ErrorWithStack("autoshutdown: failed to trigger shutdown", err)
		s.recordRun(RunRecord{Occurrence: occurrence, Outcome: recordedCommandFailed})
	}
}
